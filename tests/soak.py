"""Bounded synthetic workload for staging.yaml only. No configurable remote target."""
import argparse,collections,http.client,json,math,ssl,subprocess,sys,time,uuid
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from playwright.sync_api import sync_playwright
args=argparse.ArgumentParser()
args.add_argument("--seconds",type=int,default=600,choices=[90,360,600])
args.add_argument("--clients",type=int,choices=[8,16,24],default=8)
args.add_argument("--label",choices=["before","after","check"])
opts=args.parse_args()
seconds=opts.seconds
clients=opts.clients
origin="https://localhost:9443"
def compose(*args):
    return subprocess.check_output(["docker","compose","-f","staging.yaml",*args],text=True).strip()
ca=compose("exec","-T","fixture","cat","/certs/test.pem")
tls=ssl.create_default_context(cadata=ca)
class Local(http.client.HTTPSConnection):
    def connect(self):
        import socket
        self.sock=self._context.wrap_socket(socket.create_connection(("127.0.0.1",9443),timeout=12),server_hostname="localhost")
with sync_playwright() as p:
    b=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None,args=["--host-resolver-rules=MAP issuer.test 127.0.0.1","--no-proxy-server"])
    ctx=b.new_context(ignore_https_errors=True)
    page=ctx.new_page()
    page.goto(origin)
    page.get_by_text("Sign in with your organization").click()
    page.get_by_role("button",name="New ticket").wait_for()
    assert ctx.request.get(origin+"/api/summary").json()["counts"]["Open"]>=5000
    cookie=next(c["value"] for c in ctx.cookies() if c["name"]=="__Host-session")
    b.close()
run=uuid.uuid4().hex
if opts.label:
    compose("exec","-T","db","psql","-U","postgres","-c","SELECT pg_stat_statements_reset()")
events=[]
created=[]
def client(i):
    conn=Local("localhost",9443,context=tls)
    n=0
    while time.perf_counter()-start<seconds:
        then=time.perf_counter()
        kind="list"
        url="/api/tickets?offset="+str(((n+i)*7%50)*100)
        headers={"Cookie":"__Host-session="+cookie,"Origin":origin,"Content-Type":"application/json"}
        data=None
        if i==0 and n%12==0:
            kind="create"
            url="/api/tickets"
            data=json.dumps(dict(Action="create",Subject="Invoice lookup",Customer=run))
            headers["Idempotency-Key"]=run+"-"+str(n)
        elif n%6==1:kind,url="summary","/api/summary"
        elif n%12==5:kind,url="search","/api/tickets?q=Sample%20100001"
        auth=read=pool=0
        late=False
        try:
            conn.request("POST" if data else "GET",url,data,headers)
            with conn.getresponse() as res:
                timing=res.getheader("Server-Timing")
                if timing:
                    auth,read=[float(x.split("=")[1]) for x in timing.split(",")]
                    pool=int(res.getheader("X-Profile-Pool"))
                    late=res.getheader("X-Profile-Late")=="true"
                result=json.load(res)
                ok=res.status==200 and ({"list":lambda:len(result)==100,"search":lambda:len(result)==1,"summary":lambda:result["counts"]["Open"]>=5000,"create":lambda:isinstance(result,int)}[kind]())
                if ok and data:created.append(result)
        except Exception as e:
            conn.close()
            ok=False
        events.append((int(then-start),kind,round((time.perf_counter()-then)*1000,2),ok,auth,read,pool,late))
        n+=1
        time.sleep(.25)
    conn.close()
def stats(rows):
    values=sorted(v[2] for v in rows)
    return dict(requests=len(rows),errors=sum(not v[3] for v in rows),**{"p"+str(q):values[math.ceil(len(rows)*q/100)-1] for q in (50,95,99)}) if values else {}
