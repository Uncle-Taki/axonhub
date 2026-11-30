// 职责: Verify browser binding, replica-safe claims, authoritative policy reads, and native dashboard sessions against local fixtures.
// 关联文件:
//   internal/server/api/external_auth.go
//   internal/server/biz/external_auth.go
//   internal/server/biz/external_auth_store.go
//   internal/server/biz/oidc.go

package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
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
	"github.com/looplj/axonhub/internal/ent/intercept"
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

type externalFakeRequest struct {
	audience  string
	callback  string
	challenge string
	token     string
	expiresAt time.Time
	consumed  bool
}

// externalFakeProvider is a rejection-capable local model of the v1 provider.
// Each create binds a distinct opaque token to the request ID, audience, exact
// callback and S256 challenge. Redemption validates every binding before an
// atomic single-use consumption.
type externalFakeProvider struct {
	mu       sync.Mutex
	requests map[string]*externalFakeRequest
}

func newExternalFakeProvider() *externalFakeProvider {
	return &externalFakeProvider{requests: make(map[string]*externalFakeRequest)}
}

func (p *externalFakeProvider) create(audience, callback, state, challenge, token string, expiresAt time.Time) string {
	id := externalTestDigest("provider-request:" + state)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests[id] = &externalFakeRequest{
		audience: audience, callback: callback, challenge: challenge,
		token: token, expiresAt: expiresAt,
	}
	return id
}

func (p *externalFakeProvider) token(id string) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	record := p.requests[id]
	if record == nil {
		return "", false
	}
	return record.token, true
}

func (p *externalFakeProvider) isConsumed(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	record := p.requests[id]
	return record != nil && record.consumed
}

func (p *externalFakeProvider) expire(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if record := p.requests[id]; record != nil {
		record.expiresAt = time.Now().Add(-time.Second)
	}
}

func (p *externalFakeProvider) corruptChallenge(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if record := p.requests[id]; record != nil {
		record.challenge = externalTestDigest("unrelated verifier")
	}
}

// consume validates every binding and marks the token used in one critical
// section. A rejected binding never changes the record.
func (p *externalFakeProvider) consume(token, id, audience, callback, verifier string) (*externalFakeRequest, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	record := p.requests[id]
	if record == nil || record.consumed || !time.Now().Before(record.expiresAt) ||
		record.audience != audience || record.callback != callback ||
		subtle.ConstantTimeCompare([]byte(record.token), []byte(token)) != 1 ||
		subtle.ConstantTimeCompare([]byte(record.challenge), []byte(externalTestDigest(verifier))) != 1 {
		return nil, false
	}
	record.consumed = true
	return record, true
}

type externalAuthFixture struct {
	db             *ent.Client
	auth           *biz.AuthService
	registry       *externalauth.Registry
	oidc           *biz.OIDCService
	oidcIssuer     string
	oidcCfg        biz.OIDCConfig
	cache          xcache.Config
	cfg            externalauth.Config
	transport      http.RoundTripper
	providerURL    string
	providerClient *http.Client
	fake           *externalFakeProvider
	credentials    map[string]string
	first, second  *gin.Engine
	firstService   *biz.ExternalAuthService
	secondService  *biz.ExternalAuthService
	users          [2]*ent.User
	projectIDs     [2]int
	dsn            string
	dialect        string

	created        atomic.Int32
	redeemAttempts atomic.Int32
	consumed       atomic.Int32
	sessions       atomic.Int32
	mode           atomic.Int32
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

func externalTestOpaque() string {
	var b [32]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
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
	f := &externalAuthFixture{
		db: primary, dialect: dialect, dsn: dsn,
		fake: newExternalFakeProvider(), credentials: map[string]string{},
	}
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), primary))
	cache := xcache.Config{Mode: xcache.ModeMemory}
	f.cache = cache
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
	f.credentials["directory"] = externalTestSecret
	f.credentials["partner"] = externalTestSecret + "-other"

	provider := httptest.NewTLSServer(http.HandlerFunc(f.providerHandler(t)))
	t.Cleanup(provider.Close)
	f.providerURL = provider.URL
	f.providerClient = provider.Client()

	f.oidcIssuer = provider.URL + "/directory"
	f.oidcCfg = biz.OIDCConfig{Providers: []biz.OIDCProvider{{
		ID: "directory-oidc", Name: "directory-oidc",
		Issuer:  f.oidcIssuer,
		AuthURL: "https://idp.example/authorize", TokenURL: "https://idp.example/token",
		OIDCLoginOnly: true,
	}}}
	oidc, err := biz.NewOIDCService(biz.OIDCServiceParams{Config: f.oidcCfg, CacheConfig: cache, DB: primary})
	require.NoError(t, err)
	f.oidc = oidc
	f.auth.OIDCService = oidc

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
	f.first, f.firstService = f.newRouter(primary, oidc)
	f.second, f.secondService = f.newRouter(replica, oidc)
	return f
}

