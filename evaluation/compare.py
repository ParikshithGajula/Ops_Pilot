"""Reproduce from the repo root with a running AI container and a local Ollama server."""
import argparse, json, pathlib, statistics, subprocess, time, urllib.request, math, hashlib
root = pathlib.Path(__file__).parent
parser = argparse.ArgumentParser()
parser.add_argument("--model",default="qwen2.5:0.5b")
parser.add_argument("--port",default=11439,type=int)
args = parser.parse_args()
labels, cases = [], []
for line in (root/"cases.txt").read_text(encoding="utf-8").splitlines():
    if line.startswith("["):
        labels.append(line[1:-1])
    elif line.strip():
        cases.append((line,labels[-1]))
assert len(set(x for x,y in cases))==len(cases)==120
assert all(sum(y==label for _,y in cases)==30 for label in labels)
def report(preds,ms):
    assert len(preds)==len(cases)
    truth=[y for x,y in cases]
    f1={}
    for label in labels:
        tp=sum(p==y==label for p,y in zip(preds,truth))
        f1[label]=round(2*tp/(preds.count(label)+truth.count(label)),4)
    return dict(accuracy=round(sum(p==y for p,y in zip(preds,truth))/len(cases),4),
        macro_f1=round(statistics.mean(f1.values()),4),class_f1=f1,
        median_ms=round(statistics.median(ms),3),p95_ms=round(sorted(ms)[math.ceil(.95*len(ms))-1],3),
        api_cost_usd=0, predictions=preds)
texts=[x for x,y in cases]
# Time the predictor in the same image as the shipped classifier.
script="""import json,sys,time,ai
texts=json.load(sys.stdin)
ai.intent.predict(['warmup'])
results=[]
for text in texts:
    start=time.perf_counter()
    label=str(ai.intent.predict([text])[0])
    results.append([label,(time.perf_counter()-start)*1000])
print(json.dumps(results))"""
res=subprocess.check_output(["docker","compose","exec","-T","ai","python","-c",script],input=json.dumps(texts),text=True)
svm=report(*map(list,zip(*json.loads(res))))
print("SVM",svm["accuracy"],flush=True)
base=f"http://127.0.0.1:{args.port}/api/"
def infer(text):
    payload=dict(model=args.model,stream=False,keep_alive="20m",options=dict(temperature=0,seed=42,num_ctx=1024,num_predict=32,num_thread=2),
        messages=[dict(role="system",content="Classify one support ticket by its primary request. Access: identity, login, permissions, invites. Billing: charges, invoices, payments, subscriptions. Technical: broken behavior or outages. General: feature questions, how-to, suggestions. Return the label as JSON."),
                  dict(role="user",content=text)],
        format=dict(type="object",properties={"label":{"type":"string","enum":labels}},required=["label"]))
    with urllib.request.urlopen(urllib.request.Request(base+"chat",json.dumps(payload).encode(),{"Content-Type":"application/json"}),timeout=150) as response:
        out=json.load(response)
    pred=json.loads(out["message"]["content"])["label"]
    assert pred in labels
    return pred,out["total_duration"]/1e6
infer("warmup")
results=[]
for n,text in enumerate(texts):
    results.append(infer(text))
    if (n+1)%20==0:print("LLM",n+1,flush=True)
llm=report(*map(list,zip(*results)))
metadata=json.load(urllib.request.urlopen(base+"tags"))["models"]
digest=next(m["digest"] for m in metadata if m["name"]==args.model)
out=dict(n=len(texts),dataset_sha256=hashlib.sha256((root/"cases.txt").read_text(encoding='utf-8').encode()).hexdigest(),model_digest=digest,models={"TF-IDF + LinearSVC":svm,args.model:llm})
(root/"results.json").write_text(json.dumps(out,indent=2)+"\n")
print("LLM accuracy",llm["accuracy"])