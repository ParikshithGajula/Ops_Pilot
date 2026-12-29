# OpsPilot local latency investigation

The matched 16-client run reduced p99 by 56% and halved reads taking at least 500 ms. Some multi-second requests persisted. The changes correct demonstrated query costs and overlapping browser polling. They do not prove that every scheduling stall has been eliminated.

## Method

Both runs used 600 seconds, 16 concurrent clients, 250 ms think time, one local OIDC session, verified HTTPS, the same synthetic 5,000-row seed and an approval flow on freshly created temporary staging databases. One client issued a write every twelfth iteration. Others performed offset inbox reads, searches and summaries. Asynchronous triage completion was reconciled separately in PostgreSQL. Both stacks used PostgreSQL on tmpfs and local inference. This is a paced test, not maximum capacity. The previous 8-client run is historical and is not the baseline for the percentages here.

| Client metric | Before | After |
|---|---:|---:|
| Requests | 34,976 | 35,616 |
| Requests/s | 58.29 | 59.36 |
| Errors | 0 | 0 |
| Completed creations | 183/183 | 186/186 |
| Median | 9.84 ms | 7.90 ms |
| p95 | 68.24 ms | 46.31 ms |
| p99 | 305.45 ms | 134.52 ms |
| Worst request | 3,272.40 ms | 2,873.19 ms |
| Reads ≥500 ms | 191 | 92 |
| Worst one-minute p99 | 820.17 ms | 631.90 ms |

| Operation | Before p95 | After p95 | Before p99 | After p99 |
|---|---:|---:|---:|---:|
| list | 70.94 | 47.81 | 316.63 | 135.15 |
| summary | 52.26 | 41.68 | 247.81 | 138.93 |
| search | 70.5 | 38.79 | 385.82 | 86.88 |
| create | 92.8 | 75.93 | 326.34 | 138.21 |

### One-minute windows (ms)

| Minute | Before p95 | After p95 | Before p99 | After p99 |
|---|---:|---:|---:|---:|
| 1 | 74.65 | 26.86 | 237.95 | 148.21 |
| 2 | 46.06 | 59.26 | 115.06 | 148.02 |
| 3 | 78.97 | 55.59 | 211.31 | 103.15 |
| 4 | 150.38 | 51.68 | 510.51 | 85.08 |
| 5 | 110.1 | 53.35 | 324.26 | 92.77 |
| 6 | 48.97 | 93.91 | 128.5 | 631.9 |
| 7 | 42.74 | 20.26 | 361.75 | 74.3 |
| 8 | 44.22 | 15.09 | 330.67 | 33.07 |
| 9 | 202.91 | 22.31 | 820.17 | 214.47 |
| 10 | 22.3 | 15.7 | 54.25 | 44 |

## Measured causes and changes

1. PostgreSQL applied JSON redaction to skipped rows. EXPLAIN ANALYZE on offset 4,900 showed 5,000 rows through the original projection. Moving redaction outside the paginated subquery reduced a paired query from 17.464 to about 1.4 ms. Redaction is still enforced. Offset traversal itself remains linear.
2. One exact substring lookup filtered out 5,032 rows and took 16.086 ms. The new lowercased pg_trgm GIN index produced 11 candidates and a 0.635 ms plan for the lookup. The search escapes LIKE metacharacters to preserve literal matching. Short or broad searches may still scan.
3. Dashboard aggregation now groups stored status and UTC day values. pg_stat_statements mean execution time fell from 4.821 to 1.265 ms. The combined inbox and search statement fell from 9.402 to 2.010 ms. Neither statement reported shared blocks read from storage or temporary blocks written in the recorded runs.
4. The browser now schedules its next poll only after the current one finishes and cancels stale requests on navigation. The load generator does not use browser polling, so this change is not credited for synthetic speedups. The pool retains up to 24 idle connections for bursts, with a five-minute idle timeout. Its maximum open count remains 24.

## Remaining latency

No read overlapped an increase in the Go pool wait counter in either run. The three slowest baseline reads overlapped a delayed Go timer. Of the 191 slow baseline reads, 34 overlapped timer delays. Afterward, 25 of 92 did. The worst updated request spent 2,243 ms in authentication, including connection acquisition and scheduling, even though the session SELECT itself never exceeded 298 ms in PostgreSQL. The Go timer also ran late during that request. This supports a separate scheduling or transport component. It does not isolate its physical cause. Pool counters cannot rule out new connection setup.

A separate six-minute diagnostic repeated the 16-client mix with additional probes. All 22,352 requests succeeded, 117/117 tickets completed, p95 was 15.56 ms, p99 was 37.72 ms and maximum was 269.62 ms. No threshold crossings were observed by a 25 ms Windows timer, a 25 ms Docker timer, an internal HTTP route without SQL, or a separate persistent SELECT 1 probe. The diagnostic thresholds were 100 ms for probes and 500 ms for clients. This run did not reproduce the rare stalls and must not replace the matched result. A dedicated host trace during a recurrence is still needed to attribute those events.

## Verification and reproduction

- Passed Go tests and TypeScript during the image builds. Passed controls, HTTP smoke, browser lifecycle, DAG editor, monitoring, AI tests, OIDC, signed webhook retry, large inbox navigation, and the new filter/redaction/summary suite. The initial baseline sign-out assertion timed out at five seconds and passed on rerun. The OIDC assertion timeout now matches the existing 15-second browser action timeout. A separate k6 run completed 940 requests with no failures and p95 of 16.21 ms.
- See GUIDE.md for the isolated fixture setup. After seeding via tests/volume_test.py, run `python tests/soak.py --seconds 600 --clients 16 --label after` on the updated build. This replaces the saved after report. The before file was captured using the original query path with the same instrumentation. Use `python tests/compare_soaks.py` for the stored comparison. Use `python tests/soak.py --seconds 360 --clients 16 --label check` for independent probes. Start fresh fixtures between trials and stop them with `docker compose -f staging.yaml down`.
- Raw measurements are in tests/results/soak-before.json, tests/results/soak-after.json, tests/results/soak-check.json and tests/results/probe-results.json. Worst-event tuples contain start second, operation, client ms, success, auth ms, query-and-row-scan ms, change in pool wait count and delayed-timer flag. Phase fields are only populated for reads. The residual includes client, network, proxy and serialization. Profiling is staging-only.
- The migration adds pg_trgm, stored generated columns and indexes. It needs an extension-capable owner and a maintenance window on large tables. The local persistent stack was migrated and left running on port 8090. The isolated fixture was stopped.
