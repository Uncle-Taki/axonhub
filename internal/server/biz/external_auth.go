// 职责: Bind external authentication attempts to a browser, resolve prelinked users, and issue native sessions.
// 关联文件:
//   internal/server/externalauth/provider.go
//   internal/server/biz/external_auth_store.go
//   internal/server/biz/auth.go
//   internal/server/api/external_auth.go

package biz

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/user"
	"github.com/looplj/axonhub/internal/server/externalauth"
)

const ExternalCookiePrefix = "__Host-axonhub-ea-"

var (
	ErrExternalDenied      = errors.New("external sign-in failed")
	ErrExternalUnavailable = errors.New("external sign-in is temporarily unavailable")
	ErrExternalConfig      = errors.New("external sign-in provider configuration failed")
	ErrExternalInput       = errors.New("invalid external sign-in request")
	ErrExternalThrottled   = errors.New("external sign-in is temporarily rate limited")
)

type ExternalRetryError struct {
	After time.Duration
	Cause error
}

func (e *ExternalRetryError) Error() string { return e.Cause.Error() }
func (e *ExternalRetryError) Unwrap() error { return e.Cause }

type ExternalAuthService struct {
	registry *externalauth.Registry
	db       *ent.Client
	auth     *AuthService
	oidc     *OIDCService
	now      func() time.Time
}

func NewExternalAuthService(registry *externalauth.Registry, db *ent.Client, auth *AuthService, oidc *OIDCService) *ExternalAuthService {
	return &ExternalAuthService{registry: registry, db: db, auth: auth, oidc: oidc, now: time.Now}
}

type ExternalStart struct {
	LoginURL, CookieName, CookieValue string
	Expires                           time.Time
}

type ExternalCallback struct {
	Token, State, RequestID string
}

type ExternalSession struct {
	Token      string `json:"token"`
	ReturnPath string `json:"returnPath"`
	Claimed    bool   `json:"-"`
}

func ExternalCookieName(state string) string {
	return ExternalCookiePrefix + externalDigest(state)[:22]
}

