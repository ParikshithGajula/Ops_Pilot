# Interview guide

Use the code while rehearsing. Explain which parts you designed, implemented, tested or reviewed, and what you used AI assistance for. If you have not worked through a component yourself, say so and walk through what you can demonstrate.

## A 45-second introduction

OpsPilot handles a support request from intake through resolution. A duplicate payment complaint is a useful example because the system must tolerate retries without issuing a second action. Go persists the ticket and snapshots the routing graph. Workers run classification and a simulated payment check concurrently. A graph can assign or escalate the ticket. A refund still waits for a human decision. PostgreSQL records the state change and audit event together. I can show that flow, the failure cases and a matched local load test.

## A three-minute live demonstration

1. Open the [browser preview](https://parikshithgajula.github.io/Ops_Pilot/). Explain that the browser simulates the backend. For a technical interview, run the Docker stack instead.
2. In Workflows, select the Assign step on the Billing branch. Change the owner and publish. In a fresh local workspace, add Match → Billing, then Assign before publishing.
3. Create a ticket for a duplicate charge with a simulated $49 refund. Inspect owner, trace and proposed reply. Explain why the approval condition is outside the graph.
4. Approve once, inspect the timeline and find the resolved ticket by customer. Show the concurrent-create and unauthorized-approval tests in [tests/smoke.py](../tests/smoke.py).
5. Open [the paired benchmark](LATENCY.md) and explain what changed, what was measured and what remains uncertain.

## Questions worth practicing

### Can you derive the graph algorithm?

[backend/engine.go](../backend/engine.go) checks for duplicate names, builds ready batches using a completed set, and rejects the graph when no new node is ready. It plans the entire graph before invoking a step. A diamond A → B and C → D runs A, then B and C concurrently, then D. Draw both edges into D. A missing predecessor and a cycle both prevent progress. The repeated scan is bounded by O(V × (V + E)) in the worst case. A queue of zero-indegree nodes plus adjacency lists would reduce planning to O(V + E). The editor caps routing at 32 steps.

### How does parallel execution avoid conflicting assignments?

In [backend/graph.go](../backend/graph.go) every node writes its own active flag and reads only earlier levels. A wait group forms the barrier. A Join needs all parents active. Other nodes need at least one active parent. Effects apply afterward in stable batch order. Later assignments win. An earlier slow sibling can delay an unrelated dependent because this executor waits for the entire batch.

### What happens if a worker dies?

In [backend/main.go](../backend/main.go), a worker begins a transaction, claims a due row with FOR UPDATE SKIP LOCKED, processes it, stores the updated ticket and event, and commits. A lost DB connection rolls the transaction back, making the row eligible again. Inference may repeat. Holding a transaction during inference consumes a connection and can block updates to that ticket. A lease plus a versioned completion check is an alternative worth describing.

### Can a payment be processed twice?

The unique tenant and request-key constraint prevents duplicate ticket creation. Reusing a key with different data returns 409. An approval requires the pending state, a locked row and an admin identity. A second approval fails. Money movement is simulated. A real gateway would also need its own idempotency token, reconciliation and a recovery path when the network times out after a charge.

### How do notifications survive a crash?

The outbox insert and ticket update share one transaction. [backend/delivery.go](../backend/delivery.go) retries failed HTTPS deliveries. A crash between receipt and marking the row sent can cause another delivery. The receiver must deduplicate the event ID. This is at-least-once delivery with bounded retries.

### Why use PostgreSQL and Redis?

PostgreSQL provides durable jobs, state transitions and tenant-scoped uniqueness. Redis caches handbook retrieval. A cache outage falls back to pgvector. The shared handbook is synthetic. With private documents, the query and cache key would both need tenant scoping.

### How does recurrence work?

[backend/schedule.go](../backend/schedule.go) uses one interval per tenant. A due row is locked. The scheduler advances it to the next future slot and creates one review ticket in the same transaction. Ten missed intervals produce one catch-up ticket. The slot timestamp belongs to the idempotency key. A schedule is interval-based, without calendar or timezone semantics.

### Why use a small classifier?

The deployed SVM is cheap to run and requires no network. Compare the per-class errors and inference times in [the evaluation](../evaluation/README.md). Explain the short training set, authored evaluation data, label ambiguity and why running locally avoids provider charges but does not make computation free. The draft helper cannot approve actions.

### What did the performance test prove?

Two ten-minute tests ran 16 paced clients against 5,000 synthetic rows. P99 fell from 305.45 ms to 134.52 ms. The SQL change limited JSON redaction to returned rows. The trigram index improved substring search. The new run still had 92 reads over 500 ms. An independent timer also woke late during some stalls, but the physical cause is unresolved. These figures describe a local workload, not a cloud SLA or maximum capacity.

## Three exercises before applying

- Trace a four-node diamond and add a Go test that forces a branch to fail. Predict which nodes run.
- Explain exactly where the inbox query applies tenant filtering and why a new index alone cannot authorize access.
- Run the demo with a different owner. Change one routing condition, explain the trace, then write a regression test for the behavior.

## Résumé wording to adapt to your actual contribution

- Developed and tested a Go and React workflow platform with dependency validation, parallel routing, tenant-scoped idempotency and human approval for simulated refunds.
- Compared matched 16-client local runs over 5,000 synthetic tickets. After query and indexing changes, p99 fell 56% across 35,616 requests in ten minutes with zero observed request failures.

Use a narrower verb such as “tested” or “extended” where it better reflects your role. The recorded work used AI assistance. Do not claim paid production traffic or real financial transactions.
