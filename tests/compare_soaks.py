"""Compare runs of the same duration, concurrency and synthetic workload."""
import json
from pathlib import Path

def read(label):
    return json.loads(Path("tests/results/soak-"+label+".json").read_text())

a,b = read("before"),read("after")
assert (a["seconds"],a["clients"]) == (b["seconds"],b["clients"])
def show(name, x, y):
    delta = f"{(y/x-1)*100:+.1f}%" if x else "—"
    print(f"| {name} | {x} | {y} | {delta} |")

print("| Metric | Before | After | Change |")
print("|---|---:|---:|---:|")
show("Requests/s",*[round(r["overall"]["requests"]/r["seconds"],2) for r in (a,b)])
for key in ("requests","errors","p50","p95","p99"):
    show(key,*[r["overall"][key] for r in (a,b)])
for op in ("list","summary","search","create"):
    for q in ("p95","p99"):
        show(op+" "+q,*[r["by_type"][op][q] for r in (a,b)])
for q in ("p95","p99"):
    show("Worst one-minute "+q,*[max(m[q] for m in r["minutes"]) for r in (a,b)])
for field in ("slow","slow_with_pool_wait","slow_with_timer_lag"):
    show(field,*[sum(m[field] for m in r["profile"].values()) for r in (a,b)])
for field in ("created","completed"):
    show(field,a[field],b[field])
