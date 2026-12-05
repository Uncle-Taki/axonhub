# Dendrite module — ownership, layout and invariants

> **Planning precedence.** For the owner-approved Dendrite inference gateway, use [GATEWAY-PLAN.md](GATEWAY-PLAN.md) and [GATEWAY-PROMPTS.md](GATEWAY-PROMPTS.md). This document records the existing host/module or historical native-management design. The new roadmap specifies proposed changes and their approval gates.

## Purpose

One B2B customer has exactly one AxonHub project. Dendrite owns the trusted
binding, the platform entitlement, the customer's narrowed channel/model policy
and its applied revision. AxonHub remains the owner of native projects, keys,
channels, models and usage. Dendrite never duplicates those entities, never
creates a second inference proxy and never edits AxonHub source, schema or UI.

## Layout and dependency direction

```text
main.go
  ├─ src/lib/adapters/dendrite        host shim: config, shared-session principal,
  │                                   fail-closed native gateway
  └─ src/modules/dendrite             public facade: Dependencies, New, Migrate,
                                      RegisterRoutes
       ├─ contracts/                  plain boundary DTOs + Gateway protocol
       ├─ migrations/                 Dendrite-owned table, idempotent
       └─ internal/
            ├─ domain/                Access aggregate (no infra imports)
            ├─ application/           use cases + owned ports + errors
            └─ adapters/
                 ├─ http/             transport validation and DTO projection
                 ├─ identity/         contracts.Principal -> application.Actor
                 ├─ axonhub/          contracts.Gateway -> application ports
                 └─ postgres/         AccessStore on the existing Heimdall DB
```

`domain` imports only the standard library and UUID. `application` imports
`domain` only. Adapters import inward. The module facade is the only package that
composes adapters; the host adapter imports public `contracts` only, because Go
`internal` forbids the reverse direction. `architecture_test.go` enforces these
rules (direct Gin/GORM imports are limited to the technical edges).

## Trusted identity and project resolution

1. Shared middleware validates signature, token type, Redis slot, expiry, source
   policy and active account, then sets `userID` and `user (*models.User)`.
2. `dendritehost.PrincipalFromContext` re-checks the UUID, user pointer, ID match
   and active status. It never trusts a request-supplied identity.
3. `identity.Translate` produces an `application.Actor`.
4. `Service.Authorize` loads `dendrite_customer_project_access` by principal. A
   missing, revoked or unknown-role assignment is `403`; missing and forbidden
   are deliberately indistinguishable.
5. `ProjectRef` comes only from that row. No route accepts a project/customer id.

## Access aggregate invariants

`domain.Access` protects four coupled fields: assignment status, role, platform
grant and customer selection.

- The platform grant is the upper bound. A customer selection can only narrow it.
- Empty `EnabledChannels`/`EnabledModels` is explicit deny-all, never
  "unrestricted". A deny-all is valid and still sends an empty native list.
- `SetGrant` intersects the retained selection when an operator narrows the
  entitlement; a platform revocation cannot be overridden by prior customer
  state.
- Every policy change increments `Revision` and `DesiredPolicyRevision`;
  `AcknowledgePolicy` accepts only a revision between the applied and desired
  values, so stale/out-of-order acknowledgements cannot roll back `applied`.
- Revoked assignments reject all mutations.

## Persistence, concurrency and rollback

`dendrite_customer_project_access` stores principal, customer, project ref, role,
status, four JSON text arrays and three revisions. `principal_id` is the primary
key, so one principal has one assignment; the project index supports operator
queries. `Create` is idempotent only at the application level (no duplicate
principal); `UpdateCAS` writes `WHERE principal_id = ? AND revision = ?` and maps
zero rows to `domain.ErrRevisionConflict`, so a concurrent provisioner or replica
cannot be overwritten. Selection arrays are stored as explicit `[]`, and corrupt
JSON fails closed instead of becoming deny-all.

`migrations.Migrate` runs once from startup when entry or management is enabled. It
uses `CREATE TABLE/INDEX IF NOT EXISTS` and no AutoMigrate loop.
`migrations.Rollback` is manual and exported for an operator who has first
exported integration state; the application never calls it.

## Fail-closed native gate

`DENDRITE_NATIVE_MODE` currently accepts only `unavailable`. `UnavailableGateway`
returns `contracts.UnavailableError{Operation, Reason}` for every operation; the
HTTP layer maps it to `503 native_unavailable`. There is no fallback to empty
slices, zero usage, fake key material or success. Adding a certified adapter is a
separate reviewed change and requires the evidence in
[03-native-api-matrix.md](reviews/03-native-api-matrix.md).

Policy writes are applied natively **before** the local CAS. If the native call
fails, neither the local projection nor the effective policy changes. This avoids
a local state that claims an enforcement that does not exist.

## Module wiring and enablement

`main.go` loads host config, runs the module migration when entry or management
is enabled, constructs `dendrite.New(dendrite.Dependencies{...})`, and calls
`RegisterRoutes(base, middleware.AuthHandler())` once on the existing
`/api/v1` group. `EntryEnabled` mounts only `/access` and `/profile`;
`ManagementEnabled` mounts only the read-only management projections. Mutation
and reveal routes are registered only when a certified composition explicitly
enables them, which the unavailable build does not. Enabling management alone
never mounts entry. `DENDRITE_MANAGEMENT_ENABLED` is independent from
`EXTERNAL_AUTH_ENABLED`. Disabled mode registers no route and constructs no
handler. Invalid enabled configuration (bad bool/mode/timeout, missing DB or
principal translation) fails startup rather than silently degrading.

## Explicitly out of scope

No Organization/member/role management, no multiple projects per customer, no
project create/delete, no custom roles, no billing engine, no new inference proxy,
no AxonHub patch and no customer-controlled native account. Approved exclusions
are recorded in the business checklist.
