// 职责: Persist encrypted pending external logins and atomically consume them on the primary database.
// 关联文件:
//   internal/ent/schema/external_auth_transaction.go
//   internal/server/biz/external_auth.go
// 注意事项: All replicas must share a write primary and the same transaction key.

package biz

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/externalauthtransaction"
	"github.com/looplj/axonhub/internal/server/externalauth"
)

const externalSlotCount = 4096

type externalTransaction struct {
	State       string `json:"state"`
	CookieHash  string `json:"cookie_hash"`
	Verifier    string `json:"verifier"`
	RequestID   string `json:"request_id"`
	ProviderID  string `json:"provider_id"`
	Fingerprint string `json:"fingerprint"`
	ReturnPath  string `json:"return_path"`
}

func externalSlot(state string) string {
	digest := sha256.Sum256([]byte(state))
	return "transaction:" + strconv.Itoa(int(binary.BigEndian.Uint16(digest[:2]))%externalSlotCount)
}

func (s *ExternalAuthService) sealExternal(txn externalTransaction) (string, error) {
	plain, err := json.Marshal(txn)
	if err != nil {
		return "", err
	}
	// NewGCMWithRandomNonce requires a nil nonce and prefixes a random nonce to the ciphertext.
	sealed := s.registry.Seal.Seal(nil, nil, plain, []byte(txn.State)) //nolint:gosec // See NewGCMWithRandomNonce.
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (s *ExternalAuthService) openExternal(payload, state string) (externalTransaction, bool) {
	var txn externalTransaction
	sealed, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return txn, false
	}
	plain, err := s.registry.Seal.Open(nil, nil, sealed, []byte(state))
	if err != nil {
		return txn, false
	}
	if err := json.Unmarshal(plain, &txn); err != nil {
		return txn, false
	}
	return txn, true
}

func (s *ExternalAuthService) reserveExternal(ctx context.Context, txn *externalTransaction, expiry time.Time) (int, error) {
	id, err := authz.RunAsHost(ctx, s.db, "external-auth-reserve", func(host context.Context) (int, error) {
		client := s.db.ExternalAuthTransaction
		now := s.now().UnixMilli()
		ids, err := client.Query().Where(externalauthtransaction.ExpiresAtMsLTE(now)).
			Order(ent.Asc(externalauthtransaction.FieldExpiresAtMs)).Limit(32).IDs(host)
		if err != nil {
			return 0, err
		}
		if len(ids) > 0 {
			if _, err := client.Delete().Where(externalauthtransaction.IDIn(ids...), externalauthtransaction.ExpiresAtMsLTE(now)).Exec(host); err != nil {
				return 0, err
			}
		}
		for range 5 {
			txn.State = externalRandom()
			payload, err := s.sealExternal(*txn)
			if err != nil {
				return 0, err
			}
			row, err := client.Create().SetSlot(externalSlot(txn.State)).SetExpiresAtMs(expiry.UnixMilli()).SetPayload(payload).Save(host)
			if !ent.IsConstraintError(err) {
				if err != nil {
					return 0, err
				}
				return row.ID, nil
			}
		}
		return 0, ErrExternalThrottled
	})
	if errors.Is(err, ErrExternalThrottled) {
		return 0, &ExternalRetryError{After: time.Second, Cause: ErrExternalThrottled}
	}
	if err != nil {
		return 0, ErrExternalUnavailable
	}
	return id, nil
}

func (s *ExternalAuthService) readyExternal(ctx context.Context, id int, txn externalTransaction, expiry time.Time) error {
	payload, err := s.sealExternal(txn)
	if err != nil {
		return ErrExternalUnavailable
	}
	count, err := authz.RunAsHost(ctx, s.db, "external-auth-ready", func(host context.Context) (int, error) {
		return s.db.ExternalAuthTransaction.Update().Where(externalauthtransaction.IDEQ(id)).
			SetExpiresAtMs(expiry.UnixMilli()).SetPayload(payload).Save(host)
	})
	if err != nil || count != 1 {
		return ErrExternalUnavailable
	}
	return nil
}

