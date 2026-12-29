from playwright.sync_api import sync_playwright, expect
from smoke import base,config
import sys
with sync_playwright() as p:
    b=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None)
    page=b.new_page()
    errors=[]
    page.on("pageerror",lambda e: errors.append(str(e)))
    page.goto(base)
    page.locator('[name=key]').fill(config["ADMIN_KEY"])
    def click(name):
        page.get_by_role("button",name=name,exact=True).click()
    click("Sign in")
    click("Workflows")
    expect(page.get_by_text("Ticket routing")).to_be_visible()
    click("New ticket")
    for name,value in dict(customer="Browser test",subject="Webhook delivery failed",amount="23").items():
        page.locator('[name='+name+']').fill(value)
    click("Create ticket")
    expect(page.locator("blockquote")).to_contain_text("handbook",timeout=35000)
    page.locator(".actions button").first.click()
    expect(page.locator(".dialog")).to_contain_text("Refunded")
    page.locator(".dialog > button").first.click()
    click("Sign out")
    expect(page.get_by_text("Sign in")).to_be_visible()
    assert not errors,errors
    b.close()
    print("PASS browser lifecycle")