func (f *externalAuthFixture) newRouter(entClient *ent.Client, oidc *biz.OIDCService) (*gin.Engine, *biz.ExternalAuthService) {
	service := biz.NewExternalAuthService(f.registry, entClient, f.auth, oidc)
	r := gin.New()
	NewExternalAuthHandlers(ExternalAuthHandlerParams{Registry: f.registry, Service: service}).RegisterRoutes(r)
	return r, service
}

func (f *externalAuthFixture) providerHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		if r.URL.Path != "/api/v1/auth/external/requests" && r.URL.Path != "/api/v1/auth/external/redirect-tokens/redeem" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		audience, authed := f.authenticate(r)
		if !authed {
			providerError(w, http.StatusUnauthorized, "UNAUTHORIZED_CLIENT", "Client authentication failed.")
			return
		}
		fields, err := externalauth.ReadObject(r.Body)
		if err != nil {
			providerError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid authentication request.")
			return
		}
		if r.URL.Path == "/api/v1/auth/external/requests" {
			f.createProviderRequest(t, w, fields, audience)
			return
		}
		f.redeemProviderToken(t, w, fields, audience)
	}
}

func (f *externalAuthFixture) authenticate(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	for audience, secret := range f.credentials {
		if header == "Bearer "+secret {
			return audience, true
		}
	}
	return "", false
}

func (f *externalAuthFixture) createProviderRequest(t *testing.T, w http.ResponseWriter, fields map[string]json.RawMessage, audience string) {
	var bodyAudience, callback, state, challenge, method string
	if len(fields) != 5 ||
		!externalauth.Field(fields, "audience", &bodyAudience, true) ||
		!externalauth.Field(fields, "redirect_uri", &callback, true) ||
		!externalauth.Field(fields, "state", &state, true) || !externalauth.Opaque(state) ||
		!externalauth.Field(fields, "code_challenge", &challenge, true) || !externalauth.Opaque(challenge) ||
		!externalauth.Field(fields, "code_challenge_method", &method, true) || method != "S256" ||
		callback != externalTestOrigin+externalTestBasePath+externalauth.CallbackPath ||
		bodyAudience != audience {
		providerError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid authentication request.")
		return
	}
	f.created.Add(1)
	token := externalTestOpaque()
	expiresAt := time.Now().Add(time.Minute)
	id := f.fake.create(bodyAudience, callback, state, challenge, token, expiresAt)
	providerJSON(w, http.StatusCreated, map[string]any{
		"request_id": id, "expires_in": 300,
		"login_url": f.providerURL + "/login?request_id=" + id + "&state=" + state,
	})
}

