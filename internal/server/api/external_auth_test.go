// 职责: Verify browser binding, replica-safe claims, and native dashboard sessions against local fixtures.
// 关联文件:
//   internal/server/api/external_auth.go
//   internal/server/biz/external_auth.go
//   internal/server/biz/external_auth_store.go

package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/contexts"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/enttest"
	"github.com/looplj/axonhub/internal/ent/externalauthtransaction"
	"github.com/looplj/axonhub/internal/ent/user"
	"github.com/looplj/axonhub/internal/pkg/xcache"
	"github.com/looplj/axonhub/internal/scopes"
	"github.com/looplj/axonhub/internal/server/biz"
	"github.com/looplj/axonhub/internal/server/db"
	"github.com/looplj/axonhub/internal/server/externalauth"
)

const (
	externalTestOrigin   = "https://dashboard.example.com"
	externalTestBasePath = "/tools"
	externalTestSecret   = "test-only-fake-service-credential-directory-example"
	externalTestToken    = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

type externalAuthFixture struct {
	db            *ent.Client
	auth          *biz.AuthService
	registry      *externalauth.Registry
	oidc          *biz.OIDCService
	oidcIssuer    string
	cfg           externalauth.Config
	transport     http.RoundTripper
	first, second *gin.Engine
	users         [2]*ent.User
	projectIDs    [2]int
	created       atomic.Int32
	redeemed      atomic.Int32
	mode          atomic.Int32
}

const (
	externalProfile = iota + 1
	externalUnlinked
	externalProviderBusy
	externalProviderLost
)

func externalTestDigest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func newExternalAuthFixture(t *testing.T) *externalAuthFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dsn := "file:" + filepath.Join(t.TempDir(), "external.db") + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	dialect := "sqlite3"
	var primary *ent.Client
	if postgres := os.Getenv("AXONHUB_EXTERNAL_AUTH_TEST_POSTGRES"); postgres != "" {
		dialect, dsn = "postgres", postgres
		primary = db.NewEntClient(db.Config{Dialect: dialect, DSN: dsn})
	} else {
		primary = enttest.NewEntClient(t, dialect, dsn)
	}
	t.Cleanup(func() { _ = primary.Close() })
	replica := db.NewEntClient(db.Config{Dialect: dialect, DSN: dsn, DisableAutoMigration: true})
	t.Cleanup(func() { _ = replica.Close() })
	f := &externalAuthFixture{db: primary}
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), primary))
	cache := xcache.Config{Mode: xcache.ModeMemory}
	system := biz.NewSystemService(biz.SystemServiceParams{CacheConfig: cache, Ent: primary})
	secret, err := biz.GenerateSecretKey()
	require.NoError(t, err)
	require.NoError(t, system.SetSecretKey(ctx, secret))
	users := biz.NewUserService(biz.UserServiceParams{CacheConfig: cache, Ent: primary})
	f.auth = biz.NewAuthService(biz.AuthServiceParams{SystemService: system, UserService: users, Ent: primary})
	password, err := biz.HashPassword("test-password")
	require.NoError(t, err)
	for i := range f.users {
		id := externalTestDigest(t.TempDir())[:10]
		created, err := primary.User.Create().SetEmail(fmt.Sprintf("user-%d-%s@example.com", i, id)).SetPassword(password).Save(ctx)
		require.NoError(t, err)
		f.users[i], err = primary.User.Get(ctx, created.ID)
		require.NoError(t, err)
		project, err := primary.Project.Create().SetName("project-" + id).Save(ctx)
		require.NoError(t, err)
		f.projectIDs[i] = project.ID
	}
	_, err = primary.UserProject.Create().SetUserID(f.users[0].ID).SetProjectID(f.projectIDs[0]).
		SetScopes([]string{string(scopes.ScopeReadAPIKeys)}).Save(ctx)
	require.NoError(t, err)

	t.Setenv("AXONHUB_TEST_EXTERNAL_KEY", externalTestDigest("local fixture encryption key"))
	t.Setenv("AXONHUB_TEST_EXTERNAL_DIRECTORY", externalTestSecret)
	t.Setenv("AXONHUB_TEST_EXTERNAL_PARTNER", externalTestSecret+"-other")
	pending := sync.Map{}
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		var input map[string]string
		if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&input)) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		assert.Len(t, input, 5)
		secret := externalTestSecret
		if input["audience"] == "partner" {
			secret += "-other"
		}
		assert.Equal(t, "Bearer "+secret, r.Header.Get("Authorization"))
		assert.Equal(t, externalTestOrigin+externalTestBasePath+externalauth.CallbackPath, input["redirect_uri"])
		switch r.URL.Path {
		case "/api/v1/auth/external/requests":
			f.created.Add(1)
			assert.Equal(t, "S256", input["code_challenge_method"])
			assert.True(t, externalauth.Opaque(input["state"]))
			id := externalTestDigest("provider-request:" + input["state"])
			pending.Store(id, input)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"request_id": id, "expires_in": 300,
				"login_url": "https://" + r.Host + "/login?request_id=" + id + "&state=" + input["state"],
			})
		case "/api/v1/auth/external/redirect-tokens/redeem":
			f.redeemed.Add(1)
			record, ok := pending.LoadAndDelete(input["request_id"])
			if !assert.True(t, ok) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			original := record.(map[string]string)
			assert.Equal(t, original["audience"], input["audience"])
			assert.Equal(t, original["code_challenge"], externalTestDigest(input["code_verifier"]))
			assert.NotEqual(t, input["code_verifier"], original["state"])
			assert.Equal(t, externalTestToken, input["token"])
			identity := map[string]any{"iss": "https://" + r.Host + "/" + input["audience"], "sub": "shared-subject"}
			switch f.mode.Load() {
			case externalProfile:
				identity["email"], identity["email_verified"], identity["is_owner"] = f.users[1].Email, true, true
				identity["role"], identity["project_id"] = "admin", f.projectIDs[1]
			case externalUnlinked:
				identity["sub"], identity["email"] = "unknown", f.users[0].Email
			case externalProviderBusy:
				w.Header().Set("Retry-After", "40")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, `{"error":"RATE_LIMIT_EXCEEDED","message":"private upstream value"}`)
				return
			case externalProviderLost:
				connection, _, err := http.NewResponseController(w).Hijack()
				if assert.NoError(t, err) {
					_ = connection.Close()
				}
				return
			}
			_ = json.NewEncoder(w).Encode(identity)
		default:
			t.Error("unexpected provider operation")
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(provider.Close)

	f.oidcIssuer = provider.URL + "/directory"
	oidc, err := biz.NewOIDCService(biz.OIDCServiceParams{
		Config: biz.OIDCConfig{Providers: []biz.OIDCProvider{{
			ID: "directory-oidc", Name: "directory-oidc",
			Issuer:  f.oidcIssuer,
			AuthURL: "https://idp.example/authorize", TokenURL: "https://idp.example/token",
			OIDCLoginOnly: true,
		}}},
		CacheConfig: cache,
		DB:          primary,
	})
	require.NoError(t, err)
	f.oidc = oidc

	cfg := externalauth.Config{Enabled: true, TransactionKeyEnv: "AXONHUB_TEST_EXTERNAL_KEY"}
	for i, id := range []string{"directory", "partner"} {
		cfg.Providers = append(cfg.Providers, externalauth.ProviderConfig{
			ID: id, DisplayName: id, Audience: id, Issuer: provider.URL + "/" + id,
			APIOrigin: provider.URL, LoginURL: provider.URL + "/login",
			CallbackURI: externalTestOrigin + externalTestBasePath + externalauth.CallbackPath, CredentialEnv: "AXONHUB_TEST_EXTERNAL_" + strings.ToUpper(id),
			Links: []externalauth.LinkConfig{{Subject: "shared-subject", UserID: f.users[i].ID, UserCreatedAt: f.users[i].CreatedAt}},
		})
	}
	// NewRegistry clones the system transport. Supply a locally trusted
	// httptest root while constructing the fixture, then restore the default.
	f.cfg = cfg
	f.transport = provider.Client().Transport
	defaultTransport := http.DefaultTransport
	http.DefaultTransport = f.transport
	f.registry, err = externalauth.NewRegistry(cfg, externalTestOrigin, externalTestBasePath)
	http.DefaultTransport = defaultTransport
	require.NoError(t, err)
	router := func(db *ent.Client) *gin.Engine {
		r := gin.New()
		NewExternalAuthHandlers(ExternalAuthHandlerParams{
			Registry: f.registry,
			Service:  biz.NewExternalAuthService(f.registry, db, f.auth, oidc),
		}).RegisterRoutes(r)
		return r
	}
	f.first, f.second = router(primary), router(replica)
	return f
}

