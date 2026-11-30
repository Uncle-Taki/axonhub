# Proposed v1 compliance at the reviewed commit

The supplied protocol (P), integration guide (G) and OpenAPI contract (O) are the reference. P is the Markdown specification; numbered references below are its original line numbers. PASS denotes compliance of the specifically named control by code inspection or an identified test. The execution ledger separately identifies tests that actually ran. Provider implementation is outside the consumer repository.

| Requirement | Implementation evidence | Test evidence | Status | Finding or limit |
|---|---|---|---|---|
| Trusted settings and disabled defaults (P47) | conf/conf.go:186,411; externalauth/config.go:139 | TestExternalConfiguration; TestExternalAuthConfigAndRedaction | PASS | No secret needed when disabled. |
| Independent configured providers and links | NewRegistry; Registry.Link, config.go:75 | TestExternalAuthSessionsAndIndependentTabs | PASS | A malformed enabled entry aborts registry construction. |
| Start protected from cross-origin browser submission (P72) | api/external_auth.go:101, browserPost | TestExternalAuthRejectsUnboundOrExpiredCallbacks | PASS | Trusted public host and TLS proxy required. |
| 32-byte state/verifier and S256 | biz/external_auth.go:75,95; externalauth/provider.go:117 | Fixture checks digest, method and distinct values | PASS | Random source is crypto/rand. |
| Secure independent browser binding | api/external_auth.go:168; biz/external_auth_store.go:140 | SessionsAndIndependentTabs, RejectsUnboundOrExpiredCallbacks | PASS | Cookie digest checked before deletion. |
| Persist before creation, protect verifier | biz/external_auth_store.go:42,69; biz/external_auth.go:95 | SessionsAndIndependentTabs checks no plaintext state/cookie/request ID | PASS | Shared key and primary required. |
| Create POST, fixed body, status 201, exact return path and 1–300s (P151, O CreateRequest) | Provider.Create, provider.go:117; biz/external_auth.go:95 | TestExternalProviderCreationBoundary | PASS | Final expiry uses start time conservatively. |
| Navigate only to configured HTTPS login host and path | provider.go:117; config.go:98,132 | TestExternalProviderCreationBoundary | PASS | Exact host spelling is conservative. |
| Browser fragment exactly once, immediate cleanup, no token persistence (P72) | api/external_auth_callback.js:16; api/external_auth.go:175 | external-callback.test.mjs, three executed tests | PASS | The stored token is the newly issued local JWT. |
| No-store, no-referrer and restrictive CSP | api/external_auth.go:34,73,175 | TestExternalAuthLocalAccountAndCallbackHeaders | PASS | Service-worker exclusions are operational. |
| Deadline, state, ID, cookie; one local claim | claimExternal, biz/external_auth_store.go:140 | TestExternalAuthReplicaClaimsAndFailureRecovery | PASS | Conditional write checked independently of stale read; deployed database must preserve writes. |
| Parameter and service credential bindings on redemption (P191, O RedeemRequest) | Provider.Redeem, provider.go:142; Finish, biz/external_auth.go:143 | Provider test + request assertions in API fixture | PASS | Original verifier and stored provider selection. |
| Actual provider checks wrong verifier/audience, expiry, account and at-most-once consumption | Remote provider responsibility | Fake provider checks request, cannot certify provider implementation | NOT APPLICABLE | Require separate provider release evidence. |
| TLS, no redirects, bounded JSON, errors, cancellation (P133) | provider.go:37,175,217; externalauth/json.go:28 | TestExternalProviderTransportAndFailures and IdentityValidation | PASS | Admin-defined network origins; local generic errors. |
| Ambiguous reply abandons exchange; cooldown | biz/external_auth.go:143 and externalProviderError; biz/external_auth_store.go:181 | ReplicaClaimsAndFailureRecovery, CooldownExpires | PASS | Proxy retries must also be disabled. |
| Verified issuer, opaque subject, optional claims, additive response fields (P191) | Provider.Redeem; config.go:94; json.go:28 | TestExternalProviderIdentityValidation | PASS | Role-like unknown fields are ignored. |
| No implicit linking by email; no JIT grant (P72,191) | Registry.Link; Finish; user ID + created_at | LocalAccountAndCallbackHeaders; RejectsRecreatedAccount | PASS | Operator prelinking is the chosen permitted policy. |
| Local eligibility and login restrictions | biz/external_auth.go:180,194 and biz/oidc.go:464 | RespectsOIDCOnlyLoginPolicies covers normal denial, no lookup-error assertion | FAIL | SEC-01. |
| Preserve local permissions and native session lifetime | biz/auth.go:105,175; middleware/auth.go:94,196 | SessionsAndIndependentTabs checks own/other project scopes | PARTIAL | Native claims and scope checks reused; admission policy fails SEC-01. |
| Multiple tabs, expiration and bounded local storage (G) | reserveExternal; api/external_auth.go:131; cookie per state | SessionsAndIndependentTabs, RejectsUnboundOrExpiredCallbacks | PASS | Eight presented cookies, 4,096 slots. Concurrent first starts can exceed per-browser count temporarily. |
| Restore, uncertain storage continuity, rotations (P240/G) | Fingerprint, AEAD; docs/en/guides/external-authentication.md:53–59 | No verified full restore/failover exercise | PARTIAL | Operator runbook and provider durability required. |
| Existing installations and engine upgrades | migrate/schema.go:288,1327; db/ent.go:65 | See TEST-RESULTS.md | PARTIAL | New table even when feature disabled and auto-migration is on. |
| Independent providers can implement v1 | Fixed, provider-neutral wire model; bilingual operator guide | Two configured provider identities exercised in source fixtures | PARTIAL | DOC-01; two identities on a single mock server are not independent provider implementations. |
| Offline compatibility across all four database engines | Generated Ent table and portable conditional deletion | See TEST-RESULTS.md for actual engine coverage | NOT VERIFIED | SQLite and PostgreSQL callback fixtures passed. MySQL and TiDB remain unverified. |

Except where a path starts with conf/, docs/ or frontend/, api/, biz/ and externalauth/ are relative to internal/server/. Generated migrate/schema.go is under internal/ent/. Test names abbreviated after their TestExternalAuth prefix refer to internal/server/api/external_auth_test.go.
