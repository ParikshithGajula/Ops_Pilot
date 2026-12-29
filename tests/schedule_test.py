"""Verify two real one-minute intervals in the isolated North demo workspace."""
import time,uuid
from smoke import call,login
from playwright.sync_api import sync_playwright,expect
from smoke import config,base
import sys
token=login("NORTH")
path="/api/schedule"
subject="Weekly review "+uuid.uuid4().hex[:10]
assert not call(path,token=token)["Next"],"North has an active schedule. Test on a clean workspace."
call(path,dict(Subject=subject,Minutes=1),login("AGENT"),expected=403)
call(path,dict(Subject=subject,Minutes=-1),token,expected=400)
old=call(path,token=token)
def check():
    return call("/api/tickets?q="+subject.split()[-1],token=token)
try:
    with sync_playwright() as p:
        b=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None)
        page=b.new_page()
        page.goto(base)
        page.locator("[name=key]").fill(config["NORTH_KEY"])
        page.get_by_role("button",name="Sign in").click()
        page.get_by_role("button",name="Workflows").click()
        page.locator("summary").filter(has_text="Recurring workflow").click()
        expect(page.get_by_role("button",name="Save schedule")).to_be_enabled(timeout=15000)
        page.get_by_label("Review subject").fill(subject)
        page.get_by_label("Every (minutes)").fill("1")
        page.get_by_role("button",name="Save schedule").click()
        expect(page.get_by_text("Schedule enabled")).to_be_visible()
        b.close()
    first=call(path,token=token)["Next"]
    assert first and not check()
    for n in (1,2):
        time.sleep(max(0,first+60*(n-1)-time.time()))
        for _ in range(25):
            tickets=check()
            if len(tickets)==n and all(t["Status"]=="Open" for t in tickets):break
            time.sleep(1)
        else:raise AssertionError("Expected one triaged ticket per slot")
        assert call(path,token=token)["Next"]==first+60*n
    assert not call("/api/tickets?q="+subject.split()[-1],token=login("ADMIN"))
finally:
    result=call(path,dict(Subject=old["Subject"],Minutes=0),token)
    assert result["Next"]==0
print("PASS browser configuration, two actual schedule slots, RBAC, tenant boundaries and pause")