func externalBrowserRequest(method, path, body string, cookies ...*http.Cookie) *http.Request {
	req := httptest.NewRequest(method, externalTestOrigin+path, strings.NewReader(body))
	req = req.WithContext(contexts.WithBasePath(req.Context(), externalTestBasePath))
	req.Header.Set("Origin", externalTestOrigin)
	req.Header.Set(externalRequestHeader, "1")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	return req
}

func serveExternal(r *gin.Engine, req *http.Request) *httptest.ResponseRecorder {
	result := httptest.NewRecorder()
	r.ServeHTTP(result, req)
	return result
}

type externalBrowserFlow struct {
	cookie *http.Cookie
	state  string
	id     string
}

func (f *externalAuthFixture) start(t *testing.T, provider, next string) externalBrowserFlow {
	t.Helper()
	res := serveExternal(f.first, externalBrowserRequest(http.MethodPost, externalauth.StartPath,
		fmt.Sprintf(`{"provider":%q,"returnPath":%q}`, provider, next)))
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	require.Equal(t, "no-store", res.Header().Get("Cache-Control"))
	require.Equal(t, "no-referrer", res.Header().Get("Referrer-Policy"))
	require.NotContains(t, res.Body.String(), externalTestSecret)
	cookies := res.Result().Cookies()
	require.Len(t, cookies, 1)
	require.True(t, cookies[0].Secure)
	require.True(t, cookies[0].HttpOnly)
	require.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)
	require.Equal(t, "/", cookies[0].Path)
	require.Empty(t, cookies[0].Domain)
	var body struct{ LoginURL string }
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &body))
	location, err := url.Parse(body.LoginURL)
	require.NoError(t, err)
	require.NotEmpty(t, location.Query().Get("state"))
	require.NotEmpty(t, location.Query().Get("request_id"))
	return externalBrowserFlow{cookies[0], location.Query().Get("state"), location.Query().Get("request_id")}
}

