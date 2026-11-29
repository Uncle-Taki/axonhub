// 职责: Serve the same-origin external login start and isolated fragment callback.
// 关联文件:
//   internal/server/biz/external_auth.go
//   internal/server/api/external_auth_callback.js
//   internal/server/routes.go

package api

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"golang.org/x/time/rate"

	"github.com/looplj/axonhub/internal/contexts"
	"github.com/looplj/axonhub/internal/server/biz"
	"github.com/looplj/axonhub/internal/server/externalauth"
)

//go:embed external_auth_callback.js
var externalCallbackScript string

var externalCallbackCSP = externalCSP()

func externalCSP() string {
	digest := sha256.Sum256([]byte(externalCallbackScript))
	return "default-src 'none'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) +
		"'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'; worker-src 'none'"
}

const externalRequestHeader = "X-Axonhub-External-Auth"

type ExternalAuthHandlers struct {
	service  *biz.ExternalAuthService
	registry *externalauth.Registry
	starts   *rate.Limiter
	finishes *rate.Limiter
}

type ExternalAuthHandlerParams struct {
	fx.In

	Service  *biz.ExternalAuthService
	Registry *externalauth.Registry
}

func NewExternalAuthHandlers(params ExternalAuthHandlerParams) *ExternalAuthHandlers {
	return &ExternalAuthHandlers{
		service: params.Service, registry: params.Registry,
		starts: rate.NewLimiter(15, 30), finishes: rate.NewLimiter(30, 60),
	}
}

func (h *ExternalAuthHandlers) RegisterRoutes(r gin.IRouter) {
	// A callback in flight during rollback must never fall through to the dashboard SPA.
	r.GET(externalauth.CallbackPath, h.callbackPage)
	if len(h.registry.Public) != 0 {
		r.POST(externalauth.StartPath, h.start)
		r.POST(externalauth.CallbackPath, h.callback)
	}
}

func externalHeaders(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Content-Type-Options", "nosniff")
}

func externalError(c *gin.Context, err error) {
	var retry *biz.ExternalRetryError
	if errors.As(err, &retry) && retry.After > 0 {
		seconds := retry.After / time.Second
		if retry.After%time.Second > 0 {
			seconds++
		}
		c.Header("Retry-After", strconv.FormatInt(int64(seconds), 10))
	}
	status, code := http.StatusServiceUnavailable, "provider_unavailable"
	switch {
	case errors.Is(err, biz.ErrExternalInput):
		status, code = http.StatusBadRequest, "invalid_request"
	case errors.Is(err, biz.ErrExternalDenied):
		status, code = http.StatusUnauthorized, "authentication_failed"
	case errors.Is(err, biz.ErrExternalConfig):
		status, code = http.StatusBadGateway, "provider_configuration"
	case errors.Is(err, biz.ErrExternalThrottled):
		status, code = http.StatusTooManyRequests, "rate_limited"
	}
	c.JSON(status, gin.H{"error": code})
}

func (h *ExternalAuthHandlers) browserPost(c *gin.Context, path string, limiter *rate.Limiter) (map[string]json.RawMessage, bool) {
	externalHeaders(c)
	req := c.Request
	origins := req.Header.Values("Origin")
	proofs := req.Header.Values(externalRequestHeader)
	fetchSite := req.Header.Get("Sec-Fetch-Site")
	if !strings.EqualFold(req.Host, h.registry.Host) || len(origins) != 1 || origins[0] != h.registry.Origin ||
		len(proofs) != 1 || proofs[0] != "1" || (fetchSite != "" && fetchSite != "same-origin") {
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid_origin"})
		return nil, false
	}
	if req.URL.EscapedPath() != path || req.URL.ForceQuery || req.URL.RawQuery != "" {
		externalError(c, biz.ErrExternalInput)
		return nil, false
	}
	if !limiter.Allow() {
		externalError(c, &biz.ExternalRetryError{After: time.Second, Cause: biz.ErrExternalThrottled})
		return nil, false
	}
	if !externalauth.JSONContentType(req.Header.Values("Content-Type")) {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "invalid_request"})
		return nil, false
	}
	req.Body = http.MaxBytesReader(c.Writer, req.Body, externalauth.MaxBody)
	fields, err := externalauth.ReadObject(req.Body)
	if err != nil {
		externalError(c, biz.ErrExternalInput)
		return nil, false
	}
	return fields, true
}

