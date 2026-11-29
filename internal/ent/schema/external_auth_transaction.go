// 职责: Store bounded, single-use external login transactions and provider cooldowns.
// 关联文件:
//   internal/server/biz/external_auth.go
// 注意事项: Payloads are encrypted before reaching Ent, including when SQL debug logging is enabled.

package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/looplj/axonhub/internal/scopes"
)

type ExternalAuthTransaction struct {
	ent.Schema
}

func (ExternalAuthTransaction) Fields() []ent.Field {
	return []ent.Field{
		field.String("slot").MaxLen(150).Immutable(),
		field.Int64("expires_at_ms"),
		field.String("payload").MaxLen(1024),
	}
}

func (ExternalAuthTransaction) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("slot").StorageKey("external_auth_transactions_by_slot").Unique(),
		index.Fields("expires_at_ms").StorageKey("external_auth_transactions_by_expiry"),
	}
}

func (ExternalAuthTransaction) Annotations() []schema.Annotation {
	return []schema.Annotation{entgql.Skip(entgql.SkipAll)}
}

func (ExternalAuthTransaction) Policy() ent.Policy {
	return scopes.Policy{}
}
