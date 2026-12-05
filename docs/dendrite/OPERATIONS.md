# Dendrite operations runbook

> **Planning precedence.** For the owner-approved Dendrite inference gateway, use [GATEWAY-PLAN.md](GATEWAY-PLAN.md) and [GATEWAY-PROMPTS.md](GATEWAY-PROMPTS.md). This document records the existing host/module or historical native-management design. The new roadmap specifies proposed changes and their approval gates.

## Configuration

All values are documented with safe placeholders in `.env.example`.

| Variable | Default | Effect |
| --- | --- | --- |
| `DENDRITE_ENTRY_ENABLED` | `false` | Mounts only authenticated access and profile routes and runs the local migration. |
| `DENDRITE_MANAGEMENT_ENABLED` | `false` | Mounts management read routes only and runs the local migration. It does not mount `/access` or `/profile`, entry remains controlled by `DENDRITE_ENTRY_ENABLED`, and mutation/reveal routes stay unmounted until native certification. Independent from `EXTERNAL_AUTH_ENABLED`. Invalid bool fails startup. |
| `DENDRITE_NATIVE_MODE` | `unavailable` | Only `unavailable` is accepted in this build; `certified` and unknown values fail startup. |
| `DENDRITE_NATIVE_TARGET` | empty | Label of the exact upstream release. Empty means unknown and is shown in the unavailable reason. |
| `DENDRITE_REQUEST_TIMEOUT_SECONDS` | `15` | Native request budget for a future certified adapter; accepted range 1–120. |

No secret belongs in these variables. The module reuses the existing database,
Redis, session signing and middleware configuration.

## Enable / disable

1. Keep `DENDRITE_MANAGEMENT_ENABLED=false` for every environment that has no
   certified native target. This is the shipped state and leaves all legacy
   routes unchanged.
2. To enable Phase 1 entry, set `DENDRITE_ENTRY_ENABLED=true`,
   `DENDRITE_MANAGEMENT_ENABLED=false` and `DENDRITE_NATIVE_MODE=unavailable`.
   Only `/access` and `/profile` are registered behind shared authentication.
   Enabling management alone never mounts those entry routes, so the legacy
   token drain cannot be bypassed by turning on the later-phase flag.
   Management reads may return `503 native_unavailable`; management mutation and
   reveal paths are not mounted at all until the native target is certified.
3. Startup order: config validation → shared DB connect/migration → Dendrite
   `Migrate` (only when enabled) → module construction → route registration.
4. Disabling later removes the routes; it does not drop or alter the table.

## Provisioning a customer project binding

There is no operator API in this phase. A trusted operator assigns one
designated administrator and one native project to each customer. This phase
does not support additional dashboard members. The database enforces one row
per customer and prevents a project from being shared across customers. This is
a privileged change; never take the values from a customer request. Run it in a
transaction and verify the row afterwards.

```sql
BEGIN;
INSERT INTO dendrite_customer_project_access (
  principal_id, customer_id, project_ref, role, status,
  granted_channels, enabled_channels, granted_models, enabled_models,
  revision, desired_policy_revision, applied_policy_revision
) VALUES (
  :principal_uuid, :customer_uuid, :native_project_ref, 'customer_admin', 'active',
  '[]', '[]', '[]', '[]',
  0, 0, 0
);
COMMIT;
```

- `principal_id` must be the existing Heimdall user UUID that will authenticate.
- `project_ref` must be the exact AxonHub project identifier; the app never
  resolves it from a name supplied by the caller. Unique constraints reject
  assigning the same customer a second project or sharing one project between
  customers.
- Empty arrays are explicit deny-all. To grant resources, the operator sets
  `granted_*` to the platform-approved subset; the customer narrows it later.
- One row per principal, one designated principal per customer, and one
  customer per project are database invariants. A second insert or a conflicting
  project assignment fails. Changing `project_ref` or the grant is an operator
  CAS update that increments `revision`.
- Verify:
  ```sql
  SELECT principal_id, customer_id, project_ref, role, status,
         revision, desired_policy_revision, applied_policy_revision
  FROM dendrite_customer_project_access
  WHERE principal_id = :principal_uuid;
  ```

Do not provision by email match; do not auto-link accounts. A revoked customer is
`status='revoked'` (the aggregate then rejects every mutation and every request
returns 403).

## Rollback

1. Disable the module and redeploy. Legacy routes are untouched.
2. If the table must be removed, first export the rows required for support and
   audit. Then run the exported `migrations.Rollback` statements manually:
   ```sql
   DROP INDEX IF EXISTS dendrite_access_project_ref_uidx;
   DROP INDEX IF EXISTS dendrite_access_customer_id_uidx;
   DROP TABLE IF EXISTS dendrite_customer_project_access;
   ```
3. Never modify the shared `users` table or AxonHub tables as part of a Dendrite
   rollback.

## Failure behaviour and diagnostics

| Symptom | Meaning | Action |
| --- | --- | --- |
| `503 native_unavailable` | The native target is uncertified. | Expected. Do not interpret as empty data; keep management disabled for customers until a certified adapter lands. |
| `403 forbidden` | No active assignment for the authenticated principal. | Check the row, status and role. Do not add a caller-supplied project id. |
| `409 conflict` during policy change | A concurrent writer changed `revision` first. | Re-read policy and retry the customer action; do not blind-overwrite. |
| `409 conflict` on reveal/status | The key is archived. | Expected; archived history is retained and the key is terminal. |
| Startup fails with `DENDRITE_NATIVE_MODE=certified is not available` | Someone requested an uncertified mode. | Restore `unavailable`; certification is a code change with evidence, not a flag. |
| Startup fails with Dendrite migration error | The local table could not be created. | Fix DB permissions/connectivity; do not skip the migration while enabled. |

Logs must not contain API key secrets, session tokens, provider credentials or
full request bodies for reveal. The reveal handler returns `no-store`,
`no-cache` and `nosniff`; reverse proxies must not cache it.

## Certification checklist for a future native adapter

Do not enable customer traffic until all of the following are recorded in
`03-native-api-matrix.md` and a disposable environment:

1. Exact unmodified AxonHub tag/commit, configuration and credential model.
2. Per-operation supported/denied behaviour, including error shapes and scopes.
3. F08 project-wide channel enforcement for every applicable key, deny-all safe,
   cross-customer isolation, and no global mutation.
4. F10 model enforcement for all existing/new project and personal keys, deny-all
   safe, including alternate routes/profiles.
5. F12 genuine personal owner semantics and policy inheritance; no disguised
   project key and no service-account impersonation.
6. F14 repeated reveal to the authorized project admin/personal owner, masked
   lists, no cross-tenant disclosure, audit/no-store behaviour.
7. Real disposable PostgreSQL/Redis tests, race checks, rollback and startup
   failure tests.
