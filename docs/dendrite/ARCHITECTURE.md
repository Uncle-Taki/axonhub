# Dendrite — DDD and extraction architecture

> **Planning precedence.** For the owner-approved Dendrite inference gateway, use [GATEWAY-PLAN.md](GATEWAY-PLAN.md) and [GATEWAY-PROMPTS.md](GATEWAY-PROMPTS.md). This document records the existing host/module or historical native-management design. The new roadmap specifies proposed changes and their approval gates.

Design date: 2026-11-30. Implementation status: **module constructed and locally
verified; native integration BLOCKED (no runtime-certified target)**. This
revision supersedes the previous flat Dendrite package proposal and the chat
example using `internal/modules`. The user-selected roots are
`src/modules/dendrite` and `src/lib/adapters/dendrite`; both now exist.

Route: `go-engineering` + `go-ddd-hexagonal`. Outcome: evidence-led design,
business reconciliation and implementation instructions. See
[consolidated gap analysis](reviews/03-consolidated-gap-analysis.md),
[implemented module](MODULE.md), [native API matrix](reviews/03-native-api-matrix.md),
[business checklist](reviews/03-business-checklist.md) and
[final implementation prompt](../../03-DEEPSEEK-IMPLEMENT.md).

## 1. Current state versus target

**FACT:** `main.go` constructs global repository/service/action containers,
shared middleware and one `externalauth.Provider`, then registers routes on the
existing Gin engine. Feature code is spread through `src/controller`,
`src/services`, `src/actions`, `src/repositories`, `src/models`,
`src/lib/schemas` and shared adapters.

**FACT — implemented:** `src/modules/dendrite` now contains public
`contracts`, the `domain` access aggregate, `application` use cases/ports,
internal `http`/`identity`/`axonhub`/`postgres` adapters, a module migration and
the `module.go`/`api.go` facade. `src/lib/adapters/dendrite` contains the host
config, shared-session principal shim and fail-closed native gateway. `main.go`
loads host config, migrates and constructs the module only when enabled, and
registers one authenticated `/api/v1/dendrite` group on the existing listener.

**FACT — shared repairs:** B-R01 login/session issuance ordering is corrected
and tested (three token slots persisted, then the account/LastLogin evidence,
with cleanup on failure and no OTP restoration). LOGIN-CLEANUP-01 is fixed with
per-user login generations, atomic Redis token writes and compare-and-delete
cleanup. The established JWT claim shape is preserved for the existing
255-character session column and token consumers. B-R02/B-R03 remain as
previously verified.

**FACT — gate:** the exact native AxonHub target is still UNKNOWN. The only
inspected tree is the official unmodified `v1.0.0-beta11`; no operation is
runtime-verified. Therefore the shipped native mode is `unavailable` and every
dependent HTTP operation returns `503 native_unavailable`.

**PROPOSAL retained:** keep a vertical Dendrite management context with its own
rules, use cases, HTTP routes, integration mappings and migrations. Connect it to
existing Heimdall and native AxonHub through explicit adapters. Keep the same Go
module, process, listener, deployment, DB and Redis initially. Future service
extraction is a boundary objective, not permission to rewrite every legacy
context now.

## 2. Context map and business language

| Context / actor | Owns | Relationship to Dendrite |
| --- | --- | --- |
| Heimdall identity/session | Users, mobile OTP, sessions, source/platform validation, account status, profile, generic external auth | Existing provider of identity/session capabilities through a host adapter; do not move/copy it into Dendrite |
| Dendrite customer management | Trusted customer/project binding, platform entitlement versus customer subset, management authorization and policy transitions | New bounded context |
| Native AxonHub | Projects, channels, models, native roles/users/keys, inference enforcement and consumption data | External system behind an anti-corruption boundary; selected version/operations unverified |
| Existing commerce | Payments, subscriptions, plans/grants and associated transaction workflows | Remains existing Heimdall behavior; no new commercial billing subsystem |
| Platform operator | Initial customer/project/admin provisioning and maximum entitlement | Trusted workflow; manual supported provisioning is sufficient for phase one |
| Customer administrator | Own assigned resources, permitted policies, project keys, own personal keys and usage/profile | Active authenticated principal with trusted assignment; not a native global administrator |
| API consumer | Calls native inference using an assigned downstream key | Does not require a panel account or Dendrite inference path |