diagnose=opts.label=="check"
if diagnose:
    import threading
    guest=subprocess.Popen(["docker","compose","-f","staging.yaml","exec","-T","ai","python","-u","-c",Path(__file__).with_name("probe_guest.py").read_text()],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
    assert guest.stdout.readline().strip()=="ready"
    sent=time.time()
    guest.stdin.write(str(seconds)+"\n")
    guest.stdin.flush()
    clock=float(guest.stdout.readline())
    received=time.time()
    host_gaps=[]
    def heartbeat():
        while time.perf_counter()-start<seconds:
            t=time.perf_counter()
            time.sleep(.025)
            if time.perf_counter()-t>.1:
                host_gaps.append([round(t-start,3),round(time.perf_counter()-start,3)])
start=time.perf_counter()
if diagnose:
    monitor=threading.Thread(target=heartbeat)
    monitor.start()
with ThreadPoolExecutor(clients) as pool:
    jobs=[pool.submit(client,i) for i in range(clients)]
    while not all(j.done() for j in jobs):
        time.sleep(15)
        print(round(time.perf_counter()-start),stats(events.copy()),flush=True)
    for j in jobs:j.result()
if diagnose:
    monitor.join()
    sample=json.loads(guest.stdout.readline())
    assert guest.wait()==0
    def rel(t):return round(t-clock,3)
    sample.update(start_sync_seconds=round(received-sent,3),host_gaps=host_gaps,
        guest_duration=rel(sample["finished"]),
        client_slow=[(t,k,lat) for t,k,lat,*_ in events if lat>=500])
    sample["slow"]=[[n,rel(a),rel(b)] for n,a,b in sample["slow"]]
    Path("tests/results/probe-results.json").write_text(json.dumps(sample,indent=2))
for _ in range(10):
    count=int(compose("exec","-T","db","psql","-U","postgres","-Atc","SELECT count(*) FROM tickets WHERE body->>'Customer'='"+run+"' AND body->>'Status'='Open' AND body->>'Intent' IS NOT NULL"))
    if count==len(created):break
    time.sleep(2)
summary=dict(seconds=seconds,clients=clients,overall=stats(events),created=len(created),completed=count,by_type={k:stats([e for e in events if e[1]==k]) for k in ("list","summary","search","create")},minutes=[stats([e for e in events if e[0]//60==m]) for m in range(math.ceil(seconds/60))])
if opts.label:
    def percentiles(values):
        v=sorted(values)
        return {str(q):round(v[math.ceil(len(v)*q/100)-1],3) for q in (50,95,99,100)} if v else {}
    profile={}
    for kind in ("list","summary","search"):
        rows=[x for x in events if x[1]==kind]
        slow=[x for x in rows if x[2]>=500]
        profile[kind]=dict(auth_ms=percentiles([x[4] for x in rows]),
            query_and_scan_ms=percentiles([x[5] for x in rows]),
            residual_ms=percentiles([max(0,x[2]-x[4]-x[5]) for x in rows]),
            pool_wait_overlap=sum(x[6]>0 for x in rows),slow=len(slow),
            slow_with_timer_lag=sum(x[7] for x in slow),slow_with_pool_wait=sum(x[6]>0 for x in slow))
    summary["profile"]=profile
    summary["worst"] = sorted(events,key=lambda e:e[2],reverse=True)[:15]
    sql="""SELECT coalesce(json_agg(s),'[]') FROM
      (SELECT left(query,90) AS statement,calls,round(mean_exec_time::numeric,3) AS mean_ms,
      round(max_exec_time::numeric,3) AS max_ms,shared_blks_hit,shared_blks_read,temp_blks_written
      FROM pg_stat_statements WHERE userid=(SELECT oid FROM pg_roles WHERE rolname='ops_app')
      ORDER BY total_exec_time DESC LIMIT 12) s"""
    summary["postgres"]=json.loads(compose("exec","-T","db","psql","-U","postgres","-Atc",sql))
print(summary["overall"],len(created),count)
Path("tests/results/soak-"+(opts.label or str(seconds))+".json").write_text(json.dumps(summary,indent=2))
assert count==len(created)>0 and summary["overall"]["errors"]==0 and summary["overall"]["p95"]<500


