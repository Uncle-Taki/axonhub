# Upstream integration on the fetched refs

| Ref | Commit |
|---|---|
| Uncle-Taki/axonhub · feature/external-http-auth | 1e63cfb4083e4f4c78c10bcf99f2a657945c68e6 |
| Uncle-Taki/axonhub · unstable | 9264b39bac1463ad3936b73c59e92811c97f5d52 |
| looplj/axonhub · unstable | 9264b39bac1463ad3936b73c59e92811c97f5d52 |
| Common ancestor | 7da8ad68c4aab38b4c7d0bf68b083edd3e8dbba0 |

One feature-only commit, “external http auth”, changes 54 files (+5,983, −104). One upstream-only commit, “fix(ollama): map max_completion_tokens to options.num_predict (#3112)”, changes inference request translation. The two unstable refs were fetched independently. Git computed tree 3118f7f8dfe5d2061c79ebed7136bcd2ff4b6599 without textual conflicts using git merge-tree. No merge commit or history change was made. This checks textual integration at the listed revisions. It cannot establish behavioral compatibility or promise upstream acceptance.

The inspected CI calls make generate and make test-backend-all, then installs frontend dependencies with the pinned package manager and runs the Node unit suite (.github/workflows/test.yml:41–81). The build workflow separately builds the application. AGENTS.md defines source headers, translations and scoped rules; .agents/rules/database-indexes.md requires schema-owned named indexes and dialect checks. The authored indexes follow that structure. The contribution contains English and Chinese operator instructions. Generated-file consistency is an independent test gate.

The prior upstream discussion of enterprise SSO specifically requested Keycloak and standards-based OIDC. It demonstrates interest in SSO, not maintainer endorsement of this private wire profile. A PR should identify the provider interoperability need and the maintenance commitment for v1. See [upstream issue 844](https://github.com/looplj/axonhub/issues/844).

## Submission decision

Request changes for SEC-01, clean the file set (PKG-01), provide an implementable versioned public contract (DOC-01), then attach reproducible test evidence. The published binary handoff and prompt have no role in running or configuring the integration. No remote changes are required to perform this review.

## Complete feature file inventory

```text
A	.zcodeignore
A	axonhub-external-auth-v1-handoff/CHANGED-FILES.txt
A	axonhub-external-auth-v1-handoff/REVIEW.md
A	axonhub-external-auth-v1-handoff/axonhub-external-auth-v1.bundle
M	conf/conf.go
M	conf/conf_test.go
M	config.example.yml
A	deepseek-axonhub-review-prompt.md
A	docs/en/guides/external-authentication.md
A	docs/zh/guides/external-authentication.md
M	frontend/src/features/auth/data/auth.test.mjs
M	frontend/src/features/auth/data/auth.ts
A	frontend/src/features/auth/data/external-callback.test.mjs
M	frontend/src/features/auth/data/initialization.ts
M	frontend/src/features/auth/sign-in/components/user-auth-form.tsx
M	frontend/src/lib/api-client.ts
M	frontend/src/lib/auth-redirect.ts
M	frontend/src/locales/en/base.json
M	frontend/src/locales/zh-CN/base.json
M	go.mod
M	internal/ent/client.go
M	internal/ent/ent.go
M	internal/ent/entql.go
A	internal/ent/externalauthtransaction.go
A	internal/ent/externalauthtransaction/externalauthtransaction.go
A	internal/ent/externalauthtransaction/where.go
A	internal/ent/externalauthtransaction_create.go
A	internal/ent/externalauthtransaction_delete.go
A	internal/ent/externalauthtransaction_query.go
A	internal/ent/externalauthtransaction_update.go
M	internal/ent/hook/hook.go
M	internal/ent/intercept/intercept.go
M	internal/ent/internal/schema.go
M	internal/ent/migrate/schema.go
M	internal/ent/mutation.go
M	internal/ent/predicate/predicate.go
M	internal/ent/privacy/privacy.go
M	internal/ent/runtime/runtime.go
A	internal/ent/schema/external_auth_transaction.go
M	internal/ent/tx.go
A	internal/server/api/external_auth.go
A	internal/server/api/external_auth_callback.js
A	internal/server/api/external_auth_test.go
M	internal/server/api/fx_module.go
M	internal/server/api/system.go
A	internal/server/biz/external_auth.go
A	internal/server/biz/external_auth_store.go
M	internal/server/biz/fx_module.go
A	internal/server/externalauth/config.go
A	internal/server/externalauth/config_test.go
A	internal/server/externalauth/json.go
A	internal/server/externalauth/provider.go
A	internal/server/externalauth/provider_test.go
M	internal/server/routes.go
```

### Commit convention

docs/en/development/git-workflow.md specifies Conventional Commits. The feature subject, “external http auth”, lacks the type prefix. A suitable submission title is “feat: add configurable external HTTP dashboard sign-in”. Select that title when preparing the upstream submission; this review preserves the existing branch history.