A customer is a B2B integration scope with exactly one native Project. It is not an Organization or a hierarchy. A project key may be distributed to a named application/team without a recipient entity. A personal key has a stable individual native owner and cannot be simulated by renaming a project key. Downstream credentials and server management credentials are distinct.

## 3. Requested directory hierarchy and ownership

```text
src/
├── modules/
│   └── dendrite/
│       ├── module.go                 # New, route/lifecycle composition
│       ├── api.go                    # Public dependencies / actual published facade
│       ├── contracts/                # Public boundary DTOs + host dependency protocols
│       ├── migrations/               # Dendrite integration state only
│       └── internal/
│           ├── domain/               # Owned policy/binding rules; no infrastructure
│           ├── application/          # Use cases, inner ports, transaction orchestration
│           └── adapters/
│               ├── http/             # All Dendrite management handlers/middleware/DTO mapping
│               ├── postgres/         # Owned mapping/policy/operation persistence
│               ├── identity/         # Public identity snapshot -> inner principal translation
│               └── axonhub/          # Public gateway snapshots/errors -> inner domain translation
│
└── lib/
    ├── externalauth/                 # Existing generic auth remains shared
    └── adapters/
        └── dendrite/
            ├── dependencies.go      # Host adapter construction; no module business rules
            ├── config.go            # One host-side native config/credential-reference loader
            ├── identity.go          # Existing Heimdall auth/user/session integration
            ├── axonhub/             # Concrete native HTTP/GraphQL protocol clients/documents
            └── ...                  # Only real existing-infrastructure dependency adapters
```

Names inside each directory may follow actual Go conventions; do not create empty packages or dummy files. Each directory above has a defined responsibility, but leaf subpackages should exist only when implemented. Tests live beside their owning code; cross-boundary/runtime tests may use a focused integration test directory.

The two adapter locations serve different purposes:

| Location | Responsibility | Must not contain |
| --- | --- | --- |
| Module `internal/adapters/http` | Gin transport for the panel, validation, response projection, safe recovery/audit hooks | Shared login implementation or raw gateway proxy |
| Module `internal/adapters/postgres` | Dendrite-only state mapping and locking | Copied native key/project/usage stores |
| Module `internal/adapters/identity` | Translate host identity contracts into application principal/eligibility inputs | OTP/JWT signing, duplicate session verification |
| Module `internal/adapters/axonhub` | Anti-corruption mapping into module value types/errors; implement inner use-case ports | Another network client or duplicate GraphQL documents |
| Host `src/lib/adapters/dendrite` | Adapt actual Heimdall services/infrastructure and native transport to module-owned public dependency contracts | Customer/project policy, use-case orchestration, customer handlers |

The host directory handles dependency integration, not ownership of the dependencies themselves. Existing SMS/Redis/user services are reused, not copied into it. All Dendrite business logic and management routes remain in the module.

## 4. Go visibility and import direction

**Go constraint:** `src/lib/adapters/dendrite` cannot import `src/modules/dendrite/internal/...`; it is outside the subtree allowed to import that nested `internal`. Do not remove `internal`, export concrete domain/GORM models or create a circular import to work around this.

Use two intentional boundaries:

1. Inner application ports express use-case needs using module-owned domain/application types.
2. Public `contracts` express host integration inputs/results as explicit plain types and narrow dependency protocols. Host adapters implement these. Internal identity/AxonHub adapters translate these boundary values into inner types.

This is a real translation seam between host/native concerns and the extractable context. Do not add a second interface/wrapper for every method where no translation/substitution is needed. Contracts contain neither native generated SDK structs nor GORM/Gin/session-signing types; the public router/composition facade may accept Gin/DB handles as technical startup dependencies without passing them inward.

Allowed direction:

```text
main / existing composition
    ├── src/lib/adapters/dendrite ──> src/modules/dendrite/contracts
    │      ├── existing shared auth/services/adapters
    │      └── native HTTP/GraphQL transport
    └── src/modules/dendrite (module.go/api.go)
           ├── contracts
           └── internal adapters ──> internal application ──> internal domain
                      └────────────> public host contracts
```

`module.go` must not import `src/lib/adapters/dendrite`. Main supplies host implementations through public contracts; this prevents a dependency cycle. Domain imports no Gin, GORM, Redis, config globals, host services or AxonHub clients. Application imports no host implementations, native generated models or HTTP framework. Other contexts cannot import Dendrite internals.

Published API/contracts are small and intentional, not a global shared-model package. Prefer separate identity read/session evidence, gateway key operations, metadata, analytics and policy transport interfaces where capabilities/fakes differ; avoid one universal service container.

