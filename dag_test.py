from smoke import call,login,base,config
from playwright.sync_api import sync_playwright,expect
import sys,uuid,time
admin=login("ADMIN")
old=call("/api/rule",token=admin)
try:
    call("/api/rule",{"Nodes":[]},admin)
    with sync_playwright() as p:
        browser=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None)
        page=browser.new_page(viewport={"width":1500,"height":950})
        page.set_default_timeout(10000)
        page.goto(base)
        page.locator('[name=key]').fill(config["ADMIN_KEY"])
        def click(name):
            page.get_by_role("button",name=name,exact=True).click()
        click("Sign in")
        click("Workflows")
        click("+ Match")
        click("+ Assign")
        page.get_by_label("Assignee",exact=True).fill("Billing desk")
        click("+ Escalate")
        click("Publish workflow")
        expect(page.get_by_text("Published for new tickets")).to_be_visible()
        page.reload()
        click("Workflows")
        expect(page.locator(".react-flow__node")).to_have_count(4)
        expect(page.locator(".react-flow__edge")).to_have_count(3)
        click("New ticket")
        page.locator('[name=customer]').fill("DAG test")
        page.locator('[name=subject]').fill("Refund duplicate charge")
        click("Create ticket")
        expect(page.locator(".dialog")).to_contain_text("Assign Billing desk",timeout=30000)
        expect(page.locator(".dialog")).to_contain_text("Escalated")
        expect(page.locator(".dialog select")).to_have_value("Billing desk")
        browser.close()
    rule=call("/api/rule",token=admin)
    rule["Nodes"][0]["After"]=[rule["Nodes"][-1]["ID"]]
    call("/api/rule",rule,admin,expected=400)
    assert call("/api/rule",token=admin)["Nodes"][0]["After"]==["start"]
    print("PASS visual graph creation, save, reload, execution and cycle rejection")
finally:
    call("/api/rule",old,admin)
