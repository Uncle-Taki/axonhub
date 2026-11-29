// 职责: Implement the v1 request creation and redirect-token redemption wire contracts.
// 关联文件:
//   internal/server/externalauth/config.go
//   internal/server/externalauth/json.go
//   internal/server/biz/external_auth.go
// 注意事项: HTTP errors never retain upstream bodies, URLs, credentials, or transport error text.

package externalauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	createPath = "/api/v1/auth/external/requests"
	redeemPath = "/api/v1/auth/external/redirect-tokens/redeem"
)

type Provider struct {
	issuer, apiOrigin, audience, callback, credential string
	login                                             *url.URL
	http                                              *http.Client
	Fingerprint, CooldownKey                          string
}

func newProvider(c ProviderConfig, callback string) (*Provider, error) {
	if _, ok := httpsURL(c.Issuer, 2048); !ok {
		return nil, errors.New("invalid issuer")
	}
	api, ok := httpsURL(c.APIOrigin, 2048)
	if !ok || api.EscapedPath() != "" || api.ForceQuery || api.RawQuery != "" {
		return nil, errors.New("api_origin must be an HTTPS origin")
	}
	login, ok := httpsURL(c.LoginURL, 4096)
	if !ok || !loginPath(login) || login.ForceQuery || login.RawQuery != "" {
		return nil, errors.New("login_url must specify an exact HTTPS origin and path")
	}
	if c.CallbackURI != callback || len(c.CallbackURI) > 2048 {
		return nil, errors.New("callback_uri must equal the public external authentication callback")
	}
	if !clientID.MatchString(c.ID) || !clientID.MatchString(c.Audience) || strings.TrimSpace(c.DisplayName) == "" ||
		utf8.RuneCountInString(c.DisplayName) > 100 || strings.IndexFunc(c.DisplayName, unicode.IsControl) >= 0 {
		return nil, errors.New("invalid id, audience, or display_name")
	}
	if c.Timeout == 0 {
		c.Timeout = 5 * time.Second
	}
	if c.Timeout < time.Second || c.Timeout > 15*time.Second {
		return nil, errors.New("timeout must be between 1s and 15s")
	}
	secret := lookupCredential(c.CredentialEnv)
	if !bearer.MatchString(secret) {
		return nil, errors.New("credential_env must reference a high-entropy Bearer service credential")
	}

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("external authentication requires the standard HTTP transport")
	}
	transport := defaultTransport.Clone()
	if transport.TLSClientConfig != nil {
		transport.TLSClientConfig.InsecureSkipVerify = false
	}
	// Fresh HTTP/1.1 connections and no GetBody avoid automatic resubmission.
	// Keep the default proxy and certificate verification configuration.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	transport.Protocols = protocols
	transport.DisableKeepAlives = true
	transport.MaxResponseHeaderBytes = 16 << 10
	return &Provider{
		issuer: c.Issuer, apiOrigin: c.APIOrigin, audience: c.Audience, callback: c.CallbackURI, credential: secret,
		login: login,
		http: &http.Client{
			Transport: transport, Timeout: c.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Fingerprint: digest(strings.Join([]string{c.Issuer, c.APIOrigin, c.Audience, c.CallbackURI, c.LoginURL, digest(secret)}, "\x00")),
		CooldownKey: "cooldown:" + digest(origin(api)+"\x00"+c.Audience),
	}, nil
}

type Created struct {
	RequestID string
	LoginURL  string
	ExpiresIn int
}

type Identity struct {
	Issuer  string
	Subject string
}

type ProviderError struct {
	Status     int
	Code       string
	RetryAfter time.Duration
}

func (f *ProviderError) Error() string {
	return "external authentication provider rejected the request"
}

var errProvider = errors.New("invalid or unavailable external authentication provider response")

func (p *Provider) Create(ctx context.Context, state, verifier string) (Created, error) {
	body := struct {
		Audience  string `json:"audience"`
		Callback  string `json:"redirect_uri"`
		State     string `json:"state"`
		Challenge string `json:"code_challenge"`
		Method    string `json:"code_challenge_method"`
	}{p.audience, p.callback, state, digest(verifier), "S256"}
	fields, err := p.post(ctx, createPath, body, http.StatusCreated)
	if err != nil {
		return Created{}, err
	}
	var v Created
	if !Field(fields, "request_id", &v.RequestID, true) || !Opaque(v.RequestID) ||
		!Field(fields, "expires_in", &v.ExpiresIn, true) || v.ExpiresIn < 1 || v.ExpiresIn > 300 ||
		!Field(fields, "login_url", &v.LoginURL, true) {
		return Created{}, errProvider
	}
	u, ok := httpsURL(v.LoginURL, 4096)
	if !ok || !loginPath(u) || u.Host != p.login.Host || u.EscapedPath() != p.login.EscapedPath() {
		return Created{}, errProvider
	}
	return v, nil
}

