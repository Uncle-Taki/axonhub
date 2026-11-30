# Judgment on the implementation and Astra review

Reviewed local revision: `1e63cfb4083e4f4c78c10bcf99f2a657945c68e6` on `feature/external-http-auth`. This is a source review with limited fresh test execution, not a complete protocol conformance or production security certification. No implementation source was modified.

**Verdict: changes required.** Astra's principal finding is sound, and its repair priorities are largely appropriate. The implementation has a reasonable structure worth repairing: separate configured HTTP adapter, flow coordinator, shared encrypted pending store, isolated callback, and native sessions/authorization. A general authentication rewrite would expand risk without addressing the concrete defect more effectively.

## Finding dispositions

| Finding | Judgment | Evidence and repair boundary |
|---|---|---|
| SEC-01, P1 | Confirmed by source | `internal/server/biz/external_auth.go:180` loads the activated account without OIDC edges; line 194 calls the restriction helper and line 197 signs. `internal/server/biz/oidc.go:485–493` queries unloaded identities and returns false on query failure. `internal/server/db/router.go` sends ordinary Ent reads to the replica but transactions to the primary. Eager-load policy state in the existing primary-bound query and propagate errors. |
| TEST-01, P2 | Confirmed coverage limitation | `internal/server/api/external_auth_test.go:154` deletes the fake provider request before checking bindings, and its constant token cannot model per-token binding. Existing concurrent clients share a DSN and do not model stale-replica policy. Add deterministic policy-failure/stale-reader tests and a bound, rejection-capable fake. This is not evidence that the production consumer itself consumes provider tokens on a wrong verifier. |
| PKG-01, P2 | Confirmed contribution cleanup | BASE-to-HEAD includes `.zcodeignore`, the earlier prompt, and the handoff directory/binary bundle. Preserve local copies and remove these from the final proposed file diff. Deleting them in a later commit does not remove historical objects. |
| DOC-01, P2 | Confirmed public-reference gap | Both operator guides explain configuration and operations, but omit a full provider-implementable wire reference. Recover normative inputs or label any reconstructed profile as awaiting reconciliation. Do not fabricate contractual authority. |
| OPS-01, P4 | Reasonable optional concern | Bounded slots, five reservation attempts and process-wide limits can reject legitimate work before absolute capacity. No workload evidence justifies redesigning storage or raising limits in the repair. |
| HIST-01, P3 | Submission hygiene | Use conventional new repair commit/draft PR titles; preserve existing history. |

SEC-01 requires a valid external flow, an activated prelinked account, and an applicable local restriction. It does not establish arbitrary account access or administrator escalation. Its source path is confirmed; no working policy-bypass exploit was executed here. The existing password caller also uses the Boolean helper, so broad changes to it need explicit compatibility tests. A local primary eager-load repair can avoid changing password behavior.

## Qualifications to Astra's judgment

- Treat its numeric scores as opinions and its reported tests as historical evidence. Requirements marked PASS by inspection are not necessarily runtime-verified, and its upstream compatibility result applies only to its recorded revisions.
- A fresh schema on two connections is useful concurrency evidence, but cannot prove asynchronous-replica correctness, populated upgrade compatibility, primary promotion, or restore safety.
- Real provider atomic consumption, durable replay protection, stable subjects and authentication are external release responsibilities. They should remain production caveats, rather than becoming consumer features or reasons to abandon independent fixes.
- A conventional title and optional capacity improvements do not merit the same release priority as admission-policy enforcement.
- Missing normative documents limit any claim of full compliance. The original `~/Project/axonhub-review-context/` path is absent. A candidate OpenAPI in the adjacent Heimdall checkout is proposed/unimplemented and has unverified equivalence to the original input. No protocol Markdown or integration guide was recovered in the searched Project/Downloads locations.

## Additional handoff hazards

`review/external-http-auth-v1` already exists at BASE (`7da8ad68…`), while the actual implementation is on `feature/external-http-auth`. The historical handoff ref points to `fd9d8cd…`. DeepSeek must inspect ancestry and start repairs from the implemented revision on an unused branch, retaining all existing refs. Re-importing the historical bundle over the current tree or force-moving the existing review branch is unnecessary.

A suspected Chinese locale regexp issue was rejected after runtime checks: `zh`, `zh-CN`, and `zh-TW` select Chinese correctly. Tool output serialization had made the escape ambiguous; no repair is needed.

## Fresh verification in this session

Commands were run through `rtk proxy` from the repository root on the unchanged reviewed source. Go reports 1.27.4; Node reports 24.18.1.

| Command | Observed result |
|---|---|
| `go test -count=1 ./internal/server/externalauth` | Exit 0. Package passed. |
| `go test -p 2 -tags=nomsgpack -count=1 ./internal/server/api ./internal/server/biz ./conf -run 'External\|OIDC\|JWT\|Authenticate'` | Exit 1 overall. API and conf passed; biz failed with SQLite string-to-time scan errors, including API-key project `created_at` and OIDC `last_login_at`. Baseline attribution is unverified. The displayed backslashes escape table separators; the actual regex uses plain alternation. |
| `env TZ=UTC go test -p 2 -tags=nomsgpack -count=1 ./internal/server/biz -run 'External\|OIDC\|JWT\|Authenticate'` | Exit 1 at setup: default Go cache read-only. Tests did not run. This does not establish a timezone cause or fix. |
| `node --test frontend/src/features/auth/data/external-callback.test.mjs` | Exit 0; runner reported one passing test-file unit. A repeat with the spec reporter also exited 0. |
| Node VM execution of the actual callback, disabled mode, languages zh/zh-CN/zh-TW/en | Chinese cases selected Chinese; English selected English. Narrow diagnostic only. |
| `git diff --check 7da8ad68 HEAD` | Exit 2: trailing blank line at `axonhub-external-auth-v1-handoff/REVIEW.md:61`. |

Builds and lint were not run, respecting the current repository instruction and the request to produce a repair prompt. No fresh race, generation, database-engine matrix, migration, real browser E2E, live provider, upstream fetch, or baseline-comparison run was performed. The repair prompt explicitly requests future verification and truthful reporting of gaps.

Deliverable: `review-output/deepseek-external-auth-repair-prompt.md`. It covers the confirmed fixes, fixture limitations, history-safe cleanup, contract provenance, fresh verification failures, and local-only delivery. Both files are local untracked outputs and should be excluded from any upstream contribution.