## 5. Injection and serving

One existing Heimdall listener serves `/api/v1/dendrite`; module registration is explicit. Conceptual assembly (names/signatures are design, not current source):

```go
host := dendritehost.NewDependencies(hostConfig, sharedServices, sharedInfrastructure)
management := dendrite.New(dendrite.Dependencies{
    Identity: host.Identity,
    Gateway:  host.Gateway,
    // Existing DB pool and safe session/limiter hooks are injected at the edge.
})
management.RegisterRoutes(apiV1)
```

The public constructor wires internal persistence, identity/gateway translators, use cases and handlers. The host factory may receive legacy shared containers temporarily at composition, but must expose only the narrow dependencies Dendrite actually consumes. Do not pass global repository/service buses into the domain/application.

Management enablement is independent of `EXTERNAL_AUTH_ENABLED`. Disabled management registers no management routes and does not affect existing clients. No new executable, native-browser login, downstream JWT issuer, inference proxy, deployment or infrastructure is added.

## 6. Domain model: owned state versus native projections

**PROPOSAL:** use a customer-project access aggregate (or the smallest equivalent supported by implementation) for the coupled assignment/entitlement invariants. It contains stable binding references, active/revoked state, trusted platform grants, customer selection, version and desired/applied policy revision. Optional native human linkage is explicit and operator provisioned. Do not infer customer identity from email or create a separate organization/customer-management hierarchy.

| Concept | Ownership and invariant |
| --- | --- |
| Customer/project binding | Dendrite integration state; one customer -> one native project; no accidental cross-customer sharing; authenticated principal assigned by operator |
| Principal / native user link | Shared identity authoritative; minimal stable mapping only if native personal operations need it; not caller-controlled |
| Entitlement / selected subset | Platform grant is the upper bound; customer may narrow only; platform revocation cannot be overridden |
| Effective policy | Intersection enforced by certified native mechanism on all existing/new key types/profiles/routes |
| Policy operation | Minimal durable revision/outcome/reconciliation state; no credentials or copied native response bodies |
| Key/project/channel/model/usage | Native entities; Dendrite keeps typed references/projections and authorization rules, not duplicate durable stores/aggregates |

Value objects may represent customer/project/principal/resource references, bounded date periods, validated CIDR policy, key kind and policy revision. Add them when they protect a real invariant; do not wrap every scalar mechanically.

Profile state and successful-login evidence stay shared. Do not use aggregate `LastLogin` as step-up evidence; historical data is ambiguous and resumed session changes remain under verification.

## 7. Transactions, concurrency and native enforcement

Owned assignment/policy/operation writes use existing Heimdall PostgreSQL with constraints, revision checks and an explicit local transaction boundary. Register module migrations once in the existing runner with stable IDs/rollback guidance. No native database access, duplicate auto-migration path or new DB server. Redis is reused for session/budget/coordination only where justified; an in-process mutex is insufficient for cross-replica policy races.

PostgreSQL, Redis and native AxonHub are not a distributed atomic transaction. Design operation idempotency, ambiguity, reconciliation and crash recovery explicitly. A local `blocked` flag or a BFF 503 does not stop already-issued native inference keys.

F08/F10 therefore require a verified native atomic update or safe native restriction/suspension sequence before activation. There is no assumed project-freeze API. If none exists, the operation is blocked pending supported options. New keys must inherit current enforced policy before becoming usable, not merely before their secret is returned. Empty native filters may mean unrestricted; actual deny-all behavior must be proved.

Policies must cover existing/new project and personal keys, alternate profiles, aliases/mappings, fallback, caches and every supported inference protocol. Reconcile partial errors without blindly repeating ambiguous writes or overriding a newer revision. Preserve other customers and native platform status. Document propagation and in-flight semantics.

## 8. HTTP/auth and confidentiality contract

All useful management routes belong in module HTTP adapters. Prefix `/api/v1/dendrite` is the target; route details remain subject to actual conventions/native proof.

