# Independent verification ledger

Linux amd64, Node v24.22.3. Feature SHA 1e63cfb4083e4f4c78c10bcf99f2a657945c68e6. Baseline SHA 9264b39bac1463ad3936b73c59e92811c97f5d52. The regen worktree is a detached copy of the feature. All server fixtures used disposable data.

## Verification commands

| Checkout / directory | Command | Exit | Observed result |
|---|---|---:|---|
| axonhub | `go version` | 1 | Go: Unknown option: version |
| axonhub | `go test ./...` | 1 | Go: Unknown option: test |
| axonhub | `go test -race ./internal/server/api ./internal/server/biz` | 1 | Go: Unknown option: test |
| axonhub | `go vet ./...` | 1 | Go: Unknown option: vet |
| axonhub | `go mod verify` | 1 | Go: Unknown option: mod |
| axonhub/frontend | `pnpm install --frozen-lockfile` | 1 | [ERR_PNPM_LOCKFILE_CONFIG_MISMATCH] Cannot proceed with the frozen installation. The current "overrides" configuration doesn't match the value found in the lockfile |
| axonhub/frontend | `node --test "src/**/*.test.mjs"` | 1 | tests 217, pass 174, fail 43 |
| baseline | `go version` | 1 | Go: Unknown option: version |
| baseline | `go test ./...` | 1 | Go: Unknown option: test |
| baseline | `go test -race ./internal/server/api ./internal/server/biz` | 1 | Go: Unknown option: test |
| baseline | `go vet ./...` | 1 | Go: Unknown option: vet |
| baseline | `go mod verify` | 1 | Go: Unknown option: mod |
| baseline/frontend | `pnpm install --frozen-lockfile` | 1 | [ERR_PNPM_LOCKFILE_CONFIG_MISMATCH] Cannot proceed with the frozen installation. The current "overrides" configuration doesn't match the value found in the lockfile |
| baseline/frontend | `node --test "src/**/*.test.mjs"` | 1 | tests 214, pass 171, fail 43 |
| axonhub | `git diff --check upstream/unstable...HEAD` | 2 | axonhub-external-auth-v1-handoff/REVIEW.md:61: new blank line at EOF. |
| axonhub | `git merge-tree --write-tree HEAD upstream/unstable` | 0 | 3118f7f8dfe5d2061c79ebed7136bcd2ff4b6599 |
| axonhub/frontend | `node --test src/features/auth/data/external-callback.test.mjs` | 0 | tests 3, pass 3, fail 0 |
| axonhub | `node --check internal/server/api/external_auth_callback.js` | 0 | No diagnostic output. |
| axonhub | `go test ./internal/server/api ./internal/server/biz ./conf -run External|OIDC|JWT|Authenticate` | unknown | Interrupted before a final result was recorded. |
| axonhub | `go vet -p 2 -tags=nomsgpack ./internal/server/externalauth ./internal/server/api ./internal/server/biz` | 1 | internal/server/api/stream_lifecycle_test.go:179:5: the cancel function is not used on all paths (possible context leak) · internal/server/api/stream_lifecycle_test.go:232:3: this return statement may be reached without using the cancel var defined on line 179 |
| baseline | `go test ./internal/server/api ./internal/server/biz ./conf -run External|OIDC|JWT|Authenticate` | unknown | Interrupted before a final result was recorded. |
| baseline | `go vet -p 1 -tags=nomsgpack ./internal/server/api` | 1 | internal/server/api/stream_lifecycle_test.go:179:5: the cancel function is not used on all paths (possible context leak) · internal/server/api/stream_lifecycle_test.go:232:3: this return statement may be reached without using the cancel var defined on line 179 |
| axonhub | `python ../browser_smoke.py` | 1 | playwright._impl._errors.TargetClosedError: BrowserType.launch: Target page, context or browser has been closed · [pid=21][err] /usr/bin/chromium: 153: exec: /usr/lib/chromium/chromium: not found ·   - [pid=21][err] /usr/bin/chromium: 153: exec: /usr/lib/chromium/chromium: not found |
| axonhub | `python ../browser_smoke.py` | 0 | Chromium 158.0.8127.0 one POST, prefixed navigation and native session storage passed with hash CSP; backend mocked. |
| baseline/frontend | `pnpm test:unit` | 0 | tests 556, pass 555, fail 0 |
| axonhub/frontend | `pnpm build` | 0 | ✓ built in 8.01s |
| axonhub/frontend | `pnpm install --frozen-lockfile --fetch-retries=0` | 0 | │                                                                              │ · ╰──────────────────────────────────────────────────────────────────────────────╯ · Done in 2m 15s using pnpm v10.34.5 |
| axonhub/frontend | `pnpm lint` | 1 |   99:5  error  Error: Calling setState synchronously within an effect can trigger cascading renders ·   71:7   error    Error: Calling setState synchronously within an effect can trigger cascading renders ·   930:7   error    Error: Calling setState synchronously within an effect can trigger cascading renders ·   68:11  error  Error: Calling setState synchronously within an effect can trigger cascading renders |
| axonhub | `bash -o pipefail -c git diff --name-only upstream/unstable...HEAD -- "*.go" | xargs gofmt -l` | 0 | No diagnostic output. |
| axonhub/frontend | `pnpm exec tsc --noEmit` | 2 | tsconfig.json(5,5): error TS5101: Option 'baseUrl' is deprecated and will stop functioning in TypeScript 7.0. Specify compilerOption '"ignoreDeprecations": "6.0"' to silence this error. |
| axonhub/frontend | `pnpm test:unit` | 0 | tests 563, pass 562, fail 0 |
| regen | `git status --short` | 0 | No diagnostic output. |
| regen | `make generate` | unknown | Interrupted before a final result was recorded. |
| regen | `env GOFLAGS=-p=2 make generate` | 2 | 2026/11/30 05:28:27 running ent codegen: entc/load: github.com/looplj/axonhub/internal/ent: /workspace/scratch/e547af2381c0/tooling/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/pkg/tool/linux_amd64/compile: signal: killed |
| regen | `env GOMAXPROCS=1 GOMEMLIMIT=1400MiB GOFLAGS=-p=1 make generate` | unknown | Interrupted before a final result was recorded. |
| axonhub | `env GOFLAGS=-p=2 make test-backend-all` | 0 | ok  	github.com/looplj/axonhub/cmd/axonhub	0.069s · ok  	github.com/looplj/axonhub/conf	0.132s · ok  	github.com/looplj/axonhub/internal/authz	0.029s · ok  	github.com/looplj/axonhub/internal/authz/identity	0.005s |
| axonhub | `go test -race ./internal/server/externalauth` | 0 | ok  	github.com/looplj/axonhub/internal/server/externalauth	2.316s |
| baseline/frontend | `pnpm lint` | 1 |   99:5  error  Error: Calling setState synchronously within an effect can trigger cascading renders ·   71:7   error    Error: Calling setState synchronously within an effect can trigger cascading renders ·   930:7   error    Error: Calling setState synchronously within an effect can trigger cascading renders ·   68:11  error  Error: Calling setState synchronously within an effect can trigger cascading renders |
| axonhub/frontend | `pnpm exec eslint src/features/auth/data/auth.ts src/features/auth/data/auth.test.mjs src/features/auth/data/external-callback.test.mjs src/features/auth/data/initialization.ts src/features/auth/sign-in/components/user-auth-form.tsx src/lib/api-client.ts src/lib/auth-redirect.ts` | 0 | No diagnostic output. |
| axonhub | `go mod verify` | 0 | all modules verified |
| axonhub | `go test -p 1 -tags=nomsgpack ./internal/server/api -run ^TestExternalAuth -count=1` | 0 | ok  	github.com/looplj/axonhub/internal/server/api	3.196s |
| axonhub | `go vet ./internal/server/externalauth` | 0 | No diagnostic output. |
| axonhub | `go version` | 0 | go version go1.27.4 linux/amd64 |
| axonhub | `go test -p 2 -tags=nomsgpack ./internal/server/api ./internal/server/biz ./conf -run External|OIDC|JWT|Authenticate` | 0 | ok  	github.com/looplj/axonhub/internal/server/api	1.001s · ok  	github.com/looplj/axonhub/internal/server/biz	0.905s · ok  	github.com/looplj/axonhub/conf	0.052s |
| baseline/frontend | `pnpm exec tsc -p tsconfig.app.json --noEmit` | 2 | tsconfig.app.json(19,5): error TS5101: Option 'baseUrl' is deprecated and will stop functioning in TypeScript 7.0. Specify compilerOption '"ignoreDeprecations": "6.0"' to silence this error. |
| axonhub/frontend | `pnpm exec tsc -p tsconfig.app.json --noEmit` | 2 | tsconfig.app.json(19,5): error TS5101: Option 'baseUrl' is deprecated and will stop functioning in TypeScript 7.0. Specify compilerOption '"ignoreDeprecations": "6.0"' to silence this error. |
| baseline/frontend | `pnpm exec tsc -p tsconfig.app.json --noEmit --ignoreDeprecations 6.0` | 2 | src/components/ai-elements/code-block.tsx(4,30): error TS2307: Cannot find module 'hast' or its corresponding type declarations. · src/components/ai-elements/masked-code-block.tsx(4,30): error TS2307: Cannot find module 'hast' or its corresponding type declarations. · src/components/ai-elements/prompt-input.tsx(925,36): error TS6133: 'event' is declared but its value is never read. · src/components/ai-elements/reasoning.tsx(147,6): error TS2322: Type '{ children: ReactNode & string; forceMount?: |
| axonhub/frontend | `pnpm exec tsc -p tsconfig.app.json --noEmit --ignoreDeprecations 6.0` | 2 | src/components/ai-elements/code-block.tsx(4,30): error TS2307: Cannot find module 'hast' or its corresponding type declarations. · src/components/ai-elements/masked-code-block.tsx(4,30): error TS2307: Cannot find module 'hast' or its corresponding type declarations. · src/components/ai-elements/prompt-input.tsx(925,36): error TS6133: 'event' is declared but its value is never read. · src/components/ai-elements/reasoning.tsx(147,6): error TS2322: Type '{ children: ReactNode & string; forceMount?: |