func (f externalBrowserFlow) request(cookies ...*http.Cookie) *http.Request {
	return externalBrowserRequest(http.MethodPost, externalauth.CallbackPath,
		fmt.Sprintf(`{"state":%q,"request_id":%q,"token":%q}`, f.state, f.id, externalTestToken), cookies...)
}

func (f *externalAuthFixture) session(t *testing.T, result *httptest.ResponseRecorder, expected *ent.User, returnPath string) *ent.User {
	t.Helper()
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	var session biz.ExternalSession
	require.NoError(t, json.Unmarshal(result.Body.Bytes(), &session))
	require.Equal(t, externalTestBasePath+returnPath, session.ReturnPath)
	require.NotEqual(t, session.Token, externalTestToken)
	account, err := f.auth.AuthenticateJWTToken(ent.NewContext(t.Context(), f.db), session.Token)
	require.NoError(t, err)
	require.Equal(t, expected.ID, account.ID)
	require.Equal(t, expected.Email, account.Email)
	require.False(t, account.IsOwner)
	cookies := result.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, -1, cookies[0].MaxAge)
	return account
}

func TestExternalAuthSessionsAndIndependentTabs(t *testing.T) {
	f := newExternalAuthFixture(t)
	first := f.start(t, "directory", "/project/requests")
	second := f.start(t, "partner", "")
	require.NotEqual(t, first.cookie.Name, second.cookie.Name)
	require.NotEqual(t, first.cookie.Value, second.cookie.Value)
	require.NotEqual(t, first.state, second.state)
	require.NotEqual(t, first.id, second.id)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	rows, err := f.db.ExternalAuthTransaction.Query().Where(externalauthtransaction.SlotHasPrefix("transaction:")).All(ctx)
	require.NoError(t, err)
	for _, row := range rows {
		require.NotContains(t, row.Payload, first.state)
		require.NotContains(t, row.Payload, first.cookie.Value)
		require.NotContains(t, row.Payload, first.id)
	}

	f.session(t, serveExternal(f.second, second.request(first.cookie, second.cookie)), f.users[1], "/project/playground")
	f.mode.Store(externalProfile)
	account := f.session(t, serveExternal(f.second, first.request(first.cookie, second.cookie)), f.users[0], "/project/requests")
	userContext := contexts.WithUser(authz.NewUserContext(t.Context(), account.ID), account)
	require.True(t, authz.HasScope(contexts.WithProjectID(userContext, f.projectIDs[0]), scopes.ScopeReadAPIKeys))
	require.False(t, authz.HasScope(contexts.WithProjectID(userContext, f.projectIDs[1]), scopes.ScopeReadAPIKeys))
	require.False(t, authz.HasScope(contexts.WithProjectID(userContext, f.projectIDs[0]), scopes.ScopeWriteAPIKeys))
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, first.request(first.cookie)).Code)
	require.EqualValues(t, 2, f.redeemed.Load())
	_, err = f.auth.AuthenticateUser(ent.NewContext(t.Context(), f.db), f.users[0].Email, "test-password")
	require.NoError(t, err)
}