func (h *ExternalAuthHandlers) start(c *gin.Context) {
	fields, ok := h.browserPost(c, externalauth.StartPath, h.starts)
	if !ok {
		return
	}
	var provider, returnPath string
	if len(fields) > 2 || !externalauth.Field(fields, "provider", &provider, true) ||
		!externalauth.Field(fields, "returnPath", &returnPath, false) ||
		(len(fields) == 2 && fields["returnPath"] == nil) {
		externalError(c, biz.ErrExternalInput)
		return
	}
	pending := 0
	for _, cookie := range c.Request.Cookies() {
		if strings.HasPrefix(cookie.Name, biz.ExternalCookiePrefix) {
			pending++
		}
	}
	if pending >= 8 {
		externalError(c, &biz.ExternalRetryError{After: externalauth.Lifetime, Cause: biz.ErrExternalThrottled})
		return
	}
	start, err := h.service.Start(c.Request.Context(), provider, returnPath)
	if err != nil {
		externalError(c, err)
		return
	}
	seconds := int(time.Until(start.Expires).Seconds()) + 1
	if seconds < 1 {
		seconds = 1
	}
	http.SetCookie(c.Writer, externalCookie(start.CookieName, start.CookieValue, seconds, start.Expires))
	c.JSON(http.StatusOK, gin.H{"loginUrl": start.LoginURL})
}

func externalCookie(name, value string, age int, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: age, Expires: expires,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
}

func (h *ExternalAuthHandlers) callbackPage(c *gin.Context) {
	externalHeaders(c)
	c.Header("Content-Security-Policy", externalCallbackCSP)
	enabled := len(h.registry.Public) != 0 && strings.EqualFold(c.Request.Host, h.registry.Host) &&
		c.Request.URL.EscapedPath() == externalauth.CallbackPath
	status := http.StatusOK
	if !enabled {
		status = http.StatusNotFound
	}
	c.Data(status, "text/html; charset=utf-8", []byte(`<!doctype html>
<html lang="en" data-enabled="`+strconv.FormatBool(enabled)+`"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>AxonHub sign-in</title></head><body><main><p id="status" role="status">Completing sign-in…</p>
<a id="sign-in" hidden>Return to sign-in</a></main><script>`+externalCallbackScript+`</script></body></html>`))
}

func (h *ExternalAuthHandlers) callback(c *gin.Context) {
	fields, ok := h.browserPost(c, externalauth.CallbackPath, h.finishes)
	if !ok {
		return
	}
	var in biz.ExternalCallback
	if len(fields) != 3 || !externalauth.Field(fields, "token", &in.Token, true) ||
		!externalauth.Field(fields, "state", &in.State, true) ||
		!externalauth.Field(fields, "request_id", &in.RequestID, true) || !externalauth.Opaque(in.State) {
		externalError(c, biz.ErrExternalInput)
		return
	}
	name := biz.ExternalCookieName(in.State)
	cookies := c.Request.CookiesNamed(name)
	if len(cookies) != 1 {
		externalError(c, biz.ErrExternalDenied)
		return
	}
	session, err := h.service.Finish(c.Request.Context(), in, cookies[0].Value)
	if session.Claimed {
		http.SetCookie(c.Writer, externalCookie(name, "", -1, time.Unix(1, 0).UTC()))
	}
	if err != nil {
		externalError(c, err)
		return
	}
	session.ReturnPath = contexts.GetBasePath(c.Request.Context()) + session.ReturnPath
	c.JSON(http.StatusOK, session)
}