The initial executable named go was unrelated to the Go compiler. Its “Unknown option” messages on both refs are environment failures. The official Go 1.27.4 Linux SDK was subsequently fetched from the Go module proxy, and the adapter passed with the race detector. The initial pnpm 11 lockfile check also used the wrong package-manager version; pnpm 10.34.5 was installed separately. The first frontend-wide runs lacked dependencies on both refs. Those numbers describe that initial environment only.

The browser smoke used an isolated Chromium instance, the actual callback script and page template with a hash-based CSP, a local HTTPS origin intercepted by the test and a stubbed POST response. It checked exactly one submission, stored native JWT and navigation under /tools. It does not exercise a live IdP or replace a full application E2E test.

## Git verification

Both remotes were read using git clone/fetch. git rev-parse HEAD origin/unstable upstream/unstable, git merge-base HEAD upstream/unstable, git rev-list --left-right --count HEAD...upstream/unstable, git diff --name-status upstream/unstable...HEAD and git diff --shortstat upstream/unstable...HEAD succeeded. UPSTREAM-COMPATIBILITY.md records the outputs. git diff --check exited 2 for the trailing blank line in handoff/REVIEW.md. The full path is axonhub-external-auth-v1-handoff/REVIEW.md:61.

## Verification limits

No independent confirmation of production provider token durability, a real deployment restore, complete cross-engine migration compatibility, or all release workflows. The adapter race suite only covers its package. A file containing a test is source evidence, not a passing execution. Any build or generation without a recorded successful exit is unverified. E2E coverage beyond the isolated browser check is unverified. A frontend type check against an empty solution tsconfig alone does not validate the referenced projects. See per-command results above.

