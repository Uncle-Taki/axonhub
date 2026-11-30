# AxonHub external HTTP authentication v1 - repair report

Date: 2026-11-30
Repository: `/home/mehdi/Project/tartarus/axonhub`
Status: local, uncommitted repair for human review. No commits, pushes, PRs, deployments, or live identity-provider calls were made.

## 1. Revisions and history relationship

| Role | Revision | Notes |
| --- | --- | --- |
| BASE | `7da8ad68c4aab38b4c7d0bf68b083edd3e8dbba0` | `chore: sync model developers data (#3115)` |
| REVIEWED / START | `1e63cfb4083e4f4c78c10bcf99f2a657945c68e6` | `external http auth`; branch `feature/external-http-auth`; `origin/feature/external-http-auth` points here |
| Handoff bundle commit | `fd9d8cd3` | object exists in the local object database; not on the branch, not imported, not used as a base |

`git log --oneline 7da8ad68..HEAD` contains exactly one commit, `1e63cfb4 external http auth`. All repair work is in the working tree. No refs were moved, no history was rewritten, no bundle was imported, and nothing was staged or committed.

## 2. Findings disposition

| ID | Priority | Disposition | Evidence |
| --- | --- | --- | --- |
| SEC-01 | P1 | FIXED | `internal/server/biz/external_auth.go`, `internal/server/biz/oidc.go`; four new regression tests plus a negative control (see section 4) |
| TEST-01 | P2 | FIXED | `internal/server/api/external_auth_test.go` rewritten with a rejection-capable provider model, per-flow tokens, atomic consumption, counters, and fault injections |
| PKG-01 | hygiene | DONE | Five tracked handoff artifacts archived outside the worktree and removed from the tree (section 6) |
| DOC-01 | P2 | DONE (draft profile) | New EN/ZH protocol reference and OpenAPI 3.1 sketch, linked from both operator guides; explicitly labeled reconstructed and unratified |
| OPS-01 | optional | NOT DONE | Existing TLS/origin/redirect/retry/redaction/expiry/cookie/conditional-delete/cooldown/RBAC controls were left intact and are exercised by tests; no optional runbook was added |
| HIST-01 | note | DEFERRED | A conventional commit title is recommended at merge/squash time; history was not rewritten because no commit was permitted |

### SEC-01 root cause and fix

Before the repair, `Finish` loaded the local account inside a primary-bound transaction without loading the OIDC identity edge, then called `OIDCService.IsUserRestrictedToOIDC(ctx, account)`. That helper treats an unloaded edge as a signal to run a second, replica-routed lookup, and on lookup error it logs and returns `false` (unrestricted). A stale replica or a transient policy read failure could therefore produce a native JWT for an account that is restricted to OIDC-only login.

The repair:

1. Eager-loads `WithOidcIdentities()` in the same primary-bound read transaction that loads the activated account.
2. Adds `OIDCService.IsUserRestrictedToOIDCLoaded`, which evaluates only the loaded edge and returns an error when the edge is unloaded. It never falls back to another query.
3. Maps an unloaded edge or evaluation error to the generic `503` unavailable response, never a session and never token signing.
4. Keeps an evaluated restriction as the generic denial (`401`) and keeps the placeholder-password rule.
5. Preserves issuer/subject prelinks, `created_at` anti-reuse checks, account activation, native JWT issuance/lifetime, expiry checks, and claim-before-redemption ordering.
6. Replaces the direct `AuthService.GenerateJWTToken` call with an injectable `signJWT` field. The production constructor still binds it to `auth.GenerateJWTToken`; tests use `SetTokenSignerForTest` to prove zero signing on denied/indeterminate paths.

`IsUserRestrictedToOIDC` keeps its previous password-login behavior for existing callers, and its fallback path is unchanged. The new comment states why that contract is unsafe for the external-auth path.

## 3. Requirement matrix

