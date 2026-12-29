See [the latest local audit and ten-minute workload report](LOCAL_AUDIT.md) for the current results. The following measurements are from the earlier staging release.

# Local validation

The final build used Windows, Docker Desktop, PostgreSQL/pgvector, Redis, Edge Playwright, Prometheus and Grafana. Only synthetic tickets were used.

| Check | Observed result |
| --- | --- |
| Docker builds | Go graph, JWT, rate limit tests and TypeScript checks passed |
| Visual DAG | Edge created Match, Assign and Escalate, published, reloaded four nodes including the root, verified three edges and observed the expected assignment and escalation on a new ticket. API rejected a cycle and kept the valid graph. Unit checks cover invalid, disconnected and conditional join paths. |
| HTTP integration | Twelve concurrent same-key creates returned one ID. Conflicting payloads, foreign access and agent approval were rejected. Signed webhook replay, delayed routing, approval, rejection, escalation, resolution and event listing passed. |
| Browser | Key sign-in, new ticket, cited draft, simulated refund approval and logout passed |
| Isolated OIDC | Local discovery, code exchange, PKCE, token verification, origin rejection, invalid state rejection, authenticated ticket creation, logout and replay of the revoked cookie passed. No live provider was used. |
| HTTPS receiver | The local receiver verified HMAC, deliberately returned 503 on the first attempt, and accepted the retry using the same event ID. |
| Database roles | PostgreSQL privilege checks showed AI could read the handbook but not tickets. The app could update tickets but could not delete audit events. |
| AI | Three test groups passed including mocked unsupported tool output, two vector searches, Redis fallback and sentiment checks. 11/12 intent examples correct, macro F1 0.914. Too small for a real accuracy claim. |
| Monitoring | Prometheus target up and Grafana dashboard API returned four panels |
| k6 | Local key mode, 8 virtual users, 30 seconds with 250 ms pacing, 944 inbox checks and one login. 945 HTTP requests, no failures, 31.19 requests/s, 10.11 ms p95. |
| Larger inbox | Isolated fixture with 5,000 synthetic rows. Browser page navigation and search passed. 200 HTTPS reads including summary and paginated inbox, 8 concurrent clients reusing connections, 80.0 requests/s and 252.5 ms p95. This is a short local test, not a capacity guarantee. |
| Earlier recovery rehearsal | An actual pgvector query failure exhausted four attempts. After correction, two failed tickets retried successfully. The final schema and 19 synthetic tickets restored successfully to the separate local graph_restore_check database using pg_dump and pg_restore -e. |

The automated tests are in .github/workflows/test.yml. They ran locally, not on hosted GitHub runners. Remaining live-environment checks are listed in DEPLOYMENT.md.