func (s *ExternalAuthService) abandonExternal(ctx context.Context, id int) {
	_, _ = authz.RunAsHost(ctx, s.db, "external-auth-abandon", func(host context.Context) (int, error) {
		return s.db.ExternalAuthTransaction.Delete().Where(externalauthtransaction.IDEQ(id)).Exec(host)
	})
}

func (s *ExternalAuthService) readExternalPrimary(ctx context.Context, slot string) (*ent.ExternalAuthTransaction, error) {
	return authz.RunAsHost(ctx, s.db, "external-auth-read", func(host context.Context) (*ent.ExternalAuthTransaction, error) {
		tx, err := s.db.Tx(host)
		if err != nil {
			return nil, err
		}
		defer func() { _ = tx.Rollback() }()
		return tx.ExternalAuthTransaction.Query().Where(externalauthtransaction.SlotEQ(slot)).Only(host)
	})
}

func (s *ExternalAuthService) claimExternal(ctx context.Context, in ExternalCallback, cookie string) (externalTransaction, time.Time, error) {
	var empty externalTransaction
	row, err := s.readExternalPrimary(ctx, externalSlot(in.State))
	switch {
	case ent.IsNotFound(err):
		return empty, time.Time{}, ErrExternalDenied
	case err != nil:
		return empty, time.Time{}, ErrExternalUnavailable
	case s.now().UnixMilli() >= row.ExpiresAtMs:
		return empty, time.Time{}, ErrExternalDenied
	}
	txn, ok := s.openExternal(row.Payload, in.State)
	if !ok || subtle.ConstantTimeCompare([]byte(txn.State), []byte(in.State)) != 1 ||
		subtle.ConstantTimeCompare([]byte(txn.CookieHash), []byte(externalDigest(cookie))) != 1 ||
		subtle.ConstantTimeCompare([]byte(txn.RequestID), []byte(in.RequestID)) != 1 {
		return empty, time.Time{}, ErrExternalDenied
	}

	// An autocommitted DELETE is the claim. A stale read cannot win after a
	// contender commits, and an uncertain delete never leads to a provider call.
	count, err := authz.RunAsHost(ctx, s.db, "external-auth-claim", func(host context.Context) (int, error) {
		return s.db.ExternalAuthTransaction.Delete().Where(externalauthtransaction.IDEQ(row.ID),
			externalauthtransaction.ExpiresAtMsGT(s.now().UnixMilli())).Exec(host)
	})
	if err != nil {
		return empty, time.Time{}, ErrExternalUnavailable
	}
	if count != 1 || s.now().UnixMilli() >= row.ExpiresAtMs {
		return empty, time.Time{}, ErrExternalDenied
	}
	return txn, time.UnixMilli(row.ExpiresAtMs), nil
}

func (s *ExternalAuthService) checkExternalCooldown(ctx context.Context, p *externalauth.Provider) error {
	row, err := s.readExternalPrimary(ctx, p.CooldownKey)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return ErrExternalUnavailable
	}
	if remaining := time.UnixMilli(row.ExpiresAtMs).Sub(s.now()); remaining > 0 {
		return &ExternalRetryError{After: remaining, Cause: ErrExternalThrottled}
	}
	return nil
}

func (s *ExternalAuthService) setExternalCooldown(ctx context.Context, p *externalauth.Provider, expires time.Time) error {
	_, err := authz.RunAsHost(ctx, s.db, "external-auth-cooldown", func(host context.Context) (int, error) {
		client := s.db.ExternalAuthTransaction
		for range 3 {
			row, err := client.Create().SetSlot(p.CooldownKey).SetExpiresAtMs(expires.UnixMilli()).SetPayload("").Save(host)
			if err == nil {
				return row.ID, nil
			}
			if !ent.IsConstraintError(err) {
				return 0, err
			}
			count, err := client.Update().Where(externalauthtransaction.SlotEQ(p.CooldownKey),
				externalauthtransaction.ExpiresAtMsLT(expires.UnixMilli())).SetExpiresAtMs(expires.UnixMilli()).Save(host)
			if err != nil || count == 1 {
				return count, err
			}
			row, err = s.readExternalPrimary(host, p.CooldownKey)
			if err == nil && row.ExpiresAtMs >= expires.UnixMilli() {
				return row.ID, nil
			}
		}
		return 0, ErrExternalUnavailable
	})
	return err
}
