import json,sys,time
from playwright.sync_api import sync_playwright,expect
base="https://localhost:9443"
with sync_playwright() as p:
    b=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None,args=["--host-resolver-rules=MAP issuer.test 127.0.0.1","--no-proxy-server"])
    ctx=b.new_context(ignore_https_errors=True)
    page=ctx.new_page()
    page.set_default_timeout(15000)
    expect.set_options(timeout=15000)
    page.goto(base)
    assert ctx.request.get(base+"/api/tickets").status==401
    assert ctx.request.get(base+"/auth/callback?state=invalid").status==403
    page.get_by_text("Sign in with your organization").click()
    expect(page.get_by_role("button",name="New ticket")).to_be_visible()
    assert ctx.request.post(base+"/api/rule",headers={"Origin":"https://foreign.test"},data={}).status==403
    page.get_by_role("button",name="New ticket").click()
    for name,value in dict(customer="SSO fixture",subject="Payment refund",amount="5").items():
        page.locator('[name='+name+']').fill(value)
    page.get_by_role("button",name="Create ticket").click()
    expect(page.locator(".dialog")).to_contain_text("Captured",timeout=30000)
    ticket=ctx.request.get(base+"/api/tickets?q=SSO%20fixture").json()[0]
    assert ticket["Status"]=="Approval"
    for _ in range(20):
        receipts=ctx.request.get(base+"/receipts").json() or []
        if any(x!="retry" and json.loads(x)["ticket"]==ticket["ID"] for x in receipts):break
        time.sleep(1)
    else:raise AssertionError("no signed delivery after retry")
    page.locator(".dialog > button").first.click()
    old=ctx.cookies()
    page.get_by_role("button",name="Sign out").click()
    expect(page.get_by_text("Sign in with your organization")).to_be_visible()
    ctx.add_cookies(old)
    assert ctx.request.get(base+"/api/tickets").status==401
    b.close()
    print("PASS local OIDC, HTTPS, origin checks, signed notification retry and session revocation")

