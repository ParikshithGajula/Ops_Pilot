"""Local-only validation of SQL pagination, filtering and dashboard counts."""
import sys, uuid
from playwright.sync_api import sync_playwright, expect
base = "https://localhost:9443"
with sync_playwright() as p:
    b = p.chromium.launch(channel="msedge" if sys.platform == "win32" else None,
        args=["--host-resolver-rules=MAP issuer.test 127.0.0.1", "--no-proxy-server"])
    ctx = b.new_context(ignore_https_errors=True)
    page = ctx.new_page()
    page.goto(base)
    page.get_by_text("Sign in with your organization").click()
    expect(page.get_by_role("button",name="New ticket")).to_be_visible(timeout=20000)

    def get(path="tickets", **params):
        res = ctx.request.get(base+"/api/"+path, params=params)
        assert res.ok, res.status
        return res.json()

    def change(payload):
        res = ctx.request.post(base+"/api/tickets", data=payload,
            headers={"Origin":base, "Idempotency-Key":uuid.uuid4().hex})
        assert res.ok, res.status
        return res.json()

    first = get()
    last = get(offset=4900)
    assert [x["ID"] for x in first] == list(range(104999,104899,-1))
    assert [x["ID"] for x in last] == list(range(100099,99999,-1))
    assert all("Rule" not in x and "Key" not in x for x in first+last)
    assert len(get(q="sAmPle 100001",status="Open")) == 1
    assert get(q="Sample 100001",status="Resolved") == []
    assert get(id=100001)[0]["Customer"] == "Sample 100001"
    tag = uuid.uuid4().hex[:8]
    ticket = change(dict(Action="create", Customer=tag+" !_%", Subject="Invoice lookup"))
    expect(page.get_by_role("button",name="Tickets",exact=True)).to_be_visible()
    import time
    for _ in range(60):
        if get(id=ticket)[0]["Status"] == "Open":
            break
        time.sleep(.5)
    else:
        raise AssertionError("Triage did not finish")
    assert get(q=tag+" !_%")[0]["ID"] == ticket
    assert len(get(q="%")) == 1
    assert len(get(q="_")) == 1
    before = get("summary")
    change(dict(Action="resolve",ID=ticket))
    after = get("summary")
    assert after["counts"]["Open"] == before["counts"]["Open"]-1
    assert after["counts"]["Resolved"] == before["counts"].get("Resolved",0)+1
    assert before["days"] == after["days"]
    assert get(status="Resolved",q=tag)[0]["ID"] == ticket
    b.close()
    print("PASS page order, projection, filter combinations, literal search and current dashboard totals")