import json, time, uuid, hashlib, hmac, pathlib, statistics
from concurrent.futures import ThreadPoolExecutor
from urllib.request import urlopen, Request
from urllib.error import HTTPError

base="http://127.0.0.1:8090"
config=dict(x.split("=",1) for x in pathlib.Path(".env").read_text().splitlines() if "=" in x)
def call(path="/api/tickets",data=None,token="",headers=None,expected=200):
    req=Request(base+path, None if data is None else json.dumps(data).encode(),
                {"Authorization":"Bearer "+token,"Content-Type":"application/json",**(headers or {})})
    try:
        with urlopen(req,timeout=30) as r:
            assert r.status==expected
            return json.load(r)
    except HTTPError as e:
        assert e.code==expected,(path,e.code,e.read())

def login(k):
    return call("/api/session",{"Key":config[k+"_KEY"]})

def run():
    admin,agent,north=map(login,["ADMIN","AGENT","NORTH"])
    call(expected=401)
    call("/api/session",{"Key":"demo"},expected=401)
    old=call("/api/rule",token=admin)
    rule=dict(Match="Billing",Owner="Alex Kim",Delay=1,Escalate=True)
    call("/api/rule",rule,agent,expected=403)
    call("/api/rule",rule,admin)
    def read(i):
        return next(t for t in call(token=admin) if t["ID"]==i)
    def wait(i):
        for _ in range(90):
            t=read(i)
            if t["Status"]!="Queued":return t
            time.sleep(.5)
        raise TimeoutError()
    try:
        payload=dict(Action="create",Customer="Integration",Subject="Urgent duplicate charge refund",Cents=500)
        headers={"Idempotency-Key":uuid.uuid4().hex}
        with ThreadPoolExecutor(8) as pool:
            ids=list(pool.map(lambda _:call(data=payload,token=admin,headers=headers),range(12)))
        assert len(set(ids))==1
        i=ids[0]
        call(data=dict(payload,Cents=600),token=admin,headers=headers,expected=409)
        assert not any(t["ID"]==i for t in call(token=north))
        t=wait(i)
        assert (t["Status"],t["Owner"],t["Priority"],t["Intent"])==("Approval","Alex Kim","High","Billing"),t
        approval=dict(Action="approve",ID=i)
        call(data=approval,token=north,expected=404)
        call(data=approval,token=agent,expected=409)
        call(data=approval,token=admin)
        call(data=approval,token=admin,expected=409)
        assert read(i)["Payment"]=="Refunded"
        event=dict(Event=uuid.uuid4().hex,Customer="Demo",Subject="Refund payment",Cents=800)
        ts=str(int(time.time()))
        signature=hmac.new(config["WEBHOOK_SECRET"].encode(),(ts+"."+json.dumps(event)).encode(),hashlib.sha256).hexdigest()
        call("/hooks/payment",event,expected=401)
        h={"X-Timestamp":ts,"X-Signature":signature}
        j=call("/hooks/payment",event,headers=h)
        assert call("/hooks/payment",event,headers=h)==j
        assert wait(j)["Status"]=="Approval"
        for a in ["reject","start","escalate","resolve"]:
            call(data=dict(Action=a,ID=j),token=admin)
        assert any(x.startswith("#"+str(j)+" ") for x in call("/api/notifications",token=agent))
        print("PASS tenant isolation, authentication, scheduled routing, approval, replay, webhook, notifications")
    finally:
        call("/api/rule",old,admin)
    def measure(_):
        start=time.perf_counter()
        call(token=admin)
        return (time.perf_counter()-start)*1000
    start=time.perf_counter()
    with ThreadPoolExecutor(8) as pool:
        values=sorted(pool.map(measure,range(100)))
    print("100 inbox GETs / 8 workers: %.1f req/s, %.1f ms p95"%(100/(time.perf_counter()-start),values[94]))
if __name__=="__main__":run()