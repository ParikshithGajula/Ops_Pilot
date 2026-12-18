# Which model should route tickets?

Keep the linear SVM as a suggestion and let operators correct it. It classified 76 of 120 tickets correctly. With this prompt and schema, Qwen classified 31 correctly and picked General 112 times. Always predicting General scores 30. Neither result supports unattended high-impact decisions.

| Predictor | Accuracy | Macro F1 | Median ms | p95 ms | External API charges |
|---|---:|---:|---:|---:|---:|
| Character TF-IDF + LinearSVC | 63.33% | 0.6328 | 2.058 | 11.552 | $0 |
| Qwen2.5 0.5B via local Ollama | 25.83% | 0.1517 | 764.438 | 1964.032 | $0 |

The [120 synthetic tickets](cases.txt) contain 30 examples per intent, evaluated separately from training. Technical was the SVM's weakest class (F1 0.5517). Qwen never predicted Access. The [raw results](results.json) include ordered predictions, per-class F1 and model digest. Macro F1 averages four class scores rounded to four decimal places.

These labels reflect one interpretation of potentially ambiguous requests. The class balance is artificial. Validate against independently labeled, anonymized tickets before generalizing. This comparison covers intent alone and says little about larger models or draft quality.

Each predictor received one warmup then individual requests in file order. Timings cover Python prediction for the SVM and Ollama server duration for Qwen, excluding client transport. Local compute and electricity were unpriced. Other workloads shared the machine. Latency varies with hardware and contention.

## Reproduce from the repository root

Start the local stack as described in the [main guide](../README.md). To check stored scores offline, run `python evaluation/verify.py`. To regenerate results with Docker and a two-CPU limit for Ollama, use a fresh container name and a free loopback port.

```sh
docker run -d --name opspilot-evaluation --cpus 2 -p 127.0.0.1:11439:11434 ollama/ollama:latest
docker exec opspilot-evaluation ollama pull qwen2.5:0.5b
python evaluation/compare.py
python evaluation/verify.py
docker stop opspilot-evaluation
```

For a stopped container from a previous run, replace the first command with `docker start opspilot-evaluation`. Check the model digest when comparing runs since tags may change.