func (f *externalAuthFixture) redeemProviderToken(t *testing.T, w http.ResponseWriter, fields map[string]json.RawMessage, audience string) {
	var token, requestID, bodyAudience, callback, verifier string
	if len(fields) != 5 ||
		!externalauth.Field(fields, "token", &token, true) || !externalauth.Opaque(token) ||
		!externalauth.Field(fields, "request_id", &requestID, true) || !externalauth.Opaque(requestID) ||
		!externalauth.Field(fields, "audience", &bodyAudience, true) ||
		!externalauth.Field(fields, "redirect_uri", &callback, true) ||
		!externalauth.Field(fields, "code_verifier", &verifier, true) || !externalauth.Opaque(verifier) ||
		bodyAudience != audience {
		providerError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid authentication request.")
		return
	}
	f.redeemAttempts.Add(1)
	if f.mode.Load() == externalProviderBusy {
		w.Header().Set("Retry-After", "40")
		providerError(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many authentication requests.")
		return
	}
	record, ok := f.fake.consume(token, requestID, bodyAudience, callback, verifier)
	if !ok {
		providerError(w, http.StatusBadRequest, "INVALID_TOKEN", "Authentication exchange failed.")
		return
	}
	f.consumed.Add(1)
	if f.mode.Load() == externalProviderLost {
		connection, _, err := http.NewResponseController(w).Hijack()
		if assert.NoError(t, err) {
			_ = connection.Close()
		}
		return
	}
	providerJSON(w, http.StatusOK, f.identity(record))
}

func (f *externalAuthFixture) identity(record *externalFakeRequest) map[string]any {
	identity := map[string]any{
		"iss": f.providerURL + "/" + record.audience,
		"sub": "shared-subject",
	}
	switch f.mode.Load() {
	case externalProfile:
		identity["email"], identity["email_verified"], identity["is_owner"] = f.users[1].Email, true, true
		identity["role"], identity["project_id"] = "admin", f.projectIDs[1]
	case externalUnlinked:
		identity["sub"], identity["email"] = "unknown", f.users[0].Email
	}
	return identity
}

func providerJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func providerError(w http.ResponseWriter, status int, code, message string) {
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	providerJSON(w, status, map[string]string{"error": code, "message": message})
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
	token  string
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
	requestID := location.Query().Get("request_id")
	require.NotEmpty(t, location.Query().Get("state"))
	require.NotEmpty(t, requestID)
	token, ok := f.fake.token(requestID)
	require.True(t, ok)
	return externalBrowserFlow{cookies[0], location.Query().Get("state"), requestID, token}
}

func (f externalBrowserFlow) request(cookies ...*http.Cookie) *http.Request {
	return f.requestWithToken(f.token, cookies...)
}

func (f externalBrowserFlow) requestWithToken(token string, cookies ...*http.Cookie) *http.Request {
	return externalBrowserRequest(http.MethodPost, externalauth.CallbackPath,
		fmt.Sprintf(`{"state":%q,"request_id":%q,"token":%q}`, f.state, f.id, token), cookies...)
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
	f.sessions.Add(1)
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
	require.NotEqual(t, first.token, second.token)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	rows, err := f.db.ExternalAuthTransaction.Query().Where(externalauthtransaction.SlotHasPrefix("transaction:")).All(ctx)
	require.NoError(t, err)
	for _, row := range rows {
		require.NotContains(t, row.Payload, first.state)
		require.NotContains(t, row.Payload, first.cookie.Value)
		require.NotContains(t, row.Payload, first.id)
		require.NotContains(t, row.Payload, first.token)
	}

	f.session(t, serveExternal(f.second, second.request(first.cookie, second.cookie)), f.users[1], "/project/playground")
	f.mode.Store(externalProfile)
	account := f.session(t, serveExternal(f.second, first.request(first.cookie, second.cookie)), f.users[0], "/project/requests")
	userContext := contexts.WithUser(authz.NewUserContext(t.Context(), account.ID), account)
	require.True(t, authz.HasScope(contexts.WithProjectID(userContext, f.projectIDs[0]), scopes.ScopeReadAPIKeys))
	require.False(t, authz.HasScope(contexts.WithProjectID(userContext, f.projectIDs[1]), scopes.ScopeReadAPIKeys))
	require.False(t, authz.HasScope(contexts.WithProjectID(userContext, f.projectIDs[0]), scopes.ScopeWriteAPIKeys))
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, first.request(first.cookie)).Code)
	require.EqualValues(t, 2, f.redeemAttempts.Load())
	require.EqualValues(t, 2, f.consumed.Load())
	require.EqualValues(t, 2, f.sessions.Load())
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
		fmt.Sprintf(`{"token":%q,"state":%q,"request_id":%q,"state":%q}`, valid.token, valid.state, valid.id, valid.state), valid.cookie)
	require.Equal(t, http.StatusBadRequest, serveExternal(f.first, withExtra).Code)
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	_, err := f.db.ExternalAuthTransaction.Update().Where(externalauthtransaction.SlotHasPrefix("transaction:")).
		SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Save(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.second, valid.request(valid.cookie)).Code)
	require.Zero(t, f.redeemAttempts.Load())
	require.Zero(t, f.consumed.Load())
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
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.EqualValues(t, 1, f.consumed.Load())

	f.mode.Store(externalProviderLost)
	lost := f.start(t, "directory", "")
	require.Equal(t, http.StatusServiceUnavailable, serveExternal(f.second, lost.request(lost.cookie)).Code)
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, lost.request(lost.cookie)).Code)
	require.EqualValues(t, 2, f.redeemAttempts.Load())
	require.EqualValues(t, 2, f.consumed.Load())

	f.mode.Store(externalProviderBusy)
	busy := f.start(t, "directory", "")
	res := serveExternal(f.first, busy.request(busy.cookie))
	require.Equal(t, http.StatusTooManyRequests, res.Code)
	require.Equal(t, "40", res.Header().Get("Retry-After"))
	require.NotContains(t, res.Body.String(), "private upstream value")
	blocked := externalBrowserRequest(http.MethodPost, externalauth.StartPath, `{"provider":"directory"}`)
	require.Equal(t, http.StatusTooManyRequests, serveExternal(f.second, blocked).Code)
	require.EqualValues(t, 3, f.created.Load())
	require.EqualValues(t, 3, f.redeemAttempts.Load())
	require.EqualValues(t, 2, f.consumed.Load())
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

	// The shared password-login helper keeps its previous OIDC-only behavior.
	_, err = f.auth.AuthenticateUser(ent.NewContext(t.Context(), f.db), f.users[0].Email, "test-password")
	require.ErrorIs(t, err, biz.ErrOIDCLoginRequired)
	_, err = f.auth.AuthenticateUser(ent.NewContext(t.Context(), f.db), f.users[1].Email, "test-password")
	require.NoError(t, err)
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
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.EqualValues(t, 1, f.consumed.Load())
}

