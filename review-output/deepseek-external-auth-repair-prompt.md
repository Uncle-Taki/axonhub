# Repair AxonHub external HTTP authentication v1

You are repairing an existing implementation after independent review. Act as a senior Go engineer and authentication security reviewer. Inspect evidence, fix confirmed defects, add meaningful regression tests, and produce a local implementation ready for human review. Do the actual work; do not stop at a plan or another audit report.

## 1. Scope and operating constraints

Work in `/home/mehdi/Project/tartarus/axonhub` or an isolated local worktree derived from its implemented revision. The feature is **external HTTP dashboard authentication**, not a replacement for AxonHub's general authentication system. Preserve native password login, OIDC, native JWT issuance and lifetime, API keys, local RBAC, and project isolation.

No push, PR creation, remote write, merge into another branch, force push, deployment, production changes, or live identity-provider requests. Read-only remote inspection/fetch is allowed when needed. Local repair commits are allowed. Do not rewrite existing commits. Never reset, clean, stash, delete, or overwrite unrelated user work. Do not restart the managed development server. Use disposable local databases and synthetic credentials only. Do not modify the neighboring identity-provider repository.

Read `AGENTS.md`, `/home/mehdi/.codex/RTK.md`, applicable nested instructions, and the relevant `.agents/rules/` files. Prefix shell commands with `rtk` as instructed locally. Read `.agents/local/project-context.md` if present before branch/local deployment work, and keep its contents private. Follow source-header rules for new Go/TS/TSX files. Inspect actual locale paths rather than assuming the global examples match this checkout.

This task explicitly requests the verification commands in section 8, including the listed lint and build commands; this is the limited authorization to run those checks despite the repository's default restriction. It does not authorize deployment or restarting an existing server. Run resource-intensive checks sequentially and use bounded parallelism. Do not introduce unrelated fixes just to make a baseline command green.

## 2. Establish the correct starting revision before editing

Observed at preparation; independently verify:

- Current implemented branch: `feature/external-http-auth`.
- Reviewed implementation: `1e63cfb4083e4f4c78c10bcf99f2a657945c68e6` (`external http auth`).
- Feature base: `7da8ad68c4aab38b4c7d0bf68b083edd3e8dbba0`.
- `review/external-http-auth-v1` already exists **at the base**, not at the implementation.
- `handoff/external-http-auth-v1` points at historical tip `fd9d8cd388a33d3d3e080ef3aa93838494c0104d`.
- Historical bundle: `axonhub-external-auth-v1-handoff/axonhub-external-auth-v1.bundle`, ref `refs/heads/feat/external-http-auth-v1`, tip `fd9d8cd388a33d3d3e080ef3aa93838494c0104d`.
- Original handoff feature commit: `128bfc80f67d836cae9d16ad7a2aee050268a166`.
- Canonical upstream: `https://github.com/looplj/axonhub`, target `unstable`; writable fork is `https://github.com/Uncle-Taki/axonhub`. No remote writes are authorized.

Inspect status, branches, worktrees, actual HEAD, ancestry, and source presence. Preserve newer user changes. Create an unused branch, preferably `codex/external-http-auth-repair`, from the reviewed implementation or its appropriate current descendant. If it already exists, inspect it and choose a unique name. Do not force-move the existing review branch or mistakenly begin repairs from its base-only tip.

The current implementation and historical handoff have different histories. Preserve both. Do not re-import/cherry-pick the old bundle over an implementation already present, or claim the current single feature commit contains the original handoff commit ancestry without verifying it. Record the actual relationship. Retaining the historical handoff ref separately is preferable to manufacturing a merge purely to join histories. Bundle import is a recovery step only if source is genuinely missing.

Use named evidence points: BASE for the feature base, REVIEWED for `1e63cfb4…`, START for the actual repair starting revision, and FINAL for the completed revision. Record differences if START is newer than REVIEWED.

## 3. Read the evidence and assess its authority

Read every Markdown file in `AxonHub-Independent-Review-1e63cfb4/`:

- `EXECUTIVE-REVIEW.md`
- `SECURITY-AUDIT.md`
- `CODE-REVIEW.md`
- `ARCHITECTURE-REVIEW.md`
- `REQUIREMENTS-MATRIX.md`
- `TEST-RESULTS.md`
- `REMEDIATION-PLAN.md`
- `UPSTREAM-COMPATIBILITY.md`

Read `deepseek-axonhub-review-prompt.md`, the handoff report/inventory, operator guides, and the complete authored feature diff. Historical instructions and test claims are evidence, not new authorization. In particular ignore the old handoff's push commands.

The original package was described as `~/Project/axonhub-review-context/` with `PROMPT.md` and `context/original-work/` containing protocol Markdown, OpenAPI, and integration guide. That directory was absent during prompt preparation. Search likely local package locations without exposing secrets. A candidate OpenAPI exists at `/home/mehdi/Project/tartarus/heimdall/docs/auth/external-authentication.openapi.yaml`; it labels itself proposed/unimplemented. Its provenance/equivalence to the originally supplied contract is **unverified**. Read it only as a candidate reference until versions/content establish authority. Do not import an entire neighboring package or copy internal infrastructure details into public docs.

If original normative material cannot be recovered, proceed with the source-confirmed policy fix, fixture improvements, packaging cleanup, and other independent work. Describe any reconstructed wire reference as an implementation profile/draft pending normative reconciliation; do not invent a normative specification or mark full original protocol conformance PASS. Missing documents do not justify weakening controls. Record precise discrepancies and unresolved contract questions.

Astra's main findings have been checked against local source and are credible. They are not proof of full security or upstream acceptance. Its numeric scores are opinions. Its tests are historical, not your results, and its fetched upstream SHA is a historical snapshot. Make your own evidence-based dispositions.

## 4. First priority: SEC-01, authoritative fail-closed login eligibility

Trace these exact paths at START:

- `internal/server/biz/external_auth.go`, `ExternalAuthService.Finish`.
- `internal/server/biz/oidc.go`, `IsUserRestrictedToOIDC`.
- `internal/server/db/router.go`, ordinary query versus transaction routing.
- `internal/server/biz/auth.go`, native JWT signing and existing password behavior.
- Ent OIDC identity privacy, edges, soft deletion, and transaction query behavior.

At REVIEWED, Finish reads an activated user from a primary-bound transaction without `WithOidcIdentities()`. After that read transaction ends, it invokes a Boolean-only OIDC restriction helper. For unloaded edges the helper queries again; lookup failure logs an error and returns false. That permits the external route to sign a native session when local policy could not be evaluated. The fallback query can also use an asynchronous replica and miss a primary-side restriction.

Impact requires a valid external flow, a prelinked activated local account, and a relevant OIDC-only restriction. This is an admission-policy bypass, not arbitrary account selection, imported administrator roles, or proof of a practical production exploit. The password placeholder is checked independently. The shared helper's old password behavior predates this feature; be deliberate about any broader changes.

Prefer the smallest sound repair: eagerly load OIDC identities on the same primary-bound user query, inside the same existing host operation/read transaction. An eager-load error must propagate and yield the generic unavailable response; a successfully evaluated restriction yields generic denial. Ensure the policy evaluator consumes successfully loaded state and cannot silently fall back to a replica. Explicitly distinguish a loaded empty edge from an unloaded edge.

An explicit `(decision, error)` policy API is acceptable if demonstrably needed, but avoid a broad auth-service rewrite. If changing a shared helper/caller, inventory all callers and preserve or intentionally test password/OIDC compatibility. Do not disguise infrastructure failure as a known unrestricted result. Do not add dependency nil checks contrary to the biz-service rules; FX-provided dependencies are required unless a real optional contract exists.

Preserve exact issuer/subject prelinks, account-created timestamp checks, activation checks, native session signing, expiry limits, and claim-before-redemption ordering. Do not add JIT accounts, email linking, role imports, custom JWTs, a linking UI, or new identity tables.

### Required regression evidence

Add deterministic tests that fail on the unrepaired implementation and pass after repair:

1. Fail the OIDC identity/policy read after external redemption while allowing user/transaction lookup. Expect generic unavailable, no JWT in any response, and no invocation of native signing.
2. Use genuinely separate primary and stale-reader state, or a routing-driver fixture that differentiates those sources. A restricted link visible only on the primary must deny the external login. Existing fixture variables called `primary` and `replica` open the same DSN and do not establish replication lag.
3. An eagerly loaded empty edge permits an otherwise eligible prelinked user without a second fallback lookup. An eagerly loaded restricted edge denies it.
4. Retain placeholder-only denial, linked-provider-only denial with a usable password, disabled/deleted/recreated account denial, unrestricted success, and password/OIDC regressions.

Use existing Ent driver/interceptor/test seams where possible. For the zero-signing assertion use a narrow test seam or observable existing signing dependency; explain what it proves. Do not create a new application-wide abstraction merely to mock one method. A response without a token alone does not prove signing was never attempted. Assert cleanup/replay outcomes for the consumed local flow and no automatic redemption retry after policy failure.

## 5. Second priority: TEST-01, realistic binding and fault tests

The API fixture in `internal/server/api/external_auth_test.go` currently accepts one constant redirect token and deletes the pending request before asserting verifier/audience equality. Assertions can fail the test, but the fake is not a rejection-capable protocol model and does not prove per-token binding or non-consumption on mismatch.

Repair the fixture without implementing a production provider:

- Generate distinct synthetic opaque tokens per flow; keep a record binding token, request ID, audience/authenticated client, exact callback, S256 challenge, expiry, identity, and consumption state.
- Check service authentication and all bindings before consumption. Invalid credentials receive the contract's client-auth error; invalid token/binding/account cases receive its generic token error without identity disclosure.
- Synchronize checks and consumption so exactly one valid concurrent redemption succeeds. Wrong verifier, audience, request ID, callback, or token must not consume a valid token.
- Test wrong binding followed by a valid direct fixture redemption. Separately test that the **consumer** abandons its own locally claimed flow after any attempted redemption failure. Provider token non-consumption does not authorize the consumer to retry a spent local flow.
- Test swapping token A into flow B, expiry, same subject across distinct issuers, two simultaneous valid callbacks, replay, and response loss after provider consumption.
- Track requests, successful consumptions, and local session creation separately. Do not equate HTTP attempts with successful redemption.
- Avoid parallel tests mutating `http.DefaultTransport` or shared environment unsafely; use existing injection patterns or serialize such fixtures.

Add meaningful consumer fault coverage for primary read failure, local conditional-delete/affected-row ambiguity, and signing failure. Once a claim result is uncertain, no provider call may follow. After a lost provider reply there must be no retry and a fresh login must be required. Keep normal concurrency tests against independent DB clients. Add a populated BASE-to-feature migration check with auth disabled, verifying existing data and password/OIDC behavior are preserved. Run supported disposable engines as feasible and report unavailable ones honestly.

These tests establish consumer behavior against a faithful local fixture. They do not certify a real provider's durable single-use, restore/failover behavior, human authentication, or subject non-reassignment.

## 6. Public contribution cleanup and documentation

### PKG-01

Remove from the **final proposed upstream file diff**:

- `.zcodeignore`
- `deepseek-axonhub-review-prompt.md`
- all tracked `axonhub-external-auth-v1-handoff/` files, including the binary bundle.

Before removing tracked artifacts from the repair tree, preserve their exact bytes in a local private archive outside the contribution worktree, or otherwise retain accessible original refs. Do not delete the supplied untracked Astra report directory or this repair prompt. Keep new review outputs out of commits/public patches. Stage explicitly selected files; never use indiscriminate `git add .`.

A repair commit deleting artifacts cleans the final BASE-to-FINAL tree diff; the artifacts remain reachable in old commits. Report that distinction. Do not claim a history-level secret purge, rewrite historical commits, or include old handoff objects in an artifact advertised as sanitized for publication. Any later history-sanitized submission requires a separate human decision.

### DOC-01

Provide a provider-neutral, versioned public wire reference, ideally protocol Markdown plus OpenAPI, when normative provenance permits. Keep English and Chinese operator guides synchronized and link the reference from both. Cover:

- Create and redeem endpoints, mandatory request/response fields, exact status/error/header contracts, 8192-byte bounds, duplicate keys, types/null handling, and additive response members.
- Canonical unpadded base64url values, independent state/verifier, ASCII S256 calculation, request lifetime and provider-token lifetime, exact callback and login-origin/path checks.
- Issuer/subject stability, case sensitivity and non-reassignment; mutable profile fields carry no identity-linking or authorization authority.
- Browser fragment fields, immediate scrubbing, secure cookie binding, same-origin POST, CSP/no-store/no-referrer, native session handoff, base-path deployments, disabled callback behavior.
- Primary-bound policy evaluation and unavailable-versus-denied behavior, durable shared claims, and no retries after ambiguous outcomes.
- Concrete provider/operator responsibilities for durable single-use, restore/key rotation, proxy POST retry exclusion, and local sessions surviving provider logout/link removal.

Explain the intended interoperability case without inventing evidence that the actual provider cannot use OIDC. State that existing OIDC is preferable when available and this private HTTP profile is distinct from OAuth/OIDC/RFC 8693. Do not add provider-specific product names, private addresses, task reports, or internal prompts to public docs.

Use RFC 3339 timestamp precision correctly in prelink examples. Distinguish a migration creating an additive table with the feature disabled from enabling the feature. Keep unresolved normative gaps explicitly labeled. Do not silently promote a candidate proposed provider document to a ratified v1 contract.

## 7. Bound the remaining review

Inspect surrounding call sites for regressions introduced by the repairs. Preserve existing controls for TLS validation, configured origins, no redirects, no HTTP retries, bounded JSON, strict identity types, secret redaction, encrypted verifier storage, expiry, per-flow cookie binding, conditional deletion, cooldowns, return-path allowlists and local RBAC.

OPS-01 is optional capacity work: 4,096 slots, five reservation attempts, and shared per-process rate limits can cause early rejection. Do not redesign storage, change admission limits, add Redis, or build an observability subsystem without demonstrated need. Retain the limitation in operator notes. HIST-01 needs a conventional title for new local repair commits/draft PR, not amendment of old history.

Avoid speculative defects. In particular the callback's `/^zh\b/i` language check was runtime-checked with `zh`, `zh-CN`, and `zh-TW` and works; do not mistake serialized tool-output escaping for a source bug. Additional concrete defects may be fixed within scope when accompanied by evidence and appropriate tests.

## 8. Verification and honest evidence

Inspect actual Go versions, package-manager pin, Makefile, CI, module boundaries, generation, and supported DB fixtures first. Do not change toolchain pins or lockfiles just to accommodate the host. The reviewed checkout pins Go 1.27.4 and pnpm 10.34.5; verify actual files. Keep DSNs and credentials out of logs/reports.

Prompt-preparation spot checks on REVIEWED found: provider adapter tests passed; the filtered API and configuration packages passed; the filtered business package failed with SQLite string-to-`time.Time` scan errors, including `TestAuthService_AuthenticateAPIKey` and `TestOIDCCallbackUserInfo`. These failures have not been compared against BASE and must not be called pre-existing. A diagnostic `TZ=UTC` business-package retry failed during setup because the default Go build cache was read-only; it says nothing about whether UTC fixes the scan failures. Use a permitted writable cache location if necessary and diagnose the actual failure. The callback Node test command exited 0. `git diff --check BASE HEAD` exited 2 on the handoff report's trailing blank line. None of these spot checks substitutes for your repair verification.

Start with new regression tests and relevant feature suites; use `-count=1` for fresh evidence. Then run:

```sh
# Repository root; prefix commands with rtk as required locally.
go test -count=1 ./internal/server/externalauth
go test -p 2 -tags=nomsgpack -count=1 ./internal/server/api ./internal/server/biz ./conf -run 'External|OIDC|JWT|Authenticate'
go test -race -p 2 -tags=nomsgpack -count=1 ./internal/server/externalauth ./internal/server/api ./internal/server/biz -run 'External|OIDC|JWT|Authenticate'
go test -p 2 -tags=nomsgpack -count=1 ./internal/server ./internal/server/middleware
go mod verify
make generate
make test-backend-all
make lint-privacy
make build
```

