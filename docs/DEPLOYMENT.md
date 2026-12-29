# Staging operations and future deployment

No cloud account or third-party credentials are required to run the local tests. Use synthetic data. The persistent stack uses local keys. The production-mode code path was tested in the separate temporary OIDC fixture.

## Settings for a future external environment

Provision secrets through your host's secret manager. Never post credentials to chat or commit .env. Rotate all staging values before using a live environment.

| Setting | Purpose |
| --- | --- |
| MODE=production, PUBLIC_URL | Disable key sign-in and set an exact HTTPS origin without trailing slash |
| OIDC_ISSUER, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET | Register a confidential client for the authorization-code flow with PKCE. Redirect URI is PUBLIC_URL followed by /auth/callback |
| OIDC_MEMBERS | JSON object mapping immutable issuer subject IDs to tenant/admin or tenant/agent. Membership is checked for each session request. Restart all app instances after mapping changes |
| NOTIFY_URL, NOTIFY_SECRET | Optional single trusted HTTPS operations receiver with an independent random signing secret of at least 32 bytes. The receiver must be authorized to see events from every workspace |
| WEBHOOK_SECRET | Separate inbound payment simulator signature secret for Acme only |
| JWT_SECRET | Independent random signing secret of at least 32 bytes for the internal payment intake token |
| DATABASE_URL | Separate connection strings per process with certificate verification for remote PostgreSQL. Enable pgvector. Run migrations under a dedicated owner before starting the app |
| AI_URL, REDIS_URL | Private service endpoints. Require authenticated encrypted transport across network boundaries |
| OPENAI_API_KEY, DRAFT_MODEL | Optional external model. Leave unset for local-only handling |

A later deployment would also require a target, hostname and scoped deployment access. No such access was requested for local staging. Do not deploy staging.yaml. Its mock identity, credentials and trust settings are exclusively for tests.

## Controls and recovery

- Run the Go schema migration with MIGRATE_ONLY=yes as the owner. Run ai.init() as the handbook owner. Apply database/roles.sql with psql under the administrator role and APP_DB_PASSWORD and AI_DB_PASSWORD in the environment. Normal Compose does this in dependency order. Runtime services use ops_app and ops_ai. The AI role can only read the shared handbook. Tenant isolation uses server-side SQL predicates, with no database row-level security.
- OIDC uses secure HTTP-only cookies, nonce, state, PKCE, issuer and ID-token verification. Sessions expire after 30 minutes and logout deletes the session. Key mode remains local-only. Each JWT has an independent session record keyed by a digest. Send its Authorization header when calling POST /api/logout. Rotating a workspace key does not revoke existing sessions, so revoke the corresponding sessions separately when removing access. Requests to login and callback are limited to 60 per path per minute per direct peer. Payment intake allows 600. Counters are per process. Use an edge limiter for a real ingress, where many clients may share a proxy.
- Status changes into or within Approval, Resolved, Failed and Escalated enqueue notifications when configured. The receiver must verify X-Signature as hex HMAC-SHA256 over X-Timestamp, a dot and the raw body, reject stale timestamps and deduplicate Idempotency-Key. Return 2xx after durable acceptance. Failures back off from 5 seconds for up to eight attempts. Check the opspilot_undelivered metric and review failed rows before resetting retries and due for individual IDs. No API secrets or ticket text are included. The receiver handles operational events only.
- Check /health, the Prometheus targets and rules, Grafana and the Incidents queue. Alert rules cover API downtime, failed workflows and exhausted deliveries. Configure external paging and escalation separately. The payment simulator never moves money.
- Use pg_dump -Fc to capture data, encrypt backups and store separately. Restore into an empty pgvector database using pg_restore -e after provisioning roles. Verify tenant counts, permissions, queue state, session invalidation and outbound deduplication before switching traffic. The local rehearsal did not test an off-host disaster.
- Before accepting live data, configure trusted TLS ingress, real issuer and receiver access, backup and retention policy, monitoring delivery, rollback and infrastructure sizing. Verify the real target, hosted CI, security review, failover, multi-replica behavior and sustained mixed traffic. The app supports one recurring interval per tenant and per-ticket delays. It does not interpret timezone-specific calendar rules. No live billing or customer communications provider is connected. Model quality needs independent labeled evaluation. Do not enable external inference without approval for ticket text.