// TestExternalAuthRejectsDeletedAccount keeps the soft-deleted account path
// fail-closed: the primary lookup ignores deleted rows instead of signing a
// session for a user that no longer exists.
func TestExternalAuthRejectsDeletedAccount(t *testing.T) {
	f := newExternalAuthFixture(t)
	flow := f.start(t, "directory", "")
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	require.NoError(t, f.db.User.DeleteOneID(f.users[0].ID).Exec(ctx))

	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.EqualValues(t, 1, f.consumed.Load())
	require.Zero(t, f.sessions.Load())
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

// TestExternalAuthPolicyReadFailureFailsClosed proves that a failed OIDC
// identity/policy read after redemption produces the generic unavailable
// response, never a native session, and never invokes token signing.
func TestExternalAuthPolicyReadFailureFailsClosed(t *testing.T) {
	f := newExternalAuthFixture(t)
	var failOIDC atomic.Bool
	f.db.OIDCIdentity.Intercept(intercept.Func(func(context.Context, intercept.Query) error {
		if failOIDC.Load() {
			return errors.New("injected OIDC identity read failure")
		}
		return nil
	}))
	var signing atomic.Int32
	f.firstService.SetTokenSignerForTest(func(context.Context, *ent.User) (string, error) {
		signing.Add(1)
		return "must-not-be-issued", nil
	})

	flow := f.start(t, "directory", "")
	failOIDC.Store(true)
	result := serveExternal(f.first, flow.request(flow.cookie))
	require.Equal(t, http.StatusServiceUnavailable, result.Code, result.Body.String())
	require.NotContains(t, result.Body.String(), "token")
	require.Zero(t, signing.Load(), "policy failure must not reach native signing")
	require.EqualValues(t, 1, f.redeemAttempts.Load(), "redemption happens before the policy read")
	require.EqualValues(t, 1, f.consumed.Load())

	// The local flow was claimed and redeemed. A failed policy decision must not
	// be retried automatically or replayed by the consumer.
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.Zero(t, signing.Load())
}

// TestExternalAuthUsesPrimaryPolicySnapshot uses a genuinely separate stale
// reader. A restriction that exists only on the primary must deny the external
// login, and a loaded empty edge must not trigger a fallback reader query.
func TestExternalAuthUsesPrimaryPolicySnapshot(t *testing.T) {
	f := newExternalAuthFixture(t)
	if f.dialect != "sqlite3" {
		t.Skip("stale SQLite snapshot fixture is only available for sqlite3")
	}
	replicaPath := filepath.Join(t.TempDir(), "stale.db")
	snapshotSQLite(t, f.dsn, replicaPath)
	stale := db.NewEntClient(db.Config{Dialect: "sqlite3", DSN: "file:" + replicaPath, DisableAutoMigration: true})
	t.Cleanup(func() { _ = stale.Close() })
	var staleQueries atomic.Int32
	stale.OIDCIdentity.Intercept(intercept.Func(func(context.Context, intercept.Query) error {
		staleQueries.Add(1)
		return nil
	}))
	staleOIDC, err := biz.NewOIDCService(biz.OIDCServiceParams{Config: f.oidcCfg, CacheConfig: f.cache, DB: stale})
	require.NoError(t, err)
	r, _ := f.newRouter(f.db, staleOIDC)

	// An eligible user with no OIDC identities signs in using the eager edge.
	empty := f.start(t, "partner", "")
	f.session(t, serveExternal(r, empty.request(empty.cookie)), f.users[1], "/project/playground")
	require.Zero(t, staleQueries.Load(), "loaded empty edge must not fall back to the stale reader")

	// Add the restriction only to the primary. The stale reader cannot see it.
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	_, err = f.db.OIDCIdentity.Create().
		SetIssuer(f.oidcIssuer).SetSubject("primary-only-restriction").SetUserID(f.users[0].ID).Save(ctx)
	require.NoError(t, err)

	restricted := f.start(t, "directory", "")
	require.Equal(t, http.StatusUnauthorized, serveExternal(r, restricted.request(restricted.cookie)).Code)
	require.Zero(t, staleQueries.Load(), "policy must be evaluated from the primary snapshot")
	require.True(t, f.fake.isConsumed(restricted.id))
}

// TestExternalAuthClaimReadFailureDoesNotRedeem proves that an uncertain local
// read stops before any provider call and leaves the flow usable for a retry.
func TestExternalAuthClaimReadFailureDoesNotRedeem(t *testing.T) {
	f := newExternalAuthFixture(t)
	flow := f.start(t, "directory", "")
	var failTransactions atomic.Bool
	f.db.ExternalAuthTransaction.Intercept(intercept.Func(func(context.Context, intercept.Query) error {
		if failTransactions.Load() {
			return errors.New("injected transaction read failure")
		}
		return nil
	}))
	failTransactions.Store(true)
	require.Equal(t, http.StatusServiceUnavailable, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.Zero(t, f.redeemAttempts.Load())
	require.Zero(t, f.consumed.Load())

	failTransactions.Store(false)
	f.session(t, serveExternal(f.first, flow.request(flow.cookie)), f.users[0], "/project/playground")
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.EqualValues(t, 1, f.consumed.Load())
}

// TestExternalAuthClaimDeleteWithoutEffectDoesNotRedeem models an ambiguous
// local claim: the conditional DELETE changes no row, so the flow must deny and
// must not call the provider.
func TestExternalAuthClaimDeleteWithoutEffectDoesNotRedeem(t *testing.T) {
	f := newExternalAuthFixture(t)
	if f.dialect != "sqlite3" {
		t.Skip("delete trigger fixture is only available for sqlite3")
	}
	flow := f.start(t, "directory", "")
	raw, err := sql.Open("sqlite3", f.dsn)
	require.NoError(t, err)
	defer raw.Close()
	_, err = raw.Exec(`CREATE TRIGGER external_auth_block_claim BEFORE DELETE ON external_auth_transactions
		WHEN OLD.slot LIKE 'transaction:%' BEGIN SELECT RAISE(IGNORE); END`)
	require.NoError(t, err)

	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.Zero(t, f.redeemAttempts.Load())
	require.Zero(t, f.consumed.Load())

	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), f.db))
	rows, err := f.db.ExternalAuthTransaction.Query().Where(externalauthtransaction.SlotHasPrefix("transaction:")).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, rows, "the claimed flow must remain when the delete had no effect")

	_, err = raw.Exec("DROP TRIGGER external_auth_block_claim")
	require.NoError(t, err)
	f.session(t, serveExternal(f.first, flow.request(flow.cookie)), f.users[0], "/project/playground")
}

