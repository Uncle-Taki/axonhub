// 职责: Exercise the external provider trust boundary against local TLS fixtures.
// 关联文件:
//   internal/server/externalauth/provider.go
//   internal/server/externalauth/config.go

package externalauth

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testCallback = "https://dashboard.example.com/oauth/external/callback"

func opaqueForTest(value byte) string {
	return base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{value}, 32))
}

func fakeProviderConfig(origin string) ProviderConfig {
	return ProviderConfig{
		ID: "directory", DisplayName: "Directory", Audience: "dashboard-client",
		Issuer: origin, APIOrigin: origin, LoginURL: origin + "/login", CallbackURI: testCallback,
		CredentialEnv: "AXONHUB_TEST_EXTERNAL_CREDENTIAL",
	}
}

func fakeProvider(t *testing.T, handler http.HandlerFunc) (*Provider, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("AXONHUB_TEST_EXTERNAL_CREDENTIAL", opaqueForTest(19))
	p, err := newProvider(fakeProviderConfig(server.URL), testCallback)
	require.NoError(t, err)
	p.http.Transport.(*http.Transport).TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	return p, server
}

func providerJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = fmt.Fprint(w, body)
}

func TestExternalProviderIdentityValidation(t *testing.T) {
	for _, tc := range []struct {
		name, suffix string
		valid        bool
	}{
		{"minimal", `,"sub":"federated-α"`, true},
		{"opaque subject", `,"sub":" User "`, true},
		{"optional and additive", `,"sub":"person","email":"person@example.com","email_verified":false,"name":"Example Name","auth_time":0,"is_owner":true`, true},
		{"missing subject", "", false},
		{"empty subject", `,"sub":""`, false},
		{"null subject", `,"sub":null`, false},
		{"long subject", `,"sub":"` + strings.Repeat("α", 256) + `"`, false},
		{"wrong issuer", `,"sub":"person","iss":"https://other.example.com"`, false},
		{"duplicate subject", `,"sub":"person","s\u0075b":"other"`, false},
		{"wrong field case", `,"SUB":"person"`, false},
		{"surrogate", `,"sub":"\ud800"`, false},
		{"surrogate pair", `,"sub":"\ud83d\udc19"`, true},
		{"flag only", `,"sub":"person","email_verified":false`, false},
		{"invalid email", `,"sub":"person","email":"First <p@example.com>"`, false},
		{"null optional", `,"sub":"person","email_verified":null`, false},
		{"wrong type", `,"sub":"person","email":"p@example.com","email_verified":"false"`, false},
		{"empty name", `,"sub":"person","name":""`, false},
		{"negative time", `,"sub":"person","auth_time":-1`, false},
		{"overflow time", `,"sub":"person","auth_time":9223372036854775808`, false},
		{"oversized response", `,"sub":"person","unknown":"` + strings.Repeat("a", MaxBody) + `"`, false},
		{"invalid JSON", `,"sub":"person"` + "\x00", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := fakeProvider(t, func(w http.ResponseWriter, r *http.Request) {
				providerJSON(w, http.StatusOK, fmt.Sprintf(`{"iss":"https://%s"%s}`, r.Host, tc.suffix))
			})
			_, err := p.Redeem(t.Context(), opaqueForTest(1), opaqueForTest(2), opaqueForTest(3))
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, errProvider)
			}
		})
	}
}

func TestExternalProviderCreationBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, login, expires, id string
		valid                    bool
	}{
		{"permitted login", "/login?request_id=transaction", "300", opaqueForTest(2), true},
		{"different path", "/other", "5", opaqueForTest(2), false},
		{"dot segment", "/different/../login", "5", opaqueForTest(2), false},
		{"disallowed login origin", "https://other.example.com/login", "5", opaqueForTest(2), false},
		{"fragment", "/login#hidden", "5", opaqueForTest(2), false},
		{"noncanonical ID", "/login", "5", strings.Repeat("B", 43), false},
		{"invalid duration", "/login", "301", opaqueForTest(2), false},
		{"null duration", "/login", "null", opaqueForTest(2), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := fakeProvider(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, createPath, r.URL.Path)
				assert.Equal(t, "Bearer "+opaqueForTest(19), r.Header.Get("Authorization"))
				fields, err := ReadObject(r.Body)
				if !assert.NoError(t, err) {
					return
				}
				assert.Len(t, fields, 5)
				var got string
				wantFields := map[string]string{
					"audience": "dashboard-client", "redirect_uri": testCallback, "state": opaqueForTest(3),
					"code_challenge": digest(opaqueForTest(4)), "code_challenge_method": "S256",
				}
				for field, want := range wantFields {
					assert.True(t, Field(fields, field, &got, true))
					assert.Equal(t, want, got)
				}
				login := tc.login
				if strings.HasPrefix(login, "/") {
					login = "https://" + r.Host + login
				}
				providerJSON(w, http.StatusCreated, fmt.Sprintf(`{"request_id":%q,"login_url":%q,"expires_in":%s,"additive":true}`, tc.id, login, tc.expires))
			})
			v, err := p.Create(t.Context(), opaqueForTest(3), opaqueForTest(4))
			if tc.valid {
				require.NoError(t, err)
				require.Equal(t, tc.id, v.RequestID)
			} else {
				require.ErrorIs(t, err, errProvider)
			}
		})
	}
}

