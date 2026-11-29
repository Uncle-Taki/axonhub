// 职责: Validate operator configuration and bind protocol clients to trusted endpoints.
// 关联文件:
//   conf/conf.go
//   internal/server/externalauth/provider.go
//   internal/server/biz/external_auth.go

package externalauth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	StartPath    = "/oauth/external/start"
	CallbackPath = "/oauth/external/callback"
	Lifetime     = 5 * time.Minute
	MaxBody      = 8192
)

type Config struct {
	Enabled           bool             `conf:"enabled" yaml:"enabled"`
	TransactionKeyEnv string           `conf:"transaction_key_env" yaml:"transaction_key_env"`
	Providers         []ProviderConfig `conf:"providers" yaml:"providers"`
}

type ProviderConfig struct {
	ID            string        `conf:"id" yaml:"id"`
	DisplayName   string        `conf:"display_name" yaml:"display_name"`
	Issuer        string        `conf:"issuer" yaml:"issuer"`
	APIOrigin     string        `conf:"api_origin" yaml:"api_origin"`
	LoginURL      string        `conf:"login_url" yaml:"login_url"`
	Audience      string        `conf:"audience" yaml:"audience"`
	CallbackURI   string        `conf:"callback_uri" yaml:"callback_uri"`
	CredentialEnv string        `conf:"credential_env" yaml:"credential_env"`
	Timeout       time.Duration `conf:"timeout" yaml:"timeout"`
	Links         []LinkConfig  `conf:"links" yaml:"links"`
}

type LinkConfig struct {
	Subject       string    `conf:"subject" yaml:"subject"`
	UserID        int       `conf:"user_id" yaml:"user_id"`
	UserCreatedAt time.Time `conf:"user_created_at" yaml:"user_created_at"`
}

type PublicProvider struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

type identityKey struct{ issuer, subject string }

type Registry struct {
	Origin    string
	Host      string
	Providers map[string]*Provider
	Public    []PublicProvider
	Seal      cipher.AEAD
	links     map[identityKey]LinkConfig
}

func (r *Registry) Link(issuer, subject string) (LinkConfig, bool) {
	link, ok := r.links[identityKey{issuer, subject}]
	return link, ok
}

var (
	clientID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	envName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	bearer   = regexp.MustCompile(`^[A-Za-z0-9._~+/-]{43,1000}={0,2}$`)
)

func Opaque(s string) bool {
	if len(s) != 43 {
		return false
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(b) == 32
}

func subjectValid(s string) bool {
	return s != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= 255
}

func httpsURL(raw string, max int) (*url.URL, bool) {
	if !strings.HasPrefix(raw, "https://") || len(raw) > max || strings.ContainsAny(raw, "#\\") {
		return nil, false
	}
	for _, c := range raw {
		if c <= 32 || c >= 127 {
			return nil, false
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.HasSuffix(u.Host, ":") {
		return nil, false
	}
	if u.Port() != "" {
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil || port == 0 || strconv.FormatUint(port, 10) != u.Port() {
			return nil, false
		}
	}
	return u, true
}

func origin(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	switch {
	case port != "" && port != "443":
		host = net.JoinHostPort(host, port)
	case strings.Contains(host, ":"):
		host = "[" + host + "]"
	}
	return "https://" + host
}

func loginPath(u *url.URL) bool {
	p := u.Path
	return strings.HasPrefix(p, "/") && !strings.Contains(p, "\\") &&
		strings.Count(p, "/") == strings.Count(u.EscapedPath(), "/") &&
		(p == "/" || path.Clean(p) == strings.TrimSuffix(p, "/"))
}

func NewRegistry(cfg Config, publicURL, basePath string) (*Registry, error) {
	r := &Registry{}
	if !cfg.Enabled {
		return r, nil
	}
	app, ok := httpsURL(strings.TrimSuffix(publicURL, "/"), 2048)
	if !ok || app.ForceQuery || app.RawQuery != "" || (app.EscapedPath() != "" && app.EscapedPath() != basePath) {
		return nil, errors.New("external_auth requires a trusted HTTPS server.public_url")
	}
	r.Origin, r.Host = origin(app), strings.TrimPrefix(origin(app), "https://")
	if len(cfg.Providers) == 0 || len(cfg.Providers) > 32 {
		return nil, errors.New("external_auth requires 1 to 32 providers")
	}
	if !envName.MatchString(cfg.TransactionKeyEnv) {
		return nil, errors.New("external_auth.transaction_key_env must reference a 32-byte base64url key")
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(os.Getenv(cfg.TransactionKeyEnv))
	if err != nil || len(key) != 32 {
		return nil, errors.New("external_auth.transaction_key_env must reference a 32-byte base64url key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid external_auth encryption key")
	}
	r.Seal, err = cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, errors.New("cannot initialize external_auth encryption")
	}
	r.Providers = make(map[string]*Provider)
	r.links = make(map[identityKey]LinkConfig)
	credentials := make(map[[32]byte]struct{})
	for i, p := range cfg.Providers {
		provider, err := newProvider(p, r.Origin+basePath+CallbackPath)
		if err != nil {
			return nil, fmt.Errorf("external_auth.providers[%d]: %w", i, err)
		}
		if _, exists := r.Providers[p.ID]; exists {
			return nil, fmt.Errorf("external_auth.providers[%d]: duplicate provider ID", i)
		}
		credential := sha256.Sum256([]byte(provider.credential))
		if _, exists := credentials[credential]; exists || provider.credential == os.Getenv(cfg.TransactionKeyEnv) {
			return nil, fmt.Errorf("external_auth.providers[%d]: service credential must be independent", i)
		}
		credentials[credential] = struct{}{}
		r.Providers[p.ID] = provider
		r.Public = append(r.Public, PublicProvider{ID: p.ID, DisplayName: p.DisplayName})
		for _, link := range p.Links {
			key := identityKey{p.Issuer, link.Subject}
			if _, exists := r.links[key]; exists || !subjectValid(link.Subject) || link.UserID <= 0 || link.UserCreatedAt.IsZero() {
				return nil, fmt.Errorf("external_auth.providers[%d]: invalid or duplicate identity link", i)
			}
			r.links[key] = link
		}
	}
	return r, nil
}

func digest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func lookupCredential(name string) string {
	if !envName.MatchString(name) {
		return ""
	}
	return os.Getenv(name)
}