// TestExternalAuthSigningFailureDoesNotIssueSession proves that native signing
// failure yields no credential and consumes the local flow exactly once.
func TestExternalAuthSigningFailureDoesNotIssueSession(t *testing.T) {
	f := newExternalAuthFixture(t)
	var signing atomic.Int32
	f.firstService.SetTokenSignerForTest(func(context.Context, *ent.User) (string, error) {
		signing.Add(1)
		return "", errors.New("injected signing failure")
	})
	flow := f.start(t, "directory", "")
	result := serveExternal(f.first, flow.request(flow.cookie))
	require.Equal(t, http.StatusServiceUnavailable, result.Code)
	require.NotContains(t, result.Body.String(), "token")
	require.EqualValues(t, 1, signing.Load())
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.EqualValues(t, 1, f.consumed.Load())
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.EqualValues(t, 1, f.redeemAttempts.Load())
}

// TestExternalAuthProviderBindingsAreSingleUse exercises the rejection-capable
// fixture directly: every binding must be checked before consumption.
func TestExternalAuthProviderBindingsAreSingleUse(t *testing.T) {
	f := newExternalAuthFixture(t)
	verifier := externalTestOpaque()
	token, requestID := f.createDirect(t, "directory", verifier)

	check := func(name string, mutate func(*map[string]string)) {
		t.Helper()
		body := map[string]string{
			"token": token, "request_id": requestID, "audience": "directory",
			"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
			"code_verifier": verifier,
		}
		mutate(&body)
		require.Equal(t, http.StatusBadRequest, f.redeemDirect(t, body).StatusCode, name)
		require.False(t, f.fake.isConsumed(requestID), name+" must not consume the token")
	}
	check("wrong verifier", func(b *map[string]string) { (*b)["code_verifier"] = externalTestOpaque() })
	check("wrong audience", func(b *map[string]string) { (*b)["audience"] = "partner" })
	check("wrong request id", func(b *map[string]string) { (*b)["request_id"] = externalTestDigest("other") })
	check("wrong callback", func(b *map[string]string) { (*b)["redirect_uri"] = externalTestOrigin + "/other" })
	check("wrong token", func(b *map[string]string) { (*b)["token"] = externalTestToken })

	require.Equal(t, http.StatusOK, f.redeemDirect(t, map[string]string{
		"token": token, "request_id": requestID, "audience": "directory",
		"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"code_verifier": verifier,
	}).StatusCode)
	require.True(t, f.fake.isConsumed(requestID))
	require.EqualValues(t, 1, f.consumed.Load())
	// Replay of the consumed token fails.
	require.Equal(t, http.StatusBadRequest, f.redeemDirect(t, map[string]string{
		"token": token, "request_id": requestID, "audience": "directory",
		"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"code_verifier": verifier,
	}).StatusCode)
}