| Method | Route | Business capability |
| --- | --- | --- |
| GET | `/project` | F03/F04 own binding/project |
| GET | `/dashboard`, `/dashboard/daily` | F05/F06 totals, outcomes, token/cost trends |
| GET | `/channels`, `/models` | F07/F09 safe assigned/effective metadata |
| PATCH | `/channels/:id/status` | F08 customer channel subset |
| GET / PATCH | `/model-policy` | F10 project-wide customer model subset |
| GET / POST | `/api-keys` | F11/F12 bounded listing/creation; native personal My keys view |
| GET / PATCH | `/api-keys/:id` | Safe details/rename/IP policy as supported |
| PATCH | `/api-keys/:id/status` | Disable/enable/archive without losing history |
| POST | `/api-keys/:id/reveal` | F14 repeated explicit authorized retrieval |
| GET | `/api-keys/:id/usage` | F15 owner/project-scoped historical consumption |
| GET | `/profile` if useful for panel projection | F16/F18 shared identity/current role/availability |

Reuse shared OTP/name/email/logout endpoints instead of cloning them. A module profile route is a read projection or thin delegate, not a second identity authority. Generic external-auth routes stay outside the module; their optional browser completion remains unmounted.

Existing Heimdall session verification precedes module admission: signature, token type, expiry, exact Redis slot, platform/source and active account. Tokens currently have no audience claim. Never treat Origin, user-supplied project ID or shared registration access alone as customer authorization. A host middleware shim can translate shared authenticated context into public principal evidence; internal identity adapters must not depend on undocumented shared context keys/models.

Every use case resolves current trusted assignment/operation and resource project/owner before sensitive upstream commands. Unknown/dependency failure/revocation fails closed. Personal reveal requires exact owner; customer-admin status alone grants no other individual's secret. No new arbitrary customer RBAC/member management.

Use strict bounded inputs, fixed typed native operations, server-controlled endpoints/credentials, timeouts/cancellation and redacted transport/GraphQL errors. No raw native data passthrough. Channel DTOs omit provider credentials/base URLs/headers; normal key DTOs mask/omit secrets. Reveal has explicit POST, TLS/no-store, limits and audit actor/key/time/outcome without secret. Add safe management logging/recovery without removing metadata needed by shared source verification. Existing `authpath.IsExternal` does not cover Dendrite paths.

## 9. Scope comparison and availability

The business checklist is authoritative for customer outcomes; `00-SHARED-SCOPE.md` supplies approved exclusions and engineering constraints. Preserve both; record conflicts explicitly rather than silently relaxing requirements. See every-checkbox mapping in the gap analysis.

Mandatory retained exceptions are F08 channel toggle, F10 customer-wide model policy, F12 genuine personal ownership and F14 repeated existing-key reveal. Historical source candidates/mock tests cannot satisfy them. F17 balance and F18 last successful login allow explicit unavailable states when evidence is absent; this does not authorize dropping unconditional features. Costs/quota unavailable must differ from zero. Include archived/disabled historical usage, key consumption ranking/identification and conditional channel-provider quota display from the business checklist, not only the older F labels.

## 10. Alternatives and trade-offs

- **Keep the old flat package:** fewer initial files, but does not meet the requested visible/extractable boundary. Superseded.
- **Put every implementation inside the module:** simplest single extraction unit, but conflicts with the requested separate host-dependency directory. Not chosen.
- **Chosen two-location boundary:** module owns policy/use cases and internal edge translators; host directory owns actual existing-service/native protocol integration through public contracts. More explicit mapping, but legal Go imports and clear future replacement seams. Never duplicate clients or rules to fill directories.
- **Rewrite every legacy context now:** larger cross-transaction/compatibility risk without evidence. Future identity/commerce modules remain candidates; current work changes Dendrite and required shared fixes only.

For extraction, move the module subtree, provide a new host implementation of the public dependency contracts, and supply a new process bootstrap/config/migration runner. Replace in-process identity access with an authenticated remote adapter only when its revocation/failure semantics are designed. Existing shared transactions, data ownership, contracts and operational deployment still require migration work; folder movement alone does not create a safe microservice.

## 11. Migration and verification sequence

1. Preserve current dirty source/index and verify the unfinished shared session changes, including same-second token-cleanup ownership and outstanding SQL expectations.
2. Reconcile all business checklist items and A–I scenarios; classify actual evidence and missing/blocked outcomes.
3. Confirm native target/schema/credential operations; continue independent module design while target remains unknown, without enabling unsupported commands.
4. Create contracts/domain/application boundaries, host integrations and internal translators/persistence; wire one route group into existing main.
5. Implement all approved management journeys, native enforcement/reveal/personal proof, safe migrations and operations docs.
6. Test architecture/import boundaries, public contract compatibility, domain rules, ports with fakes, actual PostgreSQL/Redis concurrency, native disposable inference and two-customer A–I scenarios. Run both supported/primary Go toolchains and all required regression checks.

