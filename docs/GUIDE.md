# OpsPilot technical guide

## Project layout

Run commands from the repository root unless indicated otherwise.

| Folder | Contents |
| --- | --- |
| [frontend](../frontend) | React app, workflow editor and browser demo |
| [backend](../backend) | Go API, routing engine, scheduler and Go unit tests |
| [ai](../ai) | Python classifier and reply suggestions |
| [database](../database) | PostgreSQL role setup |
| [monitoring](../monitoring) | Prometheus rules and Grafana dashboards |
| [tests](../tests) | Browser, API and load tests with saved results |
| [staging](../staging) | Isolated sign-in and notification fixtures |
| [evaluation](../evaluation) | Labeled examples and model comparison |
| [docs](.) | [API specification](openapi.yaml), deployment and test reports |

## How it works

```mermaid
flowchart LR
  UI["React + TypeScript"] --> API["Go API · tenant + role"]
  Web["Signed payment event"] --> API
  API --> DB[("PostgreSQL")]
  Timer["Recurring reviews"] --> DB
  DB -->|"claim due ticket"| W["Go worker pool"]
  W --> AI["FastAPI · intent and sentiment"]
  AI --> KB[("pgvector handbook")]
  AI --> Cache[("Redis cache")]
  W --> Pay["Payment simulator"]
  Pay --> Graph["Conditional DAG"]
  AI --> Graph
  Graph --> Gate{"Refund?"}
  Gate -->|"yes"| Admin["Human decision"]
  Gate -->|"no"| Inbox["Support queue"]
  Inbox --> DB
  Admin --> API
  DB --> Send["Outbox · signed HTTPS"]
  API -.-> Metrics["Prometheus + Grafana"]
```

| Engineering question | Where to look |
| --- | --- |
| How can invalid graphs fail before any action runs? | [Topological batches](../backend/engine.go) and [conditional routing](../backend/graph.go) |
| What stops a duplicate create or conflicting refund? | [Transactional ticket handling](../backend/main.go) and [concurrent API test](../tests/smoke.py) |
| How does recurrence survive downtime? | [Slot calculation and row locks](../backend/schedule.go) and [two-interval test](../tests/schedule_test.py) |
| Which claims about model quality are supported? | [Intent evaluation](../evaluation/README.md) and [grounding tests](../tests/test_ai.py) |
| How do users and workspaces stay separate? | [Sessions and grants](../backend/access.go), [OIDC](../backend/sso.go) and [control checks](../tests/controls_test.py) |

## Performance

Two ten-minute runs used 16 paced clients, local HTTPS and 5,000 synthetic tickets. Moving JSON redaction after pagination, indexing substring searches and storing the dashboard grouping fields reduced the amount of work per read.

| Metric | Before | After |
| --- | ---: | ---: |
| p95 | 68.24 ms | 46.31 ms |
| p99 | 305.45 ms | 134.52 ms |
| Reads taking at least 500 ms | 191 | 92 |
| Completed ticket creations | 183/183 | 186/186 |

The second run handled **35,616 requests with zero observed errors**. Some multi-second stalls remained. The [investigation](LATENCY.md) documents the measurements, uncertainties and test conditions. These figures are local observations, not production capacity.

## Run

Requires a recent Docker Compose v2 with support for --wait and Python 3.11. Run from the project root.

```powershell
# Adds missing local keys. Preserves existing secrets.
python setup.py
docker compose --profile monitoring up -d --build --wait
```

Open http://127.0.0.1:8090. Paste the value after ADMIN_KEY= from .env. AGENT_KEY is the Acme support role and NORTH_KEY opens an independent workspace. Sessions expire in 30 minutes. Sign out revokes the current session in PostgreSQL. Other signed-in devices keep independent sessions. Sign in again after upgrading from stateless local tokens.

Grafana is at http://127.0.0.1:3000/d/opspilot with username admin and GRAFANA_PASSWORD from .env. Prometheus runs at http://127.0.0.1:9090. Omit the monitoring profile on memory-constrained systems. Stop with `docker compose --profile monitoring down`. Keep the database volume and the matching secrets. 

## Try the local workflow

1. Open Workflows as admin. Select Ticket triaged, then add Match → Assign → Escalate. Set the condition to Billing and enter an owner. Drag the steps to position them. Set a two-second delay and click Publish workflow.
2. To branch, select an earlier node and add another step. Connect existing steps by dragging between handles. Select an edge and press Delete to disconnect. Match and Except inspect the original intent, urgency or refund flag. Join requires all incoming branches. Other nodes run when any input ran. Assignments are applied in topological order with creation order as the tie-breaker. Later assignments win. Only 32 connected routing nodes are allowed. The Go planner rejects cycles before saving. The last publication wins.
3. Create an urgent duplicate charge ticket with a simulated refund. Check the per-node trace, suggested reply and activity. Refund approval is mandatory regardless of the graph. Try an ordinary billing ticket to see escalation. New publications apply to future tickets only.
4. As admin, expand **Recurring workflow** to set a subject and an interval from 1 to 43,200 minutes. Each workspace has one schedule. Saving restarts the interval. Pause it when finished. Missed slots are combined into one review on recovery.
5. Workflows shows recent in-app notifications when opened. Incidents lists exhausted attempts. After correcting a dependency, retry the failed ticket.