func TestExternalAuthProviderRejectsInvalidClientCredentials(t *testing.T) {
	f := newExternalAuthFixture(t)
	body, err := json.Marshal(map[string]string{
		"audience": "directory", "redirect_uri": externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"state": externalTestOpaque(), "code_challenge": externalTestOpaque(), "code_challenge_method": "S256",
	})
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, f.providerURL+"/api/v1/auth/external/requests", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer wrong-credential")
	res, err := f.providerClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
	require.Equal(t, "Bearer", res.Header.Get("WWW-Authenticate"))
	var failure struct{ Error, Message string }
	require.NoError(t, json.NewDecoder(res.Body).Decode(&failure))
	require.Equal(t, "UNAUTHORIZED_CLIENT", failure.Error)
	require.NotEmpty(t, failure.Message)
}

// TestExternalAuthAbandonsLocalFlowAfterProviderRejection proves that a
// provider rejection consumes the local claim and is not retried.
func TestExternalAuthAbandonsLocalFlowAfterProviderRejection(t *testing.T) {
	f := newExternalAuthFixture(t)
	flow := f.start(t, "directory", "")
	f.fake.corruptChallenge(flow.id)
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.EqualValues(t, 1, f.redeemAttempts.Load())
	require.Zero(t, f.consumed.Load())
	require.Equal(t, http.StatusUnauthorized, serveExternal(f.first, flow.request(flow.cookie)).Code)
	require.EqualValues(t, 1, f.redeemAttempts.Load(), "the consumer must not retry a spent local flow")
}

func TestExternalAuthProviderTokenExpiry(t *testing.T) {
	f := newExternalAuthFixture(t)
	verifier := externalTestOpaque()
	token, requestID := f.createDirect(t, "directory", verifier)
	f.fake.expire(requestID)
	require.Equal(t, http.StatusBadRequest, f.redeemDirect(t, map[string]string{
		"token": token, "request_id": requestID, "audience": "directory",
		"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"code_verifier": verifier,
	}).StatusCode)
	require.False(t, f.fake.isConsumed(requestID))
}