| Requirement | Status | Evidence |
| --- | --- | --- |
| Policy-read failure yields no JWT and zero signing | PASS | `TestExternalAuthPolicyReadFailureFailsClosed`: injected OIDC read error -> `503`, body has no token, signer count 0, provider redemption occurred once, replay `401` |
| Primary-only restriction honored against a genuinely separate stale reader | PASS | `TestExternalAuthUsesPrimaryPolicySnapshot`: `VACUUM INTO` stale SQLite reader, stale OIDC query count 0, primary-only restriction denies |
| Eagerly loaded empty edge permits without fallback lookup | PASS | Same test: eligible user with no identities receives a session; stale query count remains 0 |
| Loaded restricted edge denies | PASS | Same test plus `TestExternalAuthRespectsOIDCOnlyLoginPolicies` |
| Placeholder-only account denies | PASS | `TestExternalAuthRespectsOIDCOnlyLoginPolicies` |
| Linked-provider-only restriction denies | PASS | `TestExternalAuthRespectsOIDCOnlyLoginPolicies` (identity on an `OIDCLoginOnly` provider) |
| Disabled account denies | PASS | `TestExternalAuthLocalAccountAndCallbackHeaders` (`deactivated` status) |
| Deleted account denies | PASS | `TestExternalAuthRejectsDeletedAccount` (new; soft-deleted user, no session) |
| Recreated account denies | PASS | `TestExternalAuthRejectsRecreatedAccount` (`created_at` mismatch) |
| Unrestricted success, native session, RBAC/project isolation | PASS | `TestExternalAuthSessionsAndIndependentTabs`, `TestExternalAuthOwnerUsesRootDefault` |
| Existing password and OIDC behavior preserved | PASS | Password assertions in `TestExternalAuthSessionsAndIndependentTabs` and `TestExternalAuthRespectsOIDCOnlyLoginPolicies`; `TestAuthService_*JWT*` and `TestAuthService_AuthenticateUser` pass; OIDC suite failures are pre-existing (section 5) |
| Wrong verifier/audience/request ID/callback/token does not consume | PASS | `TestExternalAuthProviderBindingsAreSingleUse` |
| Wrong binding followed by valid direct redemption | PASS | Same test: five rejected bodies leave the token usable, then a valid redemption succeeds once |
| Consumer abandons a claimed flow after provider failure | PASS | `TestExternalAuthAbandonsLocalFlowAfterProviderRejection`: one redeem attempt total, second request `401` without retry |
| Token swap across requests | PASS | `TestExternalAuthProviderTokenSwapAcrossRequests` |
| Provider token expiry | PASS | `TestExternalAuthProviderTokenExpiry` |
| Same subject, distinct issuers | PASS | `TestExternalAuthSameSubjectDistinctIssuers` |
| Concurrent callbacks | PASS | `TestExternalAuthReplicaClaimsAndFailureRecovery`, `TestExternalAuthProviderConcurrentRedemption`; also run under `-race` |
| Replay of spent flow or token | PASS | Session test (spent flow), binding test (spent token), race suite |
| Lost provider reply is not retried | PASS | `TestExternalAuthReplicaClaimsAndFailureRecovery` (`externalProviderLost`) |
| Separate counters for requests, consumptions, and local sessions | PASS | Fixture counters `created`, `redeemAttempts`, `consumed`, `sessions`; asserted in the session, replica, cooldown, and concurrency tests |
| Consumer fault: primary read failure | PASS | `TestExternalAuthClaimReadFailureDoesNotRedeem` (uncertain claim read stops before provider) and `TestExternalAuthPolicyReadFailureFailsClosed` |
| Consumer fault: delete ambiguity | PASS | `TestExternalAuthClaimDeleteWithoutEffectDoesNotRedeem` (SQLite `RAISE(IGNORE)` trigger) |
| Consumer fault: signing failure | PASS | `TestExternalAuthSigningFailureDoesNotIssueSession` |
| Populated BASE-to-feature migration, auth disabled | PASS | Section 5, migration check |
| Provider-neutral, versioned wire documentation | PASS (draft) | `docs/en|zh/guides/external-authentication-protocol.md`, `docs/reference/external-authentication-v1.openapi.yaml` |

## 4. Regression proof for SEC-01

Negative control performed during the repair: the repaired `Finish` was temporarily reverted to the old account-only load plus `IsUserRestrictedToOIDC`, while keeping the signing seam. Both SEC-01 tests failed as expected (`TestExternalAuthPolicyReadFailureFailsClosed` returned `200` instead of `503`; `TestExternalAuthUsesPrimaryPolicySnapshot` observed 1 stale-reader query instead of 0 and issued a session). Restoring the repair returned both tests to PASS. This control is what proves the tests target the defect rather than merely exercising the happy path.

