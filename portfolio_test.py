"""Exercise the browser-only portfolio build without any real workspace data."""
import pathlib,sys
from playwright.sync_api import sync_playwright,expect
url=sys.argv[1] if len(sys.argv)>1 else pathlib.Path("dist-demo/index.html").resolve().as_uri()
with sync_playwright() as p:
    b=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None)
    page=b.new_page(viewport={"width":1440,"height":900})
    errors=[]
    page.on("pageerror",lambda e:errors.append(str(e)))
    page.goto(url)
    expect(page.locator(".preview")).to_be_visible(timeout=15000)
    expect(page.locator("tbody tr")).to_have_count(6)
    def click(label):
        page.get_by_role("button",name=label,exact=True).click()
    click("Review a $49 refund")
    expect(page.locator(".dialog")).to_contain_text("$49.00")
    page.locator(".actions button").first.click()
    expect(page.locator(".dialog")).to_contain_text("Refunded")
    page.locator(".dialog > button").first.click()
    click("Workflows")
    expect(page.locator(".react-flow__node")).to_have_count(6)
    click("+ Match")
    click("Publish workflow")
    expect(page.get_by_text("Published for new tickets")).to_be_visible()
    click("New ticket")
    for name,value in dict(customer="Maya Shah",subject="Duplicate charge on the annual plan",amount="49").items():
        page.locator("[name="+name+"]").fill(value)
    click("Create ticket")
    expect(page.locator(".dialog")).to_contain_text("Captured")
    page.locator(".actions button").first.click()
    expect(page.locator(".dialog")).to_contain_text("Refunded")
    page.locator(".dialog > button").first.click()
    click("Tickets")
    page.get_by_placeholder("Search tickets").fill("Maya Shah")
    expect(page.locator("tbody tr")).to_have_count(1)
    click("Reset demo")
    expect(page.locator("tbody tr")).to_have_count(6)
    assert not errors,errors
    b.close()
    print("PASS public preview, workflow, simulated refund, search and reset")