func externalRandom() string {
	var b [32]byte
	_, _ = rand.Read(b[:]) // Go's crypto/rand terminates on a system entropy failure.
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func externalDigest(value string) string {
	digest := sha256.Sum256([]byte(value))
	return base64.RawURLEncoding.EncodeToString(digest[:])
}

func approvedExternalReturn(path string) bool {
	switch path {
	case "", "/", "/project/playground", "/project/requests":
		return true
	default:
		return false
	}
}

func (s *ExternalAuthService) Start(ctx context.Context, providerID, returnPath string) (ExternalStart, error) {
	var result ExternalStart
	p := s.registry.Providers[providerID]
	if p == nil || !approvedExternalReturn(returnPath) {
		return result, ErrExternalInput
	}
	if err := s.checkExternalCooldown(ctx, p); err != nil {
		return result, err
	}
	started := s.now().UTC()
	cookie := externalRandom()
	txn := externalTransaction{
		CookieHash: externalDigest(cookie), Verifier: externalRandom(),
		ProviderID: providerID, Fingerprint: p.Fingerprint, ReturnPath: returnPath,
	}
	reservation, err := s.reserveExternal(ctx, &txn, started.Add(externalauth.Lifetime))
	if err != nil {
		return result, err
	}
	ready := false
	defer func() {
		if !ready {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer cancel()
			s.abandonExternal(cleanup, reservation)
		}
	}()

	ctx, cancel := context.WithDeadline(ctx, started.Add(externalauth.Lifetime))
	defer cancel()
	created, err := p.Create(ctx, txn.State, txn.Verifier)
	if err != nil {
		return result, s.externalProviderError(ctx, p, err)
	}
	// The creation instant is not on the wire. The call's start is a
	// conservative lower bound, so transit time never extends provider expiry.
	expires := started.Add(time.Duration(created.ExpiresIn) * time.Second)
	if !s.now().Before(expires) {
		return result, ErrExternalUnavailable
	}
	txn.RequestID = created.RequestID
	if err := s.readyExternal(ctx, reservation, txn, expires); err != nil {
		return result, err
	}
	ready = true
	return ExternalStart{created.LoginURL, ExternalCookieName(txn.State), cookie, expires}, nil
}

func (s *ExternalAuthService) Finish(ctx context.Context, in ExternalCallback, cookie string) (ExternalSession, error) {
	var session ExternalSession
	if !externalauth.Opaque(in.Token) || !externalauth.Opaque(in.State) ||
		!externalauth.Opaque(in.RequestID) || !externalauth.Opaque(cookie) {
		return session, ErrExternalDenied
	}
	txn, expires, err := s.claimExternal(ctx, in, cookie)
	if err != nil {
		return session, err
	}
	session.Claimed = true
	p := s.registry.Providers[txn.ProviderID]
	if p == nil || subtle.ConstantTimeCompare([]byte(p.Fingerprint), []byte(txn.Fingerprint)) != 1 {
		return session, ErrExternalDenied
	}
	if err := s.checkExternalCooldown(ctx, p); err != nil {
		return session, err
	}
	ctx, cancel := context.WithDeadline(ctx, expires)
	defer cancel()
	identity, err := p.Redeem(ctx, in.Token, txn.RequestID, txn.Verifier)
	if err != nil {
		return session, s.externalProviderError(ctx, p, err)
	}

	link, found := s.registry.Link(identity.Issuer, identity.Subject)
	if !found {
		return session, ErrExternalDenied
	}
	account, err := authz.RunAsHost(ctx, s.db, "external-auth-account", func(host context.Context) (*ent.User, error) {
		// Read account status from the primary, bypassing the user cache and
		// any asynchronous read replica. Project authorization is native RBAC.
		tx, err := s.db.Tx(host)
		if err != nil {
			return nil, err
		}
		defer func() { _ = tx.Rollback() }()
		return tx.User.Query().Where(user.IDEQ(link.UserID), user.StatusEQ(user.StatusActivated)).Only(host)
	})
	if ent.IsNotFound(err) {
		return session, ErrExternalDenied
	}
	if err != nil {
		return session, ErrExternalUnavailable
	}
	if !account.CreatedAt.Equal(link.UserCreatedAt) {
		return session, ErrExternalDenied
	}
	// External authentication is not an OIDC login. Do not let a prelinked
	// external identity bypass an account's existing login restriction, and
	// fail closed if the policy dependency is unavailable.
	if s.oidc == nil || s.oidc.IsUserRestrictedToOIDC(ctx, account) {
		return session, ErrExternalDenied
	}
	token, err := s.auth.GenerateJWTToken(ctx, account)
	if err != nil || ctx.Err() != nil || !s.now().Before(expires) {
		return session, ErrExternalUnavailable
	}
	returnPath := txn.ReturnPath
	if returnPath == "" {
		returnPath = "/project/playground"
		if account.IsOwner {
			returnPath = "/"
		}
	}
	return ExternalSession{Token: token, ReturnPath: returnPath, Claimed: true}, nil
}

func (s *ExternalAuthService) externalProviderError(ctx context.Context, p *externalauth.Provider, err error) error {
	var failure *externalauth.ProviderError
	if !errors.As(err, &failure) {
		return ErrExternalUnavailable
	}
	switch failure.Status {
	case http.StatusBadRequest:
		if failure.Code == "INVALID_TOKEN" {
			return ErrExternalDenied
		}
		return ErrExternalConfig
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType:
		return ErrExternalConfig
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		cause := ErrExternalUnavailable
		if failure.Status == http.StatusTooManyRequests {
			cause = ErrExternalThrottled
		}
		if failure.RetryAfter > 0 {
			cooldown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer cancel()
			if err := s.setExternalCooldown(cooldown, p, s.now().UTC().Add(failure.RetryAfter)); err != nil {
				return &ExternalRetryError{After: failure.RetryAfter, Cause: ErrExternalUnavailable}
			}
			return &ExternalRetryError{After: failure.RetryAfter, Cause: cause}
		}
		return cause
	default:
		return ErrExternalUnavailable
	}
}
