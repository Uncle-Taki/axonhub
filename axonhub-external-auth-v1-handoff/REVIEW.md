# AxonHub external HTTP authentication v1

| Item | Value |
| --- | --- |
| Upstream | https://github.com/looplj/axonhub |
| Verified fork | https://github.com/Uncle-Taki/axonhub |
| Base | `7da8ad68c4aab38b4c7d0bf68b083edd3e8dbba0` |
| Local branch | `feat/external-http-auth-v1` |
| Feature commit | `128bfc80f67d836cae9d16ad7a2aee050268a166` |
| Branch tip | `fd9d8cd388a33d3d3e080ef3aa93838494c0104d` |

The upstream `unstable` ref still matched the base at delivery. GitHub read operations verified the fork and parent. CLI pushes failed because authenticated writes were unavailable, and the GitHub connector did not recover after reconnection. The remote feature branch was absent. No pull request, merge, deployment, or upstream push occurred.

## Import and push

Download and extract this archive. Run from an authenticated checkout of the fork, with `origin` pointing to `Uncle-Taki/axonhub`.

```sh
git fetch /absolute/path/axonhub-external-auth-v1.bundle \
  refs/heads/feat/external-http-auth-v1:refs/heads/feat/external-http-auth-v1
git push -u origin feat/external-http-auth-v1
git ls-remote --heads origin refs/heads/feat/external-http-auth-v1
```

The remote ref should show `fd9d8cd388a33d3d3e080ef3aa93838494c0104d`.

## Architecture and operation

- External authentication is disabled by default. Operators pin HTTPS issuer, provider API origin, login origin/path, client audience, and exact callback. Service credentials and the independent transaction key come from backend environment references.
- `POST /oauth/external/start` accepts a provider ID and an optional approved return path. The backend creates independent state and verifier values, computes S256, and binds the transaction to a secure browser cookie. A standalone callback removes the fragment and posts the three allowed fields to the same origin.
- A shared SQL primary stores encrypted pending transactions. A committed conditional delete enforces single-use claims before redemption. The table also stores provider cooldowns. Store uncertainty requires disabling external login and rotating the transaction key across replicas before resuming.
- The pinned issuer and exact subject select an operator-prelinked local account. Links confirm the numeric ID and immutable creation timestamp. Provider email, name, and any additional claims carry no local authority. The account must be activated. Native sessions and RBAC govern access after authentication.
- See `config.example.yml` and `docs/en/guides/external-authentication.md` for runnable configuration examples, exact callback registration, the prelink workflow, and rollback. The Chinese guide is at `docs/zh/guides/external-authentication.md`.
- Rollback disables the start and exchange endpoints. The disabled callback still serves an isolated fragment-clearing page for a return already in flight. Password and OIDC remain governed by their own settings. Removing a provider link or signing out at the provider does not revoke an already-issued dashboard session.

## Draft pull request

**Title** Add provider-agnostic external HTTP authentication for dashboard sign-in

**Body**

Add opt-in external HTTP authentication v1 for prelinked dashboard accounts. Pin provider endpoints and issuer, bind the login attempt with S256 and a browser cookie, and require an atomic shared-database claim before token redemption. Add an isolated fragment callback and reuse the native session and project authorization.

Verification includes local TLS provider fixtures, SQLite and PostgreSQL concurrency, a Chromium sign-in against the built dashboard, and regression coverage for existing authentication. Real provider single-use and storage-continuity tests are still required before enabling the configuration in production.

## Verification

| Command or fixture | Result |
| --- | --- |
| `make generate`, Go formatting, `git diff --check` | Passed. Ent output is generated and the working tree is clean. |
| `make build` and final `make build-backend` | Passed. |
| `go test ./internal/server/externalauth ./internal/server/api ./internal/server/biz ./internal/server ./internal/server/middleware ./conf` | Passed, including password and OIDC regressions. |
| `AXONHUB_EXTERNAL_AUTH_TEST_POSTGRES=<disposable DSN> go test ./internal/server/api -run '^TestExternalAuth' -count=1` | Passed on local PostgreSQL 17. Two independently connected servers claimed a shared transaction and only one issued a session. SQLite ran in the normal Go suite. |
| Chromium, running the built dashboard behind a disposable HTTPS proxy and a local TLS fake provider | Passed. Checked sign-in UI, callback fragment cleanup, single redemption, cookie deletion, and the native GraphQL session. |
| `make lint-privacy` and `golangci-lint run --new-from-rev=upstream/unstable ./internal/server/externalauth ./internal/server/api ./internal/server/biz ./internal/server ./conf` | Passed. The scoped Go lint run reported zero issues. |
| `TZ=America/New_York node --test 'src/**/*.test.mjs'` from `frontend/` | 559 passed. |
| `vitest run --maxWorkers=2` and ESLint on changed TypeScript files | Passed. |
| `tsc --noEmit --ignoreDeprecations 6.0 -p tsconfig.app.json` | Failed with 187 existing diagnostics. The same command on the upstream base produced identical diagnostics after normalizing line and column positions. |

No live provider was used. Provider-owned atomic redemption, retention across restore/failover, and production compatibility remain open. MySQL and TiDB were not run. Safe operation depends on verified TLS, disabling POST retries at both reverse proxies, the same encryption key and account links across replicas, and a database primary with durable writes.