## Service boundaries

React and TypeScript poll Go every 1.5 seconds. Server-side filters include q, status, id and offset. Pages hold 100 tickets. The summary endpoint returns workspace counts and UTC daily volume. See openapi.yaml. POST /api/session accepts a JSON Key and returns a JSON string. Use Authorization Bearer on tenant endpoints. POST /api/tickets requires Idempotency-Key on creation. A unique database constraint serializes retries. Conflicting payloads return 409. Updates lock the tenant ticket and commit events with the status change.

The payment intake endpoint is a simulator bound to Acme. Send X-Timestamp as Unix seconds and X-Signature as hexadecimal HMAC-SHA256 of timestamp, period and exact raw body with WEBHOOK_SECRET. The accepted clock window is five minutes. Event identifies a replay. See tests/smoke.py for a signed example.

PostgreSQL stores one row per ticket, a tenant rule and append-only application events. Each ticket snapshots the tenant rule at creation. Four workers claim due rows using FOR UPDATE SKIP LOCKED. The transaction holds the ticket lock during inference. Process termination rolls back the claim. The Go DAG planner checks for cycles and missing dependencies before launching each parallel level. Routing joins triage and simulated payment. Delays range from zero to 24 hours. Failed attempts back off for 2, 4 and 8 seconds. Four failures move the ticket to Failed. Restarting can repeat inference and associated costs.

Python uses character TF-IDF and separate linear SVMs for intent and sentiment. Explicit urgency rules set priority. Hashed character features feed pgvector cosine retrieval over a shared synthetic handbook. Redis caches matches for five minutes and falls back to PostgreSQL. Redis does not own jobs. Default drafts are handbook excerpts. Enabling OPENAI_API_KEY sends issue text to the external model configured in DRAFT_MODEL, default gpt-4.1-mini. Its structured suggestion tool can select an exact policy quote and an allowlisted greeting. It cannot authorize actions. No outbound customer messages are sent. The optional operational webhook sends only ticket ID, tenant and status.

## Test on an isolated synthetic stack

The tests create and resolve simulated payments. The schedule test adds two review tickets in North. tests/smoke.py temporarily replaces the Acme rule and restores it in a finally block. Do not run against a shared production tenant.

```powershell
python tests/controls_test.py
python tests/smoke.py
python -m pip install playwright==1.58.0
# Windows uses installed Edge. On Linux install Playwright Chromium.
python tests/browser_test.py
python tests/dag_test.py
python tests/schedule_test.py  # Two real intervals. Requires an idle North workspace.
Get-Content -Raw tests/test_ai.py | docker compose exec -T ai python -
python tests/verify.py
docker compose run --rm load
```

The Docker build runs Go tests and TypeScript checks. GitHub Actions repeats the integration checks on Linux. Local results in VALIDATION.md. The test suite does not call a paid model by default.

## Isolated OIDC and HTTPS tests

The separate staging.yaml project runs its own temporary database, local certificate, synthetic issuer and HTTPS receiver. It binds only to loopback on 9443. It generates a test identity automatically. Do not use its settings or secrets outside this test. The test browser alone maps issuer.test to the local host and accepts the fixture certificate. The Go client trusts the fixture certificate via its isolated certificate volume. The host trust store is unchanged.

```powershell
docker compose -f staging.yaml up --build --wait -d
python tests/sso_test.py
python tests/volume_test.py
python tests/inbox_test.py
python tests/soak.py  # 600 seconds. Use --seconds 90 for the shorter CI check.
docker compose -f staging.yaml down
```

The volume test inserts 5,000 synthetic records into the temporary database. The database disappears when its container stops. The persistent staging UI remains on 8090. See DEPLOYMENT.md for settings, limitations and operational checks.



## Inbox performance

The owner migration requires PostgreSQL pg_trgm and builds a GIN search index, stored ticket status and UTC day columns, and a summary index. Budget a maintenance window for the initial table rewrite on large installations. Run migrations before upgrading the runtime. No API filter or response shape changed. The database performs final JSON redaction on the selected page only. GET filters treat %, _ and ! as literal characters.

See LATENCY.md for the 16-client comparison and timing definitions. Only staging.yaml enables PROFILE_LATENCY and pg_stat_statements. Do not enable profiling headers on a public endpoint.


## Reproduce the preview

Use Node 24 and run `npm ci`, then `npm run demo`. Open dist-demo/index.html or run `python tests/portfolio_test.py` to exercise it with Playwright. The Pages workflow publishes only dist-demo. See [security notes](../SECURITY.md) and [deployment boundaries](DEPLOYMENT.md).