func TestExternalAuthRejectsUnboundOrExpiredCallbacks(t *testing.T) {
	f := newExternalAuthFixture(t)
	badOrigin := externalBrowserRequest(http.MethodPost, externalauth.StartPath, `{"provider":"directory"}`)
	badOrigin.Header.Set("Origin", "https://foreign.example.com")
	badOrigin.Header.Set("X-Forwarded-Host", "dashboard.example.com")
	require.Equal(t, http.StatusForbidden, serveExternal(f.first, badOrigin).Code)
	badPath := externalBrowserRequest(http.MethodPost, externalauth.StartPath, `{"provider":"directory","returnPath":"//other.example.com"}`)
	require.Equal(t, http.StatusBadRequest, serveExternal(f.first, badPath).Code)
	require.Zero(t, f.created.Load())
	valid := f.start(t, "directory", "")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, valid.request()).Code)
	wrongCookie := *valid.cookie
	wrongCookie.Value = externalTestDigest("wrong browser")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, valid.request(&wrongCookie)).Code)
	wrongState := valid
	wrongState.state = externalTestDigest("state outside this flow")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, wrongState.request(valid.cookie)).Code)
	wrongID := valid
	wrongID.id = externalTestDigest("different upstream request")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, wrongID.request(valid.cookie)).Code)
	withExtra := externalBrowserRequest(http.MethodPost, externalauth.CallbackPath,
		fmt.Sprintf(`{"token":%q,"state":%q,"request_id":%q,"state":%q}`, externalTestToken, valid.state, valid.id, valid.state), valid.cookie)
	require.Equal(t, http.StatusBadRequest, serveExternal(f.first, withExtra).Code)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	_, err := f.db.ExternalAuthTransaction.Update().Where(externalauthtransaction.SlotHasPrefix("transaction:")).
		SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Save(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.second, valid.request(valid.cookie)).Code)
	require.Zero(t, f.redeemed.Load())
}