## 5. Verification ledger

### Go

| Command | Result | Notes |
| --- | --- | --- |
| `go test -race -count=1 -run TestExternalAuth ./internal/server/api/` | PASS (60.8s) | 21 tests, including the new deleted-account test |
| `go test ./internal/server/api/ -run TestExternalAuthRejectsDeletedAccount -v` | PASS | New test, standalone |
| `go test ./internal/server/biz/ -run 'TestAuthService_GenerateJWT|TestAuthService_AuthenticateJWT|TestAuthService_AuthenticateUser|TestGenerateJWT'` | PASS | Native JWT and password paths |
| `go test ./internal/server/biz/ -run 'OIDC|...'` | FAIL (6 OIDC tests) | Identical failures at BASE; caused by the environment's SQLite time scan (for example `last_login_at`: string into `*time.Time`), not by the repair |
| `make test-backend-all` | root module FAIL, then aborted before `llm`/desktop | 133 failing test names; the set is exactly identical at BASE and at the repaired tree (`comm` on normalized `--- FAIL:` names is empty in both directions) |
| `cd llm && go test ./...` | PASS | Run separately because `make` stopped on the root module |
| `cd cmd/axonhub-desktop && go test ./...` | PASS | Same reason |
| `go vet ./internal/server/api/ ./internal/server/biz/` | 2 warnings | Only `stream_lifecycle_test.go:179/232` (context leak); that file is unchanged by the feature and the warnings are identical at BASE |
| `make lint-privacy` | PASS | |
| `golangci-lint` | NOT RUN | Binary not installed in this environment; no tool installation was attempted |
| `make build` | PASS | Frontend `vite build` plus backend `go build -tags=nomsgpack` |
| `env GOMAXPROCS=2 GOFLAGS=-p=1 make generate` | PASS | Run in a detached worktree at `1e63cfb4` with the repaired sources; exit 0; `git diff`/`git status` showed no generated changes |

Environment note: the root-module failures are a pre-existing local SQLite issue where `modernc` returns time columns as strings under this host's locale/timezone configuration. They affect unrelated packages (`datamigrate`, `backup`, `biz`, `api`, `gc`, `gql`, `orchestrator`, `plugin`). The BASE tree fails the same 133 named tests. No attempt was made to fix this baseline issue, per the brief.

### Frontend

| Command | Result | Notes |
| --- | --- | --- |
| `pnpm install --frozen-lockfile` | PASS | pnpm 10.34.5, the pinned version |
| `pnpm test:unit` (`node --test "src/**/*.test.mjs"`) | PASS | fail 0, skipped 1 |
| `node --test src/features/auth/data/external-callback.test.mjs` | PASS | fail 0 |
| `pnpm exec vitest run --maxWorkers=2` | PASS | 1 test |
| `pnpm exec tsc -p tsconfig.app.json --noEmit` | EXIT 2 | Only `TS5101: Option 'baseUrl' is deprecated` in `tsconfig.app.json` with TypeScript 6.0.3. The tsconfig, package manifest, and lockfile are unchanged between BASE and feature; no source type errors were reported |
| `pnpm lint` | 510 problems (336 errors, 174 warnings) | Identical rule distribution at BASE (exact same counts); zero findings in any of the nine feature-touched frontend files |

### Migration check (populated BASE -> feature)

A temporary probe (deleted afterwards, never committed) opened a file-backed SQLite database through the production `db.NewEntClient` path:

1. At BASE `7da8ad68`, it created a project, an activated user, an API key, and an OIDC identity, then closed the client.
2. The repaired tree opened the same file via `db.NewEntClient`, which runs the same schema migration and data migration used at startup.
3. The probe verified the project, user, API key, and prelinked OIDC identity were preserved, and that the new `external_auth_transactions` table exists, accepts a row, and deletes it.
4. External authentication is disabled by default (`conf.ExternalAuth` is a zero-valued `externalauth.Config`; `conf/conf.go:40`), so the upgrade path runs without enabling the feature.

### Not tested

