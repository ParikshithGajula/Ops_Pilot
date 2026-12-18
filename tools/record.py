"""Build the two-minute silent, captioned product tour from the offline React demo."""
import sys,subprocess,pathlib,shutil,os
from playwright.sync_api import sync_playwright,expect
root=pathlib.Path(__file__).resolve().parents[1]
os.chdir(root)
sys.path.insert(0,str(root/".cache/media"))
import imageio_ffmpeg
ff=imageio_ffmpeg.get_ffmpeg_exe()
out=root/".cache/tour"
out.mkdir(parents=True,exist_ok=True)
frames=[]
with sync_playwright() as p:
    b=p.chromium.launch(channel="msedge" if sys.platform=="win32" else None)
    page=b.new_page(viewport={"width":1440,"height":1012})
    page.set_default_timeout(10000)
    page.goto((root/"dist-demo/index.html").as_uri())
    expect(page.locator("tbody tr")).to_have_count(6)
    page.add_style_tag(content="""aside {height:900px!important}.shade{bottom:112px!important;z-index:50}.dialog{max-height:860px!important}
#caption{box-sizing:border-box;z-index:9999;position:fixed;left:0;bottom:0;width:100%;height:112px;background:#11262e;color:white;padding:20px 44px;font:600 25px 'Segoe UI',sans-serif;display:flex;align-items:center;gap:32px}
#caption b{letter-spacing:1.5px;color:#77e7d2;font-size:16px;min-width:180px} #caption i{position:absolute;bottom:0;left:0;background:#47cfba;height:5px;border-radius:0}
[data-focus]{outline:3px solid #11baa1!important;outline-offset:4px}""")
    page.evaluate("""()=>{let c=document.createElement('div');c.id='caption';c.innerHTML='<b></b><div></div><i></i>';document.body.append(c)}""")
    def button(s):return page.get_by_role("button",name=s,exact=True)
    def scene(title,description,target=None):
        n=len(frames)+1
        page.evaluate("""([n,t,d])=>{document.querySelectorAll('[data-focus]').forEach(e=>e.removeAttribute('data-focus'));const c=document.querySelector('#caption');c.firstChild.textContent=String(n).padStart(2,'0')+'   /   '+t;c.children[1].textContent=d;c.lastChild.style.width=(5*n)+'%'}""",[n,title,description])
        if target is not None:
            target.evaluate("e=>e.setAttribute('data-focus','')")
        page.wait_for_timeout(450)
        file=out/f"frame{n:02}.png"
        page.screenshot(path=file)
        frames.append(file)
    scene("OPSPILOT","Follow a duplicate charge from the first report to an approved refund.")
    scene("INBOX","Four refunds are waiting for review. The dashboard tracks volume and ticket status.",page.locator(".cards button").nth(2))
    button("Tickets").click()
    scene("QUEUE","The team can check priority, owner and time left before the service deadline.",page.locator("table thead"))
    search=page.get_by_placeholder("Search tickets")
    search.fill("Webhook")
    expect(page.locator("tbody tr").first).to_contain_text("Webhook")
    scene("SEARCH","Search by issue, customer or assignee to narrow the queue.",search)
    button("Workflows").click()
    expect(page.locator(".react-flow__node")).to_have_count(6)
    scene("WORKFLOWS","A routing graph separates billing issues from other support requests.")
    page.get_by_text("Match Billing",exact=True).first.click()
    scene("BRANCH","The top branch runs when triage identifies a billing issue.",page.get_by_label("Condition"))
    page.get_by_text("Assign Alex Kim",exact=True).first.click()
    scene("ASSIGN","Select the assignment step to change who handles billing.",page.get_by_label("Assignee"))
    page.get_by_label("Assignee").fill("Mira Patel")
    scene("EDIT","New billing tickets will go to Mira Patel. Existing tickets keep their original rules.",page.get_by_label("Assignee"))
    button("Publish workflow").click()
    expect(page.get_by_text("Published for new tickets")).to_be_visible()
    scene("PUBLISH","The editor validates dependencies before saving the workflow.",page.locator(".designer output").first)
    button("New ticket").click()
    page.locator("[name=customer]").fill("Maya Shah")
    scene("INTAKE","Maya reports that her annual plan was charged twice.",page.locator("[name=customer]"))
    page.locator("[name=subject]").fill("Duplicate charge on annual plan")
    page.locator("[name=amount]").fill("49")
    scene("PAYMENT","A simulated $49 refund will require an administrator’s decision.",page.locator("[name=amount]"))
    button("Create ticket").click()
    dialog=page.locator(".dialog")
    expect(dialog).to_contain_text("Captured")
    scene("TRIAGE","The ticket is high priority and has entered the approval queue.",dialog.locator("em").first)
    expect(dialog.locator("select")).to_have_value("Mira Patel")
    scene("ROUTING","The new rule assigned the ticket to Mira. The trace shows skipped branches, too.",dialog.get_by_text("Assign Mira Patel · ran",exact=True))
    scene("REVIEW","The handbook suggests a safe reply. No message is sent automatically.",dialog.locator("blockquote"))
    scene("CONTROL","Only a human can approve or reject a refund in this workflow.",dialog.locator(".actions"))
    dialog.locator(".actions button").first.click()
    expect(dialog).to_contain_text("Refunded")
    scene("DECISION","Approval changes the payment to Refunded and resolves the ticket.",dialog.locator("em").first)
    scene("AUDIT","The activity log preserves the decision and earlier routing history.",dialog.get_by_text("Activity",exact=True))
    dialog.locator("button").first.click()
    button("Tickets").click()
    search.fill("Maya Shah")
    expect(page.locator("tbody tr")).to_have_count(1)
    scene("VERIFY","Search confirms Maya’s ticket is resolved and still assigned to Mira.",page.locator("tbody tr").first)
    button("Overview").click()
    scene("RESULT","The dashboard reflects the new ticket. Try the same flow in the public demo.",page.locator(".cards button").last)
    scene("EXPLORE","Explore the Go engine, tests and benchmarks at github.com/ParikshithGajula/Ops_Pilot")
    b.close()
assert len(frames)==20
(out/"list.txt").write_text("".join(f"file '{f.name}'\nduration 6\n" for f in frames)+f"file '{frames[-1].name}'\n")
subprocess.run([ff,"-loglevel","error","-y","-f","concat","-safe","0","-i",str(out/"list.txt"),"-vf","fps=12,fade=in:d=0.4,fade=out:st=119:d=1","-t","120","-c:v","libx264","-threads","2","-preset","veryfast","-crf","19","-pix_fmt","yuv420p","-movflags","+faststart","docs/walkthrough.mp4"],check=True)
print("20 captioned scenes, 120 seconds")
