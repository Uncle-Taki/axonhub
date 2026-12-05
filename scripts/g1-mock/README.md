# G1 development simulator

This is an in-memory, mock-only fixture for developing clients and evidence collectors. It never connects to AxonHub, Heimdall, a database, or a provider. Results are not G1 evidence, do not certify any matrix case, and do not change the accepted G0 freeze or original BR dispositions. Restarting discards all state. Bind is restricted to localhost; use only synthetic input. No authentication is implemented on the control interface.

Run `python3 scripts/g1-mock/fixture.py --port 18091`. All endpoints use JSON and return `MOCK_ONLY` on success. `GET /health` checks collection availability, `GET /slots` lists all profiles and synthetic credential references, and `GET /events` returns simulated provider attempts in memory. The eight slots are `P1-C1-M1` through `P2-C2-M2`. Each profile contains one channel and one requested model; both channels support both models. M1 and M2 map to provider-M1 and provider-M2.

For a request, POST to `/request` with `{"slot":"P1-C1-M1","project":"P1","model":"M1","credential_ref":"mock://P1/C1/M1/v1","vantage":"gateway","marker":"synthetic-1"}`. The selected provider emits one simulated attempt event containing channel, mapped model, marker, time and behavior. `vantage` is a caller-supplied simulation, not a network identity. A `direct` vantage is denied by simulated policy. Do not include actual keys, customer data or authentication headers.

POST `/behavior` with a `channel` and `behavior` of `success`, `failure` or `timeout`. Timeout is an immediate simulated 504, not elapsed network time. POST `/suspend` or `/resume` with a `slot`; `/rotate` requires that slot to be suspended and advances its synthetic credential reference and revision. Old references then fail. Restart by stopping and rerunning the process, which resets the entire fixture. The fixture has no cache, actual profile changes, revocation API, simulated multi-channel failover, or physical networking. These remain available for implementors to add when needed. No automatic retry is simulated.

## Required later checks on a real disposable target

- Obtain owner, expiry, exact team image and platform digest, source and patch provenance, and disposable-equivalence attestation. The existing local beta11 instance is reference-only until verified.
- Obtain supported, authorized provisioning and lifecycle operations, or an owner-provisioned fixture. Verify two independently bound projects, zero-management-scope service accounts, secure credential versions, singleton native channel and model profiles, and allowed source IPs. Empty native filters are unrestricted.
- Inventory listeners, addresses, trusted proxies, alternate routes and network rules. Verify exclusive gateway egress and direct-client denial from separate real vantages.
- Capture redacted effective configuration and fingerprints. Verify `allow_no_auth`, cache behavior and no automatic retry or fallback across the application, client, proxy and mesh. OD-6 keeps affected inference unavailable when direct-access restriction is unproved.
- Capture real fake-provider observations of channel, received model, correlation and physical attempts, with collection health and bounded windows. Test success, failure, timeout and mapping against the exact matrix.
- Prove slot suspension and draining before profile, credential, image, configuration or network changes. Verify profile changes, restart, rotation, revocation and cold/warm cache behavior with fresh fingerprints.
- Execute only authorized fixed matrix operations and record actual timestamps, bounds, controls, provenance and results. Missing evidence remains unknown. Follow [the G1 matrix](../../../heimdall/docs/dendrite/reviews/g1-r/fixture-matrix.json) and operator packet for case-specific requirements.