func TestExternalAuthReplicaClaimsAndFailureRecovery(t *testing.T) {
	f := newExternalAuthFixture(t)
	flow := f.start(t, "directory", "")
	const attempts = 12
	var successes, failures atomic.Int32
	var group sync.WaitGroup
	start := make(chan struct{})
	for i := range attempts {
		group.Go(func() {
			<-start
			route := f.first
			if i%2 == 0 {
				route = f.second
			}
			if serveExternal(route, flow.request(flow.cookie)).Code == http.StatusOK {
				successes.Add(1)
			} else {
				failures.Add(1)
			}
		})
	}
	close(start)
	group.Wait()
	require.EqualValues(t, 1, successes.Load())
	require.EqualValues(t, attempts-1, failures.Load())
	require.EqualValues(t, 1, f.redeemed.Load())

	f.mode.Store(externalProviderLost)
	lost := f.start(t, "directory", "")
	require.Equal(t, http.StatusServiceUnavailable, serveExternal(f.second, lost.request(lost.cookie)).Code)
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, lost.request(lost.cookie)).Code)
	require.EqualValues(t, 2, f.redeemed.Load())

	f.mode.Store(externalProviderBusy)
	busy := f.start(t, "directory", "")
	res := serveExternal(f.first, busy.request(busy.cookie))
	require.Equal(t, http.StatusTooManyRequests, res.Code)
	require.Equal(t, "40", res.Header().Get("Retry-After"))
	require.NotContains(t, res.Body.String(), "private upstream value")
	blocked := externalBrowserRequest(http.MethodPost, externalauth.StartPath, `{"provider":"directory"}`)
	require.Equal(t, http.StatusTooManyRequests, serveExternal(f.second, blocked).Code)
	require.EqualValues(t, 3, f.created.Load())
	require.EqualValues(t, 3, f.redeemed.Load())
}

func TestExternalAuthLocalAccountAndCallbackHeaders(t *testing.T) {
	f := newExternalAuthFixture(t)
	page := serveExternal(f.first, externalBrowserRequest(http.MethodGet, externalauth.CallbackPath, ""))
	require.Equal(t, http.StatusOK, page.Code)
	require.Equal(t, "no-store", page.Header().Get("Cache-Control"))
	require.Equal(t, "no-referrer", page.Header().Get("Referrer-Policy"))
	sum := sha256.Sum256([]byte(externalCallbackScript))
	require.Contains(t, page.Header().Get("Content-Security-Policy"), "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	require.Contains(t, page.Header().Get("Content-Security-Policy"), "worker-src 'none'")
	require.Equal(t, 1, bytes.Count(page.Body.Bytes(), []byte("<script>")))

	f.mode.Store(externalUnlinked)
	unlinked := f.start(t, "directory", "")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, unlinked.request(unlinked.cookie)).Code)
	f.mode.Store(0)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	_, err := f.db.User.UpdateOneID(f.users[0].ID).SetStatus(user.StatusDeactivated).Save(ctx)
	require.NoError(t, err)
	disabled := f.start(t, "directory", "")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.second, disabled.request(disabled.cookie)).Code)

	r := gin.New()
	NewExternalAuthHandlers(ExternalAuthHandlerParams{Registry: &externalauth.Registry{}}).RegisterRoutes(r)
	require.Len(t, r.Routes(), 1)
	require.Equal(t, http.StatusNotFound, serveExternal(r,
		externalBrowserRequest(http.MethodPost, externalauth.StartPath, `{"provider":"directory"}`)).Code)
	protectivePage := serveExternal(r, externalBrowserRequest(http.MethodGet, externalauth.CallbackPath, ""))
	require.Equal(t, http.StatusNotFound, protectivePage.Code)
	require.Contains(t, protectivePage.Body.String(), `data-enabled="false"`)
	require.Equal(t, "no-store", protectivePage.Header().Get("Cache-Control"))
}

