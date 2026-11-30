# External HTTP authentication · upstream review

**Overall verdict: CHANGES REQUIRED.** Uncle-Taki/axonhub, feature/external-http-auth, commit 1e63cfb4083e4f4c78c10bcf99f2a657945c68e6. The central release blocker is a local eligibility error. An activated user with an existing external mapping can receive a native dashboard session when the OIDC-only policy lookup fails. Source establishes the decision path. The review did not demonstrate exploitation against an installation.

| Decision | Verdict | Deciding evidence |
|---|---|---|
| Architecture | CHANGES REQUIRED | Sound consumer/provider separation and native sessions; the local restriction read falls outside the primary transaction. |
| Security | CHANGES REQUIRED | SEC-01. The remaining admission controls cannot compensate for an indeterminate policy decision. |
| Protocol compliance | CHANGES REQUIRED | Strong browser and wire controls; enforcing local login policy is part of the consumer contract. |
| Test readiness | CHANGES REQUIRED | Important positive and rejection cases exist. Authoritative policy-read failure coverage and release-equivalent verification are incomplete. |
| Upstream pull request | CHANGES REQUIRED | Security fix, scope cleanup and public protocol reference required; the pinned target integrates textually. |
| Production | NOT READY | Fix policy enforcement, verify the target database and demonstrate the actual provider's token-consumption guarantees. |

## Assessment by dimension

Scores are qualitative judgments on a 0–10 scale at the reviewed commit. A successful callback or a high aggregate score would not waive SEC-01.

| Dimension | Score | Basis and limit |
|---|---:|---|
| Architecture | 7 | Clear HTTP, flow, persistence and UI responsibilities. Eligibility is fragmented across consistency boundaries. |
| Security | 5 | Conservative binding, TLS, secrets and redemption controls; one high-impact policy defect. |
| Correctness | 6 | Most flow states and rejection paths are explicit. An error can yield the wrong login decision. |
| Maintainability | 7 | Small authored service boundary and bilingual guides; custom protocol and storage scheme add ongoing cost. |
| Protocol compliance | 7 | Wire requests, identity fields and callback rules closely follow the supplied documents. The local policy requirement fails. |
| Test coverage and verification | 6 | Adapter, callback and concurrency fixtures exist. Scope and actual execution evidence are distinguished in TEST-RESULTS.md. |
| Backward compatibility | 7 | Reuses native sessions and leaves API-key grants local. Disabled deployments reserve a callback path and can receive an additive table. |
| Upstream suitability | 5 | One cleanly integrable commit, with avoidable handoff artifacts and an undocumented public protocol dependency. |

**Required before submission.** Fix SEC-01 and its regression coverage first. Remove private workflow material, document the v1 contract, and verify the resulting clean revision in CI. Optional capacity work is separate. No production source was patched and no remote action was taken. TEST-RESULTS.md is the authority for actual execution and remaining uncertainties.