- PostgreSQL/MySQL: no server available (`pg_isready` reports no response on `/var/run/postgresql:5432`; `AXONHUB_EXTERNAL_AUTH_TEST_POSTGRES` unset). Starting infrastructure was out of scope. The PostgreSQL variant of `TestExternalAuthUsesPrimaryPolicySnapshot` is skipped by design when the dialect is not `sqlite3`.
- Live identity provider and browser E2E: prohibited by the brief; no live requests were made.
- `golangci-lint`: not installed.
- A green root-module suite: blocked by the pre-existing environment failure described above.

## 6. Package hygiene and archive

Tracked artifacts removed from the worktree after byte-for-byte archiving:

```
/home/mehdi/Project/tartarus/axonhub-repair-archive/2026-11-30-handoff/
  .zcodeignore                                            bdd7d4f738f7cd4bae84b6fbd143538abbc2dc218642dcda3cfcc0011bb7108c
  deepseek-axonhub-review-prompt.md                       a34660a179217eaf50d546e9f5e2a859fb95131d354bc03a9e7ea498654e9a06
  axonhub-external-auth-v1-handoff/CHANGED-FILES.txt      fecd81d95b09ec3badb38e0f03e232c1db50468f46eb7108bfaa61dedda78215
  axonhub-external-auth-v1-handoff/REVIEW.md              aacac2642420a239300586406ccfa3a810eaadfc8dd985d1a714b1423a064938
  axonhub-external-auth-v1-handoff/axonhub-external-auth-v1.bundle  00d34ee721cc5a60a939b715d3060bdc65ea83389b9fe09d9130df1c4d54afa9
```

`git add .` was never used. The untracked Astra report directory `AxonHub-Independent-Review-1e63cfb4/` and the untracked `review-output/` directory (including this report and the supplied repair prompt) were left in place. Neither is part of the patch and neither should be committed.

## 7. Inventories

### Full feature (BASE `7da8ad68` -> feature `1e63cfb4`)

54 files, 5983 insertions, 104 deletions:

```
 .zcodeignore                                       | 212 ++++++++
 axonhub-external-auth-v1-handoff/CHANGED-FILES.txt |  47 ++
 axonhub-external-auth-v1-handoff/REVIEW.md         |  61 +++
 .../axonhub-external-auth-v1.bundle                | Bin 0 -> 61382 bytes
 conf/conf.go                                       |  32 +-
 conf/conf_test.go                                  |  48 ++
 config.example.yml                                 |  22 +
 deepseek-axonhub-review-prompt.md                  | 149 ++++++
 docs/en/guides/external-authentication.md          |  61 +++
 docs/zh/guides/external-authentication.md          |  61 +++
 frontend/src/features/auth/data/auth.test.mjs      |  74 ++-
 frontend/src/features/auth/data/auth.ts            |  33 +-
 .../features/auth/data/external-callback.test.mjs  |  86 ++++
 frontend/src/features/auth/data/initialization.ts  |   5 +-
 .../auth/sign-in/components/user-auth-form.tsx     |  26 +-
 frontend/src/lib/api-client.ts                     |   7 +-
 frontend/src/lib/auth-redirect.ts                  |  16 +
 frontend/src/locales/en/base.json                  |   1 +
 frontend/src/locales/zh-CN/base.json               |   1 +
 go.mod                                             |   2 +-
 internal/ent/client.go                             | 186 ++++++-
 internal/ent/ent.go                                |   2 +
 internal/ent/entql.go                              | 172 +++++--
 internal/ent/externalauthtransaction.go            | 125 +++++
 .../externalauthtransaction.go                     |  78 +++
 internal/ent/externalauthtransaction/where.go      | 253 +++++++++
 internal/ent/externalauthtransaction_create.go     | 562 ++++++++++++++++++++
 internal/ent/externalauthtransaction_delete.go     |  88 ++++
 internal/ent/externalauthtransaction_query.go      | 563 +++++++++++++++++++++
 internal/ent/externalauthtransaction_update.go     | 305 +++++++++++
 internal/ent/hook/hook.go                          |  12 +
 internal/ent/intercept/intercept.go                 |  30 ++
 internal/ent/internal/schema.go                    |   2 +-
 internal/ent/migrate/schema.go                     |  26 +
 internal/ent/mutation.go                           | 472 +++++++++++++
 internal/ent/predicate/predicate.go                |   3 +
 internal/ent/privacy/privacy.go                    |  28 +
 internal/ent/runtime/runtime.go                    |  20 +
 internal/ent/schema/external_auth_transaction.go   |  43 ++
 internal/ent/tx.go                                 |   3 +
 internal/server/api/external_auth.go               | 219 ++++++++
 internal/server/api/external_auth_callback.js      |  54 ++
 internal/server/api/external_auth_test.go          | 526 +++++++++++++++++++
 internal/server/api/fx_module.go                   |   1 +
 internal/server/api/system.go                      |  15 +-
 internal/server/biz/external_auth.go               | 241 +++++++++
 internal/server/biz/external_auth_store.go         | 211 ++++++++
 internal/server/biz/fx_module.go                   |   1 +
 internal/server/externalauth/config.go             | 206 ++++++++
 internal/server/externalauth/config_test.go        |  83 +++
 internal/server/externalauth/json.go               | 103 ++++
 internal/server/externalauth/provider.go           | 261 ++++++++++
 internal/server/externalauth/provider_test.go      | 243 ++++++++++
 internal/server/routes.go                          |   6 +
 54 files changed, 5983 insertions(+), 104 deletions(-)
```