func (p *Provider) Redeem(ctx context.Context, token, requestID, verifier string) (Identity, error) {
	body := struct {
		Token     string `json:"token"`
		RequestID string `json:"request_id"`
		Audience  string `json:"audience"`
		Callback  string `json:"redirect_uri"`
		Verifier  string `json:"code_verifier"`
	}{token, requestID, p.audience, p.callback, verifier}
	fields, err := p.post(ctx, redeemPath, body, http.StatusOK)
	if err != nil {
		return Identity{}, err
	}
	var identity Identity
	var email, name string
	var verified bool
	var authTime int64
	if !Field(fields, "iss", &identity.Issuer, true) || identity.Issuer != p.issuer ||
		!Field(fields, "sub", &identity.Subject, true) || !subjectValid(identity.Subject) ||
		!Field(fields, "email", &email, false) || !Field(fields, "email_verified", &verified, false) ||
		!Field(fields, "name", &name, false) || !Field(fields, "auth_time", &authTime, false) || authTime < 0 ||
		(fields["email_verified"] != nil && fields["email"] == nil) ||
		(fields["name"] != nil && (name == "" || utf8.RuneCountInString(name) > 200)) {
		return Identity{}, errProvider
	}
	if fields["email"] != nil {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Name != "" || address.Address != email || utf8.RuneCountInString(email) > 320 || strings.ContainsAny(email, "\r\n") {
			return Identity{}, errProvider
		}
	}
	return identity, nil
}

func (p *Provider) post(ctx context.Context, path string, body any, expected int) (map[string]json.RawMessage, error) {
	payload, err := json.Marshal(body)
	if err != nil || len(payload) > MaxBody {
		return nil, errProvider
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.apiOrigin+path, bytes.NewReader(payload))
	if err != nil {
		return nil, errProvider
	}
	req.GetBody = nil
	req.Header.Set("Authorization", "Bearer "+p.credential)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := p.http.Do(req)
	if err != nil {
		return nil, errProvider
	}
	defer res.Body.Close()
	if !JSONContentType(res.Header.Values("Content-Type")) || !noStore(res.Header.Values("Cache-Control")) {
		return nil, errProvider
	}
	fields, err := ReadObject(res.Body)
	if err != nil {
		return nil, errProvider
	}
	if res.StatusCode == expected {
		return fields, nil
	}
	return nil, providerFailure(res, fields, expected == http.StatusCreated)
}

func noStore(values []string) bool {
	for _, value := range values {
		for directive := range strings.SplitSeq(value, ",") {
			if strings.EqualFold(strings.TrimSpace(directive), "no-store") {
				return true
			}
		}
	}
	return false
}

func providerFailure(res *http.Response, fields map[string]json.RawMessage, creating bool) error {
	var code, message string
	if !Field(fields, "error", &code, true) || !Field(fields, "message", &message, true) ||
		message == "" || utf8.RuneCountInString(message) > 200 {
		return errProvider
	}
	valid := false
	switch res.StatusCode {
	case http.StatusBadRequest:
		valid = code == "INVALID_REQUEST" || !creating && code == "INVALID_TOKEN"
	case http.StatusUnauthorized:
		valid = code == "UNAUTHORIZED_CLIENT" && strings.EqualFold(res.Header.Get("WWW-Authenticate"), "Bearer")
	case http.StatusForbidden:
		valid = creating && code == "REQUEST_NOT_ALLOWED"
	case http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType:
		valid = code == "INVALID_REQUEST"
	case http.StatusTooManyRequests:
		valid = code == "RATE_LIMIT_EXCEEDED"
	case http.StatusInternalServerError:
		valid = code == "INTERNAL_ERROR"
	case http.StatusServiceUnavailable:
		valid = code == "SERVICE_UNAVAILABLE"
	}
	if !valid {
		return errProvider
	}
	failure := &ProviderError{Status: res.StatusCode, Code: code}
	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusServiceUnavailable {
		values := res.Header.Values("Retry-After")
		if len(values) == 0 && res.StatusCode == http.StatusServiceUnavailable {
			return failure
		}
		if len(values) != 1 || values[0] == "" || strings.IndexFunc(values[0], func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return errProvider
		}
		seconds, err := strconv.ParseInt(values[0], 10, 64)
		const maximum = (1<<63 - 1) / int64(time.Second)
		if err != nil || seconds > maximum {
			// Keep an unrepresentably long cooldown closed until operator action.
			seconds = maximum
		}
		failure.RetryAfter = time.Duration(seconds) * time.Second
	}
	return failure
}