## Release evidence at a glance

| Verification | Feature result | Baseline or limitation |
|---|---|---|
| Production frontend build | Passed using pinned pnpm 10.34.5 | Vite emitted non-fatal dependency/configuration warnings. |
| Node frontend unit suite | 562 passed, zero failed, one skipped | Upstream: 555 passed, zero failed, one skipped. The skipped test is a DST clock case. |
| Browser callback | Three VM tests passed. Chromium 158 passed a prefixed callback using a stub exchange | No production service or user session involved. |
| Go adapter | Race detector passed; vet passed | Scope limited to internal/server/externalauth. |
| Go modules and formatting | go mod verify passed; gofmt reported no changed Go file needing formatting | The feature diff still has the handoff Markdown whitespace issue. |
| Default TypeScript project check | TS5101 at tsconfig.app.json:19 | Same error on the official upstream checkout, using the identical dependency tree. |
| ESLint full tree | ✖ 510 problems (336 errors, 174 warnings) | Baseline: ✖ 510 problems (336 errors, 174 warnings) |
| TypeScript with deprecation diagnostic suppressed for investigation | 187 diagnostics | Baseline 187. File/code/message multiset equal ignoring line/column: True. |
| Go vet / API test files | Existing cancel-path diagnostic in stream_lifecycle_test.go:179,232 | Same two diagnostics on official upstream. |
| ESLint changed frontend code only | Exit 0 | See command ledger. |
| SQLite-backed API, business and configuration tests | Exit 0 | ok  	github.com/looplj/axonhub/internal/server/api	1.001s / ok  	github.com/looplj/axonhub/internal/server/biz	0.905s / ok  	github.com/looplj/axonhub/conf	0.052s |
| PostgreSQL integration | Exit 0 | ok  	github.com/looplj/axonhub/internal/server/api	3.196s |
| Clean generation | Exit 2 | generate.go:5: running "go": exit status 1 / make: *** [Makefile:12: generate] Error 1 |
| Generated worktree status | Exit 0 | No output. |
| Repository backend test target | Exit 0 | ok  	github.com/looplj/axonhub/llm/transformer/shared	0.006s / ok  	github.com/looplj/axonhub/llm/transformer/typesafe	0.006s / ok  	github.com/looplj/axonhub/llm/transformer/xai	0.007s / ok  	github.com/looplj/axonhub/llm/transformer/xai/subscription	0.007s / ok  	github.com/looplj/axonhub/llm/transformer/zai	0.014s / ok  	github.com/looplj/axonhub/llm/transformer/zenmux	0.008s / ok  	github.com/looplj/axonhub/cmd/axonhub-desktop	1.205s / ok  	github.com/looplj/axonhub/cmd/axonhub-desktop/locales	0.006s |

The interrupted first backend, baseline and generator attempts have unknown exit codes. The subsequent scoped runs are listed separately. MySQL and TiDB were not exercised. No deployed proxy, multi-node failover or restore was tested.

**Export cutoff.** Investigation stopped on request. No further tests are scheduled. The first generation attempt with the restored SDK ended when the compiler was killed. A clean generated-output comparison was not certified by the cutoff. The PostgreSQL run used a disposable PostgreSQL 19.0 primary on loopback. The security finding is established by the source decision path and was not separately reproduced as a working bypass.
