# Dendrite management REST API

> **Planning precedence.** For the owner-approved Dendrite inference gateway, use [GATEWAY-PLAN.md](GATEWAY-PLAN.md) and [GATEWAY-PROMPTS.md](GATEWAY-PROMPTS.md). This document records the existing host/module or historical native-management design. The new roadmap specifies proposed changes and their approval gates.

Base path: `/api/v1/dendrite`. The entry endpoints are mounted when `DENDRITE_ENTRY_ENABLED=true`. The read
management endpoints are separately gated by `DENDRITE_MANAGEMENT_ENABLED`;
leave it false for Phase 1. Mutation and reveal endpoints described below are
contract-defined but are not mounted in the shipped `unavailable` build; they
return 404 until a certified composition explicitly enables them. Mounted
native-dependent reads return 503 while native is unavailable. Existing Heimdall
routes remain unchanged. The group is authenticated by the existing shared
session middleware. Project scope is always resolved from the trusted
Dendrite assignment, never from a request field.

## Common behaviour

- Success responses are JSON DTOs listed below; every DTO is an allowlist.
- Errors use `{"error": "<code>"}` with these statuses:

| Status | Error code | Meaning |
| --- | --- | --- |
| 401 | `unauthenticated` | Missing/invalid shared session, inactive account or untranslatable principal. Also sets `Cache-Control: no-store`. |
| 403 | `forbidden` | No active assignment, revoked assignment, channel/model outside entitlement, or a personal key owned by another principal. |
| 400 | `invalid input` | Malformed pagination, timestamp, id, name, status or policy selection. |
| 404 | `not found` | Native resource not found inside the authorized project. |
| 409 | `conflict` | Revision conflict, or an archived key status/reveal attempt. |
| 503 | `native_unavailable` | The selected native target has no runtime-certified operation. The specific operation is never replaced by an empty or fake result. |

- `kind` is `project` or `personal`. `personal` owner binding is the
  authenticated caller; a project admin cannot read, reveal or mutate another
  principal's personal key. A key detail or usage payload whose embedded ID,
  kind, or personal owner does not match the authorized key is rejected as
  `404 not found`; no foreign key metadata or usage is returned. A key-list page that contains a foreign personal key
  or an unknown kind fails closed with 503 rather than returning a partial page;
  a certified adapter must filter owners and compute the total before pagination.
- Lists never contain secret values. Reveal is a separate POST and returns
  `Cache-Control: no-store`, `Pragma: no-cache` and
  `X-Content-Type-Options: nosniff`.
- Pagination: `page` (default 1), `page_size` (default 20, maximum 100). Larger
  values return 400. Search strings are limited to 200 characters.
- `allowed_ips` accepts at most 100 IPv4/IPv6 addresses or CIDRs, each at most 64
  characters; malformed values return 400 before any native call.
- Daily windows accept RFC3339 or `YYYY-MM-DD`; default is the last 30 days,
  maximum 90 days, and a future end is rejected.

## Project and dashboard

| Method | Path | Response |
| --- | --- | --- |
| GET | `/project` | `ref`, `name`, `description`, `status`, `created_at`, `updated_at` |
| GET | `/dashboard` | `total`, `today`, `week`, `month`, `all_time`, `previous_week` usage; `cost_trend`, `cost_trend_available`, `quota_available`, `quota_remaining`, `quota_unit` |
| GET | `/dashboard/daily?start=&end=` | `{"items":[{"day","usage"}]}` |

Usage object: `available`, `requests`, `successes`, `failures`,
`input_tokens`, `output_tokens`, `cached_tokens`, `cost_available`, `cost`,
`currency`. `cost`/`quota_remaining` are omitted when unavailable; they are never
reported as zero. `cost_trend_available=false` means at least one day has no
pricing data.

## Channels and models

| Method | Path | Request / query | Response |
| --- | --- | --- | --- |
| GET | `/channels?page=&page_size=&search=` | — | page of `id`, `name`, `provider`, `status`, `supported_models`, `created_at`, conditional `quota_available`/`quota_remaining`/`quota_unit` |
| PATCH | `/channels/:id/status` | `{"enabled": true\|false}` (required) | policy object |
| GET | `/models?page=&page_size=&search=` | — | page of `id`, `name`, `developer`, `type`, `status`, `capabilities` |
| GET | `/model-policy` | — | policy object |
| PATCH | `/model-policy` | `{"model_ids": []}` (required; empty means deny all) | policy object |

Policy object: `granted_channels`, `enabled_channels`, `granted_models`,
`enabled_models`, `revision`, `desired_policy_revision`,
`applied_policy_revision`, `applied`. `applied` is false for a fresh 0/0
assignment and becomes true only after a positive desired revision is
acknowledged. A selection is validated as a subset of the
platform entitlement; an empty selection is explicit deny-all, never
unrestricted. The native policy is applied before the local CAS write; a native
failure leaves both untouched.

## API keys

| Method | Path | Request / query | Response |
| --- | --- | --- | --- |
| GET | `/api-keys?page=&page_size=&search=&kind=` | `kind` optional `project`/`personal` | page of key objects |
| POST | `/api-keys` | `{"name":"...","kind":"project\|personal"}` (`kind` defaults to `project`) | 201 key object |
| GET | `/api-keys/:id` | — | key object |
| PATCH | `/api-keys/:id` | any of `name`, `ip_restricted`, `allowed_ips` | key object |
| PATCH | `/api-keys/:id/status` | `{"status":"enabled\|disabled\|archived"}` | key object |
| POST | `/api-keys/:id/reveal` | — | `{"id","secret","retrieved_at"}` with no-store headers |
| GET | `/api-keys/:id/usage` | — | `{"key","usage","history","rank","ranked_in"}` |

Key object: `id`, `name`, `kind`, `owner_ref` (personal only), `status`,
`ip_restricted`, `allowed_ips`, `created_at`, `updated_at`. No key object ever
contains the secret. Archived keys are terminal: status change and reveal return
409. Personal keys are invisible and inaccessible to every other principal.

## Profile

| Method | Path | Response |
| --- | --- | --- |
| GET | `/profile` | `user_id`, `name`, `email`, `mobile`, `role`, `access_status`, `last_login`, `last_login_available` |

Identity fields come from the verified shared session and are not editable here
(no duplicate profile implementation). `role`/`access_status` come from the
trusted local assignment. `last_login_available` is currently always `false`;
the field is not inferred from generic update timestamps.

## Example

```bash
curl -sS -X PATCH "$HEIMDALL_BASE/api/v1/dendrite/channels/42/status" \
  -H "Authorization: $SESSION_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"enabled":false}'
```

With the shipped `DENDRITE_NATIVE_MODE=unavailable`, this returns
`503 {"error":"native_unavailable"}` and the local policy is not mutated.

## Phase 1 admission

`GET /api/v1/dendrite/access` authenticates with the raw Heimdall access JWT
in `Authorization` (no `Bearer` prefix). It returns 200 with
`assignment_status` (`active`, `missing`, or `inactive`), `panel_admitted`
and `native_management_available` (always false in this build). It returns
401 for an invalid session or inactive account. It takes no customer or project
identifier and exposes none. This is a local binding, not native verification.
`GET /profile` returns 200 only for an active assignment, 403 otherwise, and
401 for invalid authentication.

Browser clients must be on an allowed origin with `ACTIVE_CORS=true`. The
shared OTP send endpoint uses `OTP_RESEND_COOLDOWN_SECONDS`, default 60 seconds;
`ttl_seconds` is code expiry, not the resend interval. On a 429, read the
exposed `Retry-After` header when present. Other rate limits may extend the wait.
