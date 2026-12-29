# OpsPilot local review and sustained load results

## Scope and decision

The current local staging release passed the tested controls and workload gates. Keep it on loopback. The review cannot certify the entire system or a live deployment. No real customer traffic, paid model calls or live identity-provider and notification destinations were needed for the isolated workload.

## Changes and verification

| Area | Action and evidence |
| --- | --- |
| Sign-out | Added independent random token IDs and a server-side digest record for each key session. Logout removes that record. A two-session regression confirmed revoking one leaves the other usable. Previously issued stateless tokens require fresh sign-in. |
| Identity and access | Checked separation of tenant workspaces and admin-only approval. Local OIDC fixture verified the browser flow, state and origin checks and revocation. A signed HTTPS notification completed after an intentional 503. |
| Input boundaries | Required a single bounded JSON document with declared fields for sign-in, routing and ticket commands. Added numeric filter checks, signature decoding checks and separation of webhook and ordinary idempotency keys. |
| Browser and service configuration | Added referrer and browser permissions policies, production HSTS, request deadlines and bounded metrics HTTP settings. Metrics default to loopback outside Compose. The staging scrape port is internal. Extended ignore files to cover key files and environment variants. |
| Database and runtime | Narrowed temporary fixture grants to match application requirements. Verified the AI role can read handbook data but cannot read tickets, the app cannot delete events, neither role is a database administrator and both runtime processes run as UID 65532. |
| Packages | Initial Python audit reported packaging tool advisories. Updated pip to 26.3.1 and setuptools to 84.1.0. Switched container builds to Go 1.27 and refreshed OIDC, JOSE, JWT, PostgreSQL and OAuth modules. npm audit, pip-audit against the installed Python inventory and govulncheck at module level reported no known advisories in their checked inventories. Module verification, Go tests, go vet, pip check, TypeScript and Docker builds passed. Advisory databases change over time. |
| Regression | Passed tests/controls_test.py, tests/smoke.py, tests/browser_test.py, tests/dag_test.py, tests/verify.py, tests/test_ai.py, tests/sso_test.py, tests/volume_test.py, tests/soak.py and k6. Added controls and a 90-second workload to the CI definition. Hosted CI was not run. |

## Workload

The temporary Docker stack used PostgreSQL on tmpfs, synthetic OIDC and a local TLS proxy. Eight clients shared one synthetic session, reused verified HTTPS connections and paused 250 ms between requests. The browser trusted the test fixture during login only. The workload started with 5,000 seeded inbox rows plus a fixture approval. It bypassed Redis and used local classification. The test measured client round-trip time including JSON processing. It checked asynchronous completion separately. This is a paced single-tenant exercise, not a maximum-throughput or disk-durability benchmark.

- Before changes, the 90-second baseline recorded 2,649 successful requests, 28 completed tickets and p95 of 78 ms using a coarser timer. It is not a controlled performance comparison.
- After changes, 17,180 requests finished in 600 seconds with no observed errors, averaging 28.63 requests/s. All 180 new tickets reached Open with an intent. Final database counts were 5,180 open and one fixture approval.
- Overall client p50 was 9.97 ms, p95 63.23 ms and p99 304.72 ms. The run passed the aggregate p95 threshold of 500 ms, zero-error gate and workflow reconciliation.
- A separate 200-read burst recorded 660.6 ms p95 during concurrent build activity and 165.0 ms on a later repeat. The main stack's 30-second k6 test recorded 945 requests, zero failures and 12.77 ms p95 with a smaller inbox.
- Five resource snapshots showed 8.71–8.95 MiB for the Go service, 107–109.1 MiB for AI and 86.99–88.69 MiB for PostgreSQL. Sparse snapshots are not peak measurements.

| Minute | Requests | Errors | p95 ms | p99 ms |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 1685 | 0 | 119.26 | 297.77 |
| 2 | 1788 | 0 | 47.3 | 117.5 |
| 3 | 1795 | 0 | 48.92 | 137.47 |
| 4 | 1232 | 0 | 485.58 | 3252.5 |
| 5 | 1823 | 0 | 26.27 | 62.18 |
| 6 | 1687 | 0 | 113.35 | 462.44 |
| 7 | 1661 | 0 | 28.04 | 1281.5 |
| 8 | 1848 | 0 | 18.27 | 42.5 |
| 9 | 1818 | 0 | 23.2 | 137.91 |
| 10 | 1843 | 0 | 19.97 | 48.16 |

## Open items

Minutes four and seven had multi-second tail latency. Service logs also recorded slow handlers, and PostgreSQL showed a checkpoint overlapping one interval. The observations do not establish causation. No database failure was reported. Investigate with per-query and connection-pool timing, host scheduling metrics and repeated runs on dedicated hardware before setting a production latency objective. The temporary fixture was stopped after testing.

Scope excludes a full OS or container-layer assessment, penetration testing, independent code review, real deployment secrets, hosted infrastructure and external services. The separate legacy demo on port 8080 is outside the reviewed project and was left untouched. It has public demo credentials and should remain restricted to synthetic data. Apply the launch gates in DEPLOYMENT.md and repeat the review for any actual target.