The five `.zcodeignore`/handoff/prompt files are removed by the repair, so they are not part of the intended final patch.

### Repair only (feature `1e63cfb4` -> repaired worktree, uncommitted)

Modified (5):

```
 docs/en/guides/external-authentication.md          |   2 +
 docs/zh/guides/external-authentication.md          |   2 +
 internal/server/api/external_auth_test.go          | 791 ++++++++++++++++++---
 internal/server/biz/external_auth.go               |  45 +-
 internal/server/biz/oidc.go                        |  31 +
```

Added (4, all untracked):

```
 docs/en/guides/external-authentication-protocol.md        291 lines
 docs/zh/guides/external-authentication-protocol.md        196 lines
 docs/reference/external-authentication-v1.openapi.yaml    420 lines
```

Deleted (5, all archived):

```
 .zcodeignore
 deepseek-axonhub-review-prompt.md
 axonhub-external-auth-v1-handoff/CHANGED-FILES.txt
 axonhub-external-auth-v1-handoff/REVIEW.md
 axonhub-external-auth-v1-handoff/axonhub-external-auth-v1.bundle
```

Tracked diff totals: 10 files changed, 751 insertions, 589 deletions. Untracked documentation adds 907 lines.

## 8. Documentation

- `docs/en/guides/external-authentication-protocol.md` and its Chinese counterpart are the provider-neutral, versioned wire reference. They state that they are reconstructed from this build, not ratified, and must be reconciled with the normative protocol.
- `docs/reference/external-authentication-v1.openapi.yaml` is an OpenAPI 3.1 draft (`1.0.0-draft`, `x-status: implementation-profile-draft`) with the two endpoints, schemas, error responses, and security scheme. It parses with PyYAML.
- Both operator guides link to the protocol reference and the OpenAPI sketch with valid relative paths.
- No provider product names, private paths, or personal context appear in the new documents.
- The documents cover endpoints, fields, status codes, errors, headers, the 8192-byte bound, duplicate-key/null/additive-member handling, canonical unpadded base64url, S256, lifetimes, exact callback/origin/path matching, issuer/subject stability and case handling, non-reassignment, browser fragment scrubbing, CSP, `no-store`, `no-referrer`, cookie binding, base paths, disabled behavior, primary-bound policy, unavailable-vs-denied, durable claims, no retries, and provider/operator responsibilities.

Unresolved normative gaps (kept explicit in section 10 of both protocol documents):

1. Whether the normative request/response members, error codes, and status mapping match this profile.
2. Whether the normative contract requires any response member this profile treats as optional, or the reverse.
3. Provider-side lifetime, durable single-use across restore, and failover guarantees remain provider-owned and are untested here.

## 9. Worktree status and final checks

`git status --short`:

```
 D .zcodeignore
 D axonhub-external-auth-v1-handoff/CHANGED-FILES.txt
 D axonhub-external-auth-v1-handoff/REVIEW.md
 D axonhub-external-auth-v1-handoff/axonhub-external-auth-v1.bundle
 D deepseek-axonhub-review-prompt.md
 M docs/en/guides/external-authentication.md
 M docs/zh/guides/external-authentication.md
 M internal/server/api/external_auth_test.go
 M internal/server/biz/external_auth.go
 M internal/server/biz/oidc.go
?? AxonHub-Independent-Review-1e63cfb4/
?? docs/en/guides/external-authentication-protocol.md
?? docs/reference/
?? docs/zh/guides/external-authentication-protocol.md
?? review-output/
```