func TestExternalProviderTransportAndFailures(t *testing.T) {
	var calls, redirectCalls atomic.Int32
	redirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		redirectCalls.Add(1)
		w.WriteHeader(http.StatusTeapot)
	}))
	defer redirect.Close()

	t.Run("redirect prevented", func(t *testing.T) {
		p, _ := fakeProvider(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			http.Redirect(w, r, redirect.URL, http.StatusTemporaryRedirect)
		})
		_, err := p.Redeem(t.Context(), opaqueForTest(1), opaqueForTest(2), opaqueForTest(3))
		require.ErrorIs(t, err, errProvider)
		require.EqualValues(t, 1, calls.Load())
		require.Zero(t, redirectCalls.Load())
	})
	t.Run("untrusted certificate refused", func(t *testing.T) {
		p, _ := fakeProvider(t, func(w http.ResponseWriter, _ *http.Request) {
			t.Error("HTTP request reached an untrusted server")
		})
		p.http.Transport.(*http.Transport).TLSClientConfig = nil
		_, err := p.Create(t.Context(), opaqueForTest(1), opaqueForTest(2))
		require.ErrorIs(t, err, errProvider)
	})
	t.Run("lost response after send", func(t *testing.T) {
		var attempts atomic.Int32
		p, _ := fakeProvider(t, func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			connection, _, err := http.NewResponseController(w).Hijack()
			if assert.NoError(t, err) {
				_ = connection.Close()
			}
		})
		_, err := p.Redeem(t.Context(), opaqueForTest(1), opaqueForTest(2), opaqueForTest(3))
		require.ErrorIs(t, err, errProvider)
		require.EqualValues(t, 1, attempts.Load())
	})
	t.Run("timeout", func(t *testing.T) {
		var attempts atomic.Int32
		p, _ := fakeProvider(t, func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			_, _ = io.Copy(io.Discard, r.Body)
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
			}
		})
		p.http.Timeout = 100 * time.Millisecond
		_, err := p.Redeem(t.Context(), opaqueForTest(1), opaqueForTest(2), opaqueForTest(3))
		require.ErrorIs(t, err, errProvider)
		require.EqualValues(t, 1, attempts.Load())
	})
	for _, tc := range []struct {
		status int
		code   string
		retry  string
		after  time.Duration
		valid  bool
	}{
		{400, "INVALID_TOKEN", "", 0, true},
		{400, "INVALID_REQUEST", "", 0, true},
		{401, "UNAUTHORIZED_CLIENT", "", 0, true},
		{403, "REQUEST_NOT_ALLOWED", "", 0, false},
		{413, "INVALID_REQUEST", "", 0, true},
		{415, "INVALID_REQUEST", "", 0, true},
		{429, "RATE_LIMIT_EXCEEDED", "30", 30 * time.Second, true},
		{429, "RATE_LIMIT_EXCEEDED", "", 0, false},
		{500, "INTERNAL_ERROR", "", 0, true},
		{503, "SERVICE_UNAVAILABLE", "3", 3 * time.Second, true},
		{503, "SERVICE_UNAVAILABLE", "", 0, true},
		{503, "INTERNAL_ERROR", "", 0, false},
	} {
		t.Run(fmt.Sprintf("%d/%s/%s", tc.status, tc.code, tc.retry), func(t *testing.T) {
			p, _ := fakeProvider(t, func(w http.ResponseWriter, _ *http.Request) {
				if tc.retry != "" {
					w.Header().Set("Retry-After", tc.retry)
				}
				if tc.status == 401 {
					w.Header().Set("WWW-Authenticate", "Bearer")
				}
				providerJSON(w, tc.status, fmt.Sprintf(`{"error":%q,"message":"private upstream marker"}`, tc.code))
			})
			_, err := p.Redeem(t.Context(), opaqueForTest(1), opaqueForTest(2), opaqueForTest(3))
			require.Error(t, err)
			require.NotContains(t, err.Error(), "private upstream marker")
			if !tc.valid {
				require.ErrorIs(t, err, errProvider)
				return
			}
			var failure *ProviderError
			require.ErrorAs(t, err, &failure)
			require.Equal(t, tc.status, failure.Status)
			require.Equal(t, tc.after, failure.RetryAfter)
		})
	}
}