func TestExternalAuthRespectsOIDCOnlyLoginPolicies(t *testing.T) {
	f := newExternalAuthFixture(t)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))

	_, err := f.db.User.UpdateOneID(f.users[0].ID).SetPassword(biz.OIDC_ONLY_PLACEHOLDER).Save(ctx)
	require.NoError(t, err)
	placeholder := f.start(t, "directory", "")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, placeholder.request(placeholder.cookie)).Code)

	// Supply a usable password so only the per-provider policy can deny entry.
	password, err := biz.HashPassword("test-password")
	require.NoError(t, err)
	_, err = f.db.User.UpdateOneID(f.users[0].ID).SetPassword(password).Save(ctx)
	require.NoError(t, err)
	_, err = f.db.OIDCIdentity.Create().
		SetIssuer(f.oidcIssuer).SetSubject("oidc-only-subject").SetUserID(f.users[0].ID).Save(ctx)
	require.NoError(t, err)
	restricted := f.start(t, "directory", "")
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, restricted.request(restricted.cookie)).Code)

	allowed := f.start(t, "partner", "")
	f.session(t, serveExternal(f.first, allowed.request(allowed.cookie)), f.users[1], "/project/playground")
}

func TestExternalAuthRejectsRecreatedAccount(t *testing.T) {
	f := newExternalAuthFixture(t)
	flow := f.start(t, "directory", "")

	cfg := f.cfg
	cfg.Providers = append([]externalauth.ProviderConfig(nil), f.cfg.Providers...)
	cfg.Providers[0].Links = append([]externalauth.LinkConfig(nil), f.cfg.Providers[0].Links...)
	cfg.Providers[0].Links[0].UserCreatedAt = cfg.Providers[0].Links[0].UserCreatedAt.Add(time.Second)

	defaultTransport := http.DefaultTransport
	http.DefaultTransport = f.transport
	registry, err := externalauth.NewRegistry(cfg, externalTestOrigin, externalTestBasePath)
	http.DefaultTransport = defaultTransport
	require.NoError(t, err)
	r := gin.New()
	NewExternalAuthHandlers(ExternalAuthHandlerParams{
		Registry: registry,
		Service:  biz.NewExternalAuthService(registry, f.db, f.auth, f.oidc),
	}).RegisterRoutes(r)

	require.Equal(t, http.StatusUnauthorized, serveExternal(r, flow.request(flow.cookie)).Code)
	require.EqualValues(t, 1, f.redeemed.Load())
}

func TestExternalAuthOwnerUsesRootDefault(t *testing.T) {
	f := newExternalAuthFixture(t)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	_, err := f.db.User.UpdateOneID(f.users[1].ID).SetIsOwner(true).Save(ctx)
	require.NoError(t, err)

	flow := f.start(t, "partner", "")
	result := serveExternal(f.first, flow.request(flow.cookie))
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	var session biz.ExternalSession
	require.NoError(t, json.Unmarshal(result.Body.Bytes(), &session))
	require.Equal(t, externalTestBasePath+"/", session.ReturnPath)

	account, err := f.auth.AuthenticateJWTToken(ent.NewContext(t.Context(), f.db), session.Token)
	require.NoError(t, err)
	require.True(t, account.IsOwner)
}

func TestExternalAuthCooldownExpires(t *testing.T) {
	f := newExternalAuthFixture(t)
	f.mode.Store(externalProviderBusy)
	busy := f.start(t, "directory", "")
	result := serveExternal(f.first, busy.request(busy.cookie))
	require.Equal(t, http.StatusTooManyRequests, result.Code)
	require.Equal(t, "40", result.Header().Get("Retry-After"))

	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	_, err := f.db.ExternalAuthTransaction.Update().
		Where(externalauthtransaction.SlotHasPrefix("cooldown:")).
		SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Save(ctx)
	require.NoError(t, err)
	f.mode.Store(0)
	f.start(t, "directory", "")
}
