"""Use only with staging.yaml's temporary synthetic database."""
import http.client, threading
import sys, subprocess, statistics,time,ssl,urllib.request,json
from concurrent.futures import ThreadPoolExecutor
from playwright.sync_api import sync_playwright,expect
sql="""INSERT INTO tickets(tenant,request_key,body)
SELECT 'Acme','sample-'||i,jsonb_build_object('ID',i,'Customer','Sample '||i,'Subject','Invoice lookup '||i,'Owner','Test','Tenant','Acme','Priority','Medium','Status','Open','Created',extract(epoch from now())::bigint,'History','[]'::jsonb,'Cents',0)
FROM generate_series(100000,104999) i ON CONFLICT DO NOTHING;"""
# Match each JSON ID to its relational key without changing the live sequence.
sql=sql.replace("tickets(tenant","tickets(id,tenant").replace("SELECT 'Acme'","SELECT i,'Acme'")
subprocess.run(["docker","compose","-f","staging.yaml","exec","-T","db","psql","-U","postgres","-v","ON_ERROR_STOP=1"],input=sql,text=True,check=True)
base="https://localhost:9443"
with sync_playwright() as p:
    browser=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None,args=["--host-resolver-rules=MAP issuer.test 127.0.0.1","--no-proxy-server"])
    ctx=browser.new_context(ignore_https_errors=True)
    page=ctx.new_page()
    page.goto(base)
    page.get_by_text("Sign in with your organization").click()
    page.get_by_role("button",name="Tickets",exact=True).click()
    expect(page.locator("tbody tr")).to_have_count(100)
    page.get_by_role("button",name="Next",exact=True).click()
    expect(page.locator("tbody tr").first).to_contain_text("104899")
    page.get_by_placeholder("Search tickets").fill("Sample 100001")
    expect(page.locator("tbody tr")).to_have_count(1)
    assert ctx.request.get(base+"/api/summary").json()["counts"]["Open"]>=5000
    cookie=next(x for x in ctx.cookies() if x["name"]=="__Host-session")
    tls=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    tls.check_hostname=False
    tls.verify_mode=ssl.CERT_NONE
    local=threading.local()
    def measure(i):
        url="/api/summary" if i%5==0 else "/api/tickets?offset="+str(i%50*100)
        if not hasattr(local,"conn"):
            local.conn=http.client.HTTPSConnection("127.0.0.1",9443,context=tls,timeout=25)
        start=time.perf_counter()
        local.conn.request("GET",url,headers={"Cookie":cookie["name"]+"="+cookie["value"]})
        with local.conn.getresponse() as response:
            assert response.status==200
            result=json.load(response)
            if "offset" in url:assert len(result)==100
            else:assert result["counts"]["Open"]>=5000
        return (time.perf_counter()-start)*1000
    start=time.perf_counter()
    with ThreadPoolExecutor(8) as pool:
        times=sorted(pool.map(measure,range(200)))
    print("PASS 5k inbox, search, pagination, 200 HTTPS reads, 8 clients, %.1f req/s, %.1f ms p95"%(200/(time.perf_counter()-start),times[189]))
    browser.close()