Completion requires business outcomes, not empty directories, endpoint count or green unit tests. Native target selection/credential permissions/personal semantics/enforcement remain **UNKNOWN/BLOCKED gates** until verified. No runtime architecture migration was performed while producing this document.

## 12. Implemented state (2026-11-30)

### Files and ownership

```text
src/modules/dendrite/
├── module.go                 Module, Migrate, New, Enabled, RegisterRoutes
├── api.go                    public Dependencies
├── contracts/contracts.go    Principal, snapshots, Gateway, error types
├── migrations/access.go      idempotent table/index + manual Rollback
└── internal/
    ├── domain/access.go      Access aggregate and policy invariants
    ├── application/
    │   ├── ports.go          Actor, views, queries, ports, errors
    │   └── service.go        authorization + use cases
    └── adapters/
        ├── http/{handler,routes,dto}.go
        ├── identity/identity.go
        ├── axonhub/gateway.go
        └── postgres/access_repository.go

src/lib/adapters/dendrite/
├── config.go                 env parsing; only NativeMode=unavailable
├── identity.go               shared Gin context -> contracts.Principal
└── gateway.go                UnavailableGateway for every operation
```

`main.go` wiring (actual):

```go
dendriteConfig, err := dendritehost.LoadConfig()
if dendriteConfig.EntryEnabled || dendriteConfig.ManagementEnabled {
    if err := dendrite.Migrate(db); err != nil { log.Fatal(err) }
}
dendriteModule, err := dendrite.New(dendrite.Dependencies{
    DB: db,
    Gateway: dendritehost.NewGateway(dendriteConfig),
    PrincipalFromContext: dendritehost.PrincipalFromContext,
    Enabled:           dendriteConfig.EntryEnabled || dendriteConfig.ManagementEnabled,
    EntryEnabled:      dendriteConfig.EntryEnabled,
    ManagementEnabled: dendriteConfig.ManagementEnabled,
})
// inside setupRoutes, after every legacy route:
dendriteModule.RegisterRoutes(base, middleware.AuthHandler())
```

### Enforced invariants and fail-closed points

- Identity: shared middleware result is re-checked (UUID, same user pointer,
  `models.Active`); inactive/missing/mismatched context is `401`.
- Admission: assignment loaded by principal only; missing/revoked/unknown role is
  `403`; no route accepts a project/customer identifier.
- Entitlement: selection is validated as a subset of the platform grant; an empty
  selection is explicit deny-all; repeated deny-all is a no-op.
- Concurrency: `UpdateCAS` uses `WHERE principal_id = ? AND revision = ?`; zero
  rows is `409`/`domain.ErrRevisionConflict`. Stale acknowledgements cannot lower
  `applied_policy_revision`.
- Policy ordering: native apply happens before the local CAS; native failure
  leaves local and effective state untouched.
- Keys: list responses never include secrets; reveal is POST with
  `no-store`/`no-cache`/`nosniff`; archived keys reject status/reveal with `409`;
  personal keys are owner-only for read/update/status/reveal/usage.
- Native: every operation of `UnavailableGateway` returns
  `UnavailableError{Operation, Reason}`, mapped to `503 native_unavailable`.
  No zeros, dates, keys or success are fabricated.
- Startup: invalid bool/mode/timeout, missing DB or missing principal translation
  fails when enabled; disabled mode constructs nothing and mounts nothing.

### Test coverage added

Domain rules; application fakes (authorization, IDOR, owner-only personal keys,
policy-before-persist, deny-all, widening denial, archived terminal, pagination,
unavailable propagation); HTTP handler (401/403/409/503, no-store reveal,
cross-owner denial, explicit request fields, route count); axonhub translation
and native error mapping; identity translation; postgres CAS with sqlmock and
corrupt-state rejection; migration idempotency/rollback; config matrix; module
enable/disable wiring; architecture import boundaries. Full command evidence is
in [03-test-results.md](reviews/03-test-results.md).

### What is not claimed

No native operation is certified. F08/F10/F12/F14 remain blocked, and no
business checkbox for native data is completed. The module's tests prove that it
fails closed and that its own authorization/policy rules hold; they do not prove
AxonHub enforcement, personal ownership or cross-tenant isolation at the native
layer. See the [business checklist](reviews/03-business-checklist.md).
