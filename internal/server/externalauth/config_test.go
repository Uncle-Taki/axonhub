// 职责: Verify HTTPS pinning, public metadata, and immutable local prelinks.
// 关联文件:
//   internal/server/externalauth/config.go
//   internal/server/externalauth/provider.go

package externalauth

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExternalConfiguration(t *testing.T) {
	t.Setenv("AXONHUB_TEST_EXTERNAL_CREDENTIAL", opaqueForTest(19))
	t.Setenv("AXONHUB_TEST_EXTERNAL_KEY", opaqueForTest(20))
	const origin = "https://dashboard.example.com"
	cfg := Config{Enabled: true, TransactionKeyEnv: "AXONHUB_TEST_EXTERNAL_KEY"}
	p := fakeProviderConfig("https://identity.example.com")
	created := time.Unix(100, 0)
	p.Links = []LinkConfig{{Subject: "Example", UserID: 42, UserCreatedAt: created}}
	cfg.Providers = []ProviderConfig{p}
	r, err := NewRegistry(cfg, origin, "")
	require.NoError(t, err)
	link, ok := r.Link(p.Issuer, "Example")
	require.True(t, ok)
	require.Equal(t, p.Links[0], link)
	_, ok = r.Link(p.Issuer, "example")
	require.False(t, ok)
	public, err := json.Marshal(r.Public)
	require.NoError(t, err)
	require.JSONEq(t, `[{"id":"directory","displayName":"Directory"}]`, string(public))

	for name, change := range map[string]func(*ProviderConfig){
		"query callback": func(p *ProviderConfig) { p.CallbackURI += "?x=1" },
		"userinfo":       func(p *ProviderConfig) { p.APIOrigin = "https://private@identity.example.com" },
		"http":           func(p *ProviderConfig) { p.APIOrigin = "http://identity.example.com" },
		"empty fragment": func(p *ProviderConfig) { p.Issuer += "#" },
		"login query":    func(p *ProviderConfig) { p.LoginURL += "?" },
		"path alias":     func(p *ProviderConfig) { p.LoginURL += "/%2e%2e/login" },
		"unknown secret": func(p *ProviderConfig) { p.CredentialEnv = "UNSET_EXTERNAL_TEST_ENV" },
		"timeout":        func(p *ProviderConfig) { p.Timeout = 16 * time.Second },
		"audience":       func(p *ProviderConfig) { p.Audience = "-wrong" },
		"duplicate link": func(p *ProviderConfig) { p.Links = append(p.Links, p.Links[0]) },
		"empty subject":  func(p *ProviderConfig) { p.Links = []LinkConfig{{UserID: 42, UserCreatedAt: created}} },
	} {
		t.Run(name, func(t *testing.T) {
			config := cfg
			provider := p
			change(&provider)
			config.Providers = []ProviderConfig{provider}
			_, err := NewRegistry(config, origin, "")
			require.Error(t, err)
			require.NotContains(t, err.Error(), opaqueForTest(19))
		})
	}
	_, err = NewRegistry(cfg, "http://dashboard.example.com", "")
	require.Error(t, err)
	p.CallbackURI = origin + "/tools" + CallbackPath
	cfg.Providers = []ProviderConfig{p}
	_, err = NewRegistry(cfg, origin+"/tools", "/tools")
	require.NoError(t, err)
	cfg.Enabled = false
	r, err = NewRegistry(cfg, "", "")
	require.NoError(t, err)
	require.Empty(t, r.Public)
}

func TestExternalRegistryCanonicalizesPublicOrigin(t *testing.T) {
	t.Setenv("AXONHUB_TEST_EXTERNAL_CREDENTIAL", opaqueForTest(19))
	t.Setenv("AXONHUB_TEST_EXTERNAL_KEY", opaqueForTest(20))
	cfg := Config{Enabled: true, TransactionKeyEnv: "AXONHUB_TEST_EXTERNAL_KEY"}
	p := fakeProviderConfig("https://identity.example.com")
	p.CallbackURI = "https://dashboard.example.com" + CallbackPath
	cfg.Providers = []ProviderConfig{p}

	r, err := NewRegistry(cfg, "https://DASHBOARD.EXAMPLE.COM:443", "")
	require.NoError(t, err)
	require.Equal(t, "https://dashboard.example.com", r.Origin)
	require.Equal(t, p.CallbackURI, r.Providers["directory"].callback)
}
