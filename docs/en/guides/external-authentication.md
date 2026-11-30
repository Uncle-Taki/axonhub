# External HTTP authentication

AxonHub can use a provider that implements External Authentication Protocol v1 to sign in existing dashboard users. AxonHub issues its own dashboard session, and local accounts, roles, and project memberships govern access. The feature is off by default and is independent of password and OpenID Connect sign-in. This HTTP profile has its own protocol and does not implement OAuth, OIDC, or RFC 8693 token exchange.

The complete wire reference is the [External Authentication Protocol v1 implementation profile](external-authentication-protocol.md) and its [OpenAPI sketch](../../reference/external-authentication-v1.openapi.yaml). Both are reconstructed from this build and await reconciliation with the normative protocol. Prefer existing OIDC when the provider supports it.

## Register the dashboard

Register the audience, unique backend credential, and exact HTTPS callback with each provider. The callback is `server.base_path` followed by `/oauth/external/callback` on `server.public_url`. For example, a deployment mounted at `/tools` registers `https://dashboard.example.com/tools/oauth/external/callback`. Include the public port when required, and omit the query, fragment, and trailing slash.

Set the service credential and transaction encryption key in the AxonHub process environment through the deployment's secret manager. Generate each credential independently with at least 256 bits of entropy. The transaction key is 32 random bytes encoded as unpadded base64url. The example contains environment variable names only. Use the same key across replicas of a deployment and a separate key for each deployment. Start with a separate credential for each provider client.

```yaml
server:
  public_url: "https://dashboard.example.com"
  base_path: ""

external_auth:
  enabled: true
  transaction_key_env: AXONHUB_EXTERNAL_TRANSACTION_KEY
  providers:
    - id: directory
      display_name: "Company Directory"
      issuer: "https://identity.example.com"
      api_origin: "https://identity-api.example.com"
      login_url: "https://identity.example.com/sign-in"
      audience: "axonhub-dashboard"
      callback_uri: "https://dashboard.example.com/oauth/external/callback"
      credential_env: AXONHUB_DIRECTORY_SERVICE_CREDENTIAL
      timeout: 5s
      links:
        - subject: "employee-7f23"
          user_id: 42
          user_created_at: "2026-01-15T10:20:30.123456Z"
```

The API origin serves HTTPS POSTs at `/api/v1/auth/external/requests` (201) and `/api/v1/auth/external/redirect-tokens/redeem` (200). The issuer is compared exactly, even when its host differs from the API host. Set `login_url` to the exact permitted origin and path, without query parameters. The provider may return a transaction query on that path. The login endpoint itself must only use the registered callback when completing authentication. Configure a trusted CA for private certificates. The provider must accept HTTP/1.1. AxonHub verifies TLS and declines provider HTTP redirects.

The sign-in screen reads provider IDs and display names from the existing system status endpoint. The browser sends a same-origin JSON POST to `/oauth/external/start` with `{"provider":"directory"}` and the `X-AxonHub-External-Auth: 1` header. Its optional `returnPath` may be `/`, `/project/playground`, or `/project/requests` before the deployment prefix. AxonHub starts the provider request with S256 and a per-tab preauthentication cookie. The callback page removes the provider fragment, then posts only `token`, `state`, and `request_id` to the same callback path. It saves only the native dashboard session token using the dashboard's existing storage.

## Prelink users

1. Create or select an activated local account in AxonHub. Assign its project memberships and scopes using the normal dashboard controls.
2. Verify the person's relationship to both accounts through your local approval process and the provider's authoritative directory. Obtain the exact stable `sub` from the provider over an authenticated operator channel. Display names and email addresses can change and are not identity keys.
3. From the primary AxonHub database, read the local user's numeric ID and full `created_at` timestamp. For example, with appropriate read-only access, run `SELECT id, created_at, status FROM users WHERE id = 42 AND deleted_at = 0;`. Express that timestamp as RFC 3339 with its stored precision and time zone. The timestamp ties the link to that account if the numeric ID is later reused.
4. Add the link under the provider and deploy the same configuration to every replica. Review and deploy changes together. A pair of issuer and subject can appear only once in a deployment's configuration, and comparisons are case-sensitive. Reauthentication with a changed upstream email continues to resolve the same local account.

The flow requires a preexisting link and activated account. It performs no account creation, email linking, role assignment, or project selection on behalf of the provider. Users with no upstream email can sign in with an existing local account. Remove a link across replicas to block future external sign-ins. An issuer or subject change requires re-verifying the person's accounts and updating the link explicitly.

External sign-in does not override the account's local login policy. An account restricted to OIDC-only sign-in (created exclusively for OIDC, or linked to an OIDC provider with `oidc_login_only` enabled) is denied even when a valid external link exists. Activation status, roles, and project memberships are still enforced by the native local authorization path.

## Operate the flow

- Terminate public HTTPS at a trusted reverse proxy. Preserve the registered public Host, route the start and callback paths to AxonHub, and keep the backend listener private. Do not use forwarded headers to set the callback. Exclude these endpoints from proxy caches, service worker scopes, analytics, and body/header tracing. The callback is a standalone document with a restrictive content security policy.
- Route every replica to the same authoritative database primary and synchronize their clocks. SQLite is suitable for a single installation. Use a shared database primary with durable, non-rollback failover for multiple replicas. Run the normal Ent schema migration before enabling the feature when automatic migration is disabled.
- Transactions expire within five minutes. The database has 4,096 pending slots shared across replicas, and a new start is denied when the browser already presents eight pending cookies. Start requests perform bounded expired-row cleanup. The claim deletes the encrypted verifier before redemption. An outage or lost response requires starting a new flow. Disable POST retries at proxies for both the AxonHub and provider endpoints.
- Rate limiting applies on each AxonHub instance. AxonHub also shares provider `Retry-After` cooldowns through the primary database. Apply ingress rate limiting appropriate to the deployment, and keep request and response bodies, cookie headers, and provider login URLs out of logs.
- If primary continuity is uncertain, keep external sign-in offline before promoting or restoring data. Rotate the independent transaction key across all replicas before resuming. Old pending rows then fail authentication and expire naturally. Avoid mixed replicas with old and new keys or links when applying security-sensitive changes.
- Existing sessions keep native expiration and local revocation behavior. Provider logout, suspension, or link removal does not revoke sessions AxonHub already issued. Deactivate the local user or use the deployment's existing local session controls when immediate local access removal is required.

For rollback, set `external_auth.enabled: false` and restart all replicas. Remove the application registration from the provider when appropriate. A disabled callback still clears any in-flight fragment and makes no exchange request. Password and OIDC sign-in remain available according to their own configuration.

Before enabling in production, verify the provider using disposable identities and credentials. Confirm that its redemption is atomic under concurrent calls and stays single-use across failures, failover, and restore. AxonHub's tests use local fake providers.