func TestExternalAuthSameSubjectDistinctIssuers(t *testing.T) {
	f := newExternalAuthFixture(t)
	for _, audience := range []string{"directory", "partner"} {
		verifier := externalTestOpaque()
		token, requestID := f.createDirect(t, audience, verifier)
		res := f.redeemDirect(t, map[string]string{
			"token": token, "request_id": requestID, "audience": audience,
			"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
			"code_verifier": verifier,
		})
		require.Equal(t, http.StatusOK, res.StatusCode)
	}
	require.EqualValues(t, 2, f.consumed.Load())
}

func TestExternalAuthProviderConcurrentRedemption(t *testing.T) {
	f := newExternalAuthFixture(t)
	verifier := externalTestOpaque()
	token, requestID := f.createDirect(t, "directory", verifier)
	var successes atomic.Int32
	var group sync.WaitGroup
	start := make(chan struct{})
	for range 8 {
		group.Go(func() {
			<-start
			res, err := f.redeemDirectNoFail(map[string]string{
				"token": token, "request_id": requestID, "audience": "directory",
				"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
				"code_verifier": verifier,
			})
			if err == nil && res.StatusCode == http.StatusOK {
				successes.Add(1)
			}
		})
	}
	close(start)
	group.Wait()
	require.EqualValues(t, 1, successes.Load())
	require.EqualValues(t, 1, f.consumed.Load())
}

func TestExternalAuthProviderTokenSwapAcrossRequests(t *testing.T) {
	f := newExternalAuthFixture(t)
	verifierA, verifierB := externalTestOpaque(), externalTestOpaque()
	tokenA, requestA := f.createDirect(t, "directory", verifierA)
	tokenB, requestB := f.createDirect(t, "partner", verifierB)
	require.NotEqual(t, tokenA, tokenB)
	require.NotEqual(t, requestA, requestB)

	// Token A presented for request B must fail and must not consume B.
	require.Equal(t, http.StatusBadRequest, f.redeemDirect(t, map[string]string{
		"token": tokenA, "request_id": requestB, "audience": "partner",
		"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"code_verifier": verifierB,
	}).StatusCode)
	require.False(t, f.fake.isConsumed(requestB))

	require.Equal(t, http.StatusOK, f.redeemDirect(t, map[string]string{
		"token": tokenB, "request_id": requestB, "audience": "partner",
		"redirect_uri":  externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"code_verifier": verifierB,
	}).StatusCode)
	require.EqualValues(t, 1, f.consumed.Load())
}

// snapshotSQLite writes a consistent point-in-time copy of a SQLite database.
func snapshotSQLite(t *testing.T, dsn, destination string) {
	t.Helper()
	raw, err := sql.Open("sqlite3", dsn)
	require.NoError(t, err)
	defer raw.Close()
	escaped := strings.ReplaceAll(destination, "'", "''")
	_, err = raw.Exec("VACUUM INTO '" + escaped + "'")
	require.NoError(t, err)
}

func (f *externalAuthFixture) createDirect(t *testing.T, audience, verifier string) (token, requestID string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{
		"audience": audience, "redirect_uri": externalTestOrigin + externalTestBasePath + externalauth.CallbackPath,
		"state": externalTestOpaque(), "code_challenge": externalTestDigest(verifier), "code_challenge_method": "S256",
	})
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, f.providerURL+"/api/v1/auth/external/requests", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+f.credentials[audience])
	res, err := f.providerClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var created struct {
		RequestID string `json:"request_id"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&created))
	token, ok := f.fake.token(created.RequestID)
	require.True(t, ok)
	return token, created.RequestID
}

func (f *externalAuthFixture) redeemDirect(t *testing.T, body map[string]string) *http.Response {
	t.Helper()
	res, err := f.redeemDirectNoFail(body)
	require.NoError(t, err)
	return res
}

func (f *externalAuthFixture) redeemDirectNoFail(body map[string]string) (*http.Response, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, f.providerURL+"/api/v1/auth/external/redirect-tokens/redeem", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+f.credentials[body["audience"]])
	res, err := f.providerClient.Do(req)
	if err != nil {
		return nil, err
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	return res, nil
}
