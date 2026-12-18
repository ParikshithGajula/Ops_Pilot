"""Runs inside the isolated AI container. All probes operate on the local test network."""
import json, os, sys, threading, time, http.client, psycopg

pg = psycopg.connect(os.environ["DATABASE_URL"],autocommit=True)
app = http.client.HTTPConnection("secure",8080,timeout=10)
def ping():
    app.request("GET","/api/mode")
    with app.getresponse() as r:
        assert r.status == 200
        r.read()
def sql():
    assert pg.execute("select 1").fetchone()==(1,)
ping()
sql()
samples=[]
def sample(name,func,period):
    while time.perf_counter() < end:
        at=time.time()
        start=time.perf_counter()
        try:
            func()
        except Exception:
            samples.append((name+" error",at,time.time()))
        ms=(time.perf_counter()-start)*1000
        if ms>=100:
            samples.append((name,at,time.time()))
        if period:time.sleep(period)

print("ready",flush=True)
seconds=int(input())
end=time.perf_counter()+seconds
print(time.time(),flush=True)
tasks=[threading.Thread(target=sample,args=args) for args in
       [("guest timer",lambda: time.sleep(.025),0),("SQL SELECT 1",sql,.2),("Go without DB",ping,.2)]]
for t in tasks:t.start()
for t in tasks:t.join()
print(json.dumps(dict(slow=samples,finished=time.time())))