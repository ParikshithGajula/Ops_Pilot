"""Check the committed predictions offline, including on Windows."""
import hashlib
import json
from pathlib import Path
from statistics import mean

root = Path(__file__).parent
data = (root / "cases.txt").read_text(encoding="utf-8")
results = json.loads((root / "results.json").read_text())
assert hashlib.sha256(data.encode()).hexdigest() == results["dataset_sha256"]
truth = []
for line in data.splitlines():
    if line.startswith("["):
        label = line[1:-1]
    elif line.strip():
        truth.append(label)
assert len(truth) == results["n"] == 120
assert len(set(truth)) == 4 and all(truth.count(k) == 30 for k in set(truth))
assert len(results["models"]) == 2
for name, metrics in results["models"].items():
    preds = metrics["predictions"]
    assert len(preds) == len(truth) and set(preds) <= set(truth)
    hits = [p for p, y in zip(preds, truth) if p == y]
    assert round(len(hits) / len(truth), 4) == metrics["accuracy"]
    scores = {k: round(2 * hits.count(k) / (truth.count(k) + preds.count(k)), 4)
              for k in set(truth)}
    assert scores == metrics["class_f1"]
    assert round(mean(scores.values()), 4) == metrics["macro_f1"]
    print(name, len(hits), "correct")