Choose actual matching new test names; a filter matching zero tests is not verification. Repeat the focused concurrency regression enough to detect instability without substituting repetition for deterministic synchronization. Go commands for `llm/` and `cmd/axonhub-desktop/` run in their own modules; the Makefile broader target already handles that.

Run generation in a disposable clean worktree containing the repaired tracked source, inspect exit status, and compare all tracked output. No schema edit may be certified by hand-editing generated Ent files. A clean status after a failed generator does not prove reproducibility. If generation is killed, record the failure/resource limits, use bounded concurrency for one justified retry, and continue independent checks without declaring it passed.

Run disposable SQLite and PostgreSQL tests, including independent connections and populated upgrades; `AXONHUB_EXTERNAL_AUTH_TEST_POSTGRES` is the existing optional PostgreSQL test input. Never point it at persistent/shared data. MySQL/TiDB compatibility and migrations need evidence when required by repository policy or target deployment. Record each engine/version and untested engine separately. Do not install or start persistent infrastructure merely to tick a box.

From `frontend/`, use the pinned package manager and existing lockfile:

```sh
pnpm install --frozen-lockfile
pnpm test:unit
pnpm exec vitest run --maxWorkers=2
node --test src/features/auth/data/external-callback.test.mjs
pnpm exec tsc -p tsconfig.app.json --noEmit
pnpm lint
```

Run scoped Go lint against BASE and scoped ESLint for changed frontend source using the repository's actual configuration. Record diagnostic failures. Do not treat a root solution TypeScript project with no source files as an application typecheck. Compare failures against BASE using equivalent dependencies/toolchain; compare START too when attribution needs it. Astra's historical 187 TypeScript diagnostics, 510 lint problems, or vet warnings are not a permanent whitelist. Investigate actual differences. Diagnostic suppression is exploratory only and never a substitute for the normal check.

Use a disposable HTTPS browser fixture on alternate ports if available: actual built dashboard, local fake provider, real start/fragment callback, CSP, base path, cookie deletion, native session, and subsequent authenticated access/RBAC. Do not interrupt or restart the user's managed server. A VM test or mocked browser POST proves a narrower property and must be labeled accordingly. Document unavailable browser or dependency environments rather than claiming E2E success.

For every command record working directory, tested revision/dirty source state, exact command, exit status, result and limitations. Record failed, interrupted, skipped, blocked, and zero-test runs distinctly. Keep historical reviewer claims separate from your new runs. No live provider behavior or production continuity is certified by this task.

## 9. Local delivery and acceptance

Produce a concise repair report, findings disposition, requirement matrix, test ledger, and separate full-feature and repair-only inventories. Keep these local/private: use `.agents/summary` if available and writable, otherwise an explicitly excluded local review-output location. Do not commit reports or this prompt. Include a conventional draft PR title/body as local text only.

Include:

- START and FINAL SHAs, local branch, BASE, REVIEWED, historical handoff ref, and the actual history relationship.
- Each review ID: confirmed/fixed, rejected with evidence, deferred, or externally owned; changed source/test paths and remaining risk.
- New regression proof, including results against unrepaired source where feasible, primary/stale-reader coverage and zero-signing assertions.
- Actual checks, failed generation/typecheck/lint/build outcomes, baseline comparisons, untested engines and environmental blockers.
- Missing normative documents and contract provenance; do not claim complete protocol compliance without them.
- Final `git diff --check`, feature inventory and repair inventory, tracked and untracked status, and local archive location for removed handoff artifacts.
- A clear verdict separating READY FOR HUMAN CODE REVIEW, PR verification gaps, and production/provider-readiness gaps. Human review readiness is not upstream approval or production readiness.

Acceptance requires SEC-01 fixed with deterministic regression coverage; a rejection-capable binding fixture; final contribution file cleanup; implementable public documentation or an explicitly unresolved normative blocker; and truthful verification evidence. Preserve all existing implementation history and leave remote repositories untouched. Continue until independent in-scope repairs are complete or a concrete blocker prevents them; unresolved provider-owned evidence must not become an excuse to stop repairing the consumer.