`git diff --check`: clean (exit 0). Untracked documents were separately checked for trailing whitespace: none. `HEAD` is still `1e63cfb4`; nothing is staged.

Temporary verification worktrees under `/tmp` were pruned by the environment during the session; the BASE worktree was recreated under `/var/tmp` for the ESLint and migration checks and was removed after use. Disposable databases and probes were deleted.

## 10. Draft PR title and body

Title: `feat(auth): add external HTTP dashboard authentication`

Body:

```markdown
## Summary

Adds optional external HTTP dashboard authentication to AxonHub. An external
provider that implements External Authentication Protocol v1 can sign in an
existing, operator-prelinked local user. AxonHub still issues its own native
dashboard session, and local accounts, roles, API keys, project isolation, and
password/OIDC flows are unchanged. The feature is off by default.

## Security model

- Only activated, prelinked accounts can sign in; there is no just-in-time
  provisioning, email matching, or role import.
- Prelinks are keyed by exact issuer/subject and carry the local user's
  `created_at` to detect ID reuse after deletion.
- The account and its OIDC identities are read together from the primary
  database in one host-scoped transaction. The OIDC-only login restriction is
  evaluated from that snapshot. An unloaded or failed policy read returns the
  generic unavailable response and never signs a token; an evaluated
  restriction returns the generic denial.
- Transactions are durable, encrypted at rest, single-use, and claimed with a
  conditional delete before the provider call. Ambiguous provider outcomes are
  not retried.
- Browser binding uses a per-flow cookie, a fragment-scrubbed callback page
  with CSP/no-store/no-referrer, and S256 PKCE.

## Changes

- External auth provider client, config validation, and response registry
  (`internal/server/externalauth`).
- Start/callback HTTP handlers and the external auth service/store, including
  the primary-bound policy snapshot.
- New `external_auth_transactions` Ent table and generated code.
- Frontend sign-in entry, callback handling, and redirect helpers.
- EN/ZH operator guides, a provider-neutral protocol reference, and an OpenAPI
  3.1 draft.
- HTTP tests with a rejection-capable provider fixture, binding/expiry/replay,
  concurrency, stale-reader, delete-ambiguity, signing-failure, and migration
  coverage.

## Verification

- `go test -race -run TestExternalAuth ./internal/server/api/` passes (21 tests).
- Password/JWT regression tests pass.
- `make build` and `make lint-privacy` pass.
- Frontend unit tests, the callback test, and vitest pass; changed frontend
  files have no ESLint findings.
- A populated SQLite database created at the base revision upgrades through the
  normal startup migration with its data preserved and external auth disabled.
- Known local baseline: the root Go suite has 133 pre-existing SQLite
  time-scan failures that are identical before and after this change; the LLM
  and desktop modules pass.

## Follow-ups

- Reconcile the reconstructed protocol profile with the normative v1 documents
  (request/response members, error codes, status mapping).
- Run the PostgreSQL variant in CI (the stale-reader fixture is SQLite-only
  locally).
- Repair the repository-wide ESLint backlog separately; this change adds no new
  findings.
```

## 11. Verdict

- READY FOR HUMAN CODE REVIEW: yes, for the SEC-01 repair, the TEST-01 fixture and tests, the package cleanup, and the draft documentation. The security defect is fixed and has a negative control; all 21 external-auth tests pass under the race detector; the populated upgrade check passes; the build and privacy lint pass.
- PR gaps: the normative protocol has not been reconciled, so do not claim ratified v1 conformance; the PostgreSQL engine variant was not exercised; `golangci-lint` was unavailable; the feature commit title is not conventional (fix at squash/merge); the five archived artifacts still exist in the BASE-to-feature history and should be excluded or removed at squash time.
- Production gaps: live-provider and browser E2E testing, provider-side single-use guarantees, and multi-replica deployment validation remain external. The repository-wide root-suite and ESLint failures are pre-existing and unrelated, but they mean this environment cannot demonstrate a fully green baseline.
