import Designer from "./Designer";
import React, { useState, useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  Layers,
  LayoutDashboard,
  Inbox,
  Workflow,
  ShieldCheck,
  Activity,
  Plus,
  Search,
  ChevronRight,
  CheckCircle2,
  Clock3,
  ArrowUpRight,
  KeyRound,
  TriangleAlert,
  CalendarDays,
  X,
  Sparkles,
} from "lucide-react";
import "./style.css";
type T = {
  ID: number;
  Subject: string;
  Customer: string;
  Status: string;
  Owner: string;
  Priority: string;
  Created: number;
  Cents: number;
  Payment: string;
  Intent: string;
  Sentiment: string;
  Draft: string;
  Source: string;
  Trace?: string[];
  History: string[];
  Tenant: string;
  Attempts: number;
};
const pages = ["Overview", "Tickets", "Workflows", "Approvals", "Incidents"];
const icons = [LayoutDashboard, Inbox, Workflow, ShieldCheck, Activity];
const colors = ["#19b99e", "#7275e7", "#f3ae46", "#ef756c"];
export default function App({ demo = false }: { demo?: boolean }) {
  const [token, setToken] = useState(""),
    [key, setKey] = useState(
      demo ? "local-preview" : sessionStorage.getItem("session") || "",
    ),
    [data, set] = useState<T[]>([]),
    [page, P] = useState(0),
    [q, Q] = useState(""),
    [status, S] = useState("All statuses"),
    [modal, M] = useState(0),
    [error, E] = useState(""),
    [days, D] = useState(7);
  const [stats, Stats] = useState<{
      counts: Record<string, number>;
      days: Record<string, number>;
    }>({ counts: {}, days: {} }),
    [offset, Offset] = useState(0),
    [detail, Detail] = useState<T | undefined>();
  const filter =
    page === 3
      ? "Approval"
      : page === 4
        ? "Failed"
        : status === "All statuses"
          ? ""
          : status;
  const listURL =
    "/api/tickets?" +
    new URLSearchParams({ q, status: filter, offset: String(offset) });
  const [sso, SSO] = useState<boolean | null>(null);
  useEffect(() => {
    fetch("/api/mode")
      .then((r) => r.json())
      .then((v) => {
        SSO(v.sso);
        if (v.sso) setKey(v.signedIn ? "cookie" : "");
      })
      .catch(() => E("Unable to connect"));
  }, []);
  async function signout() {
    if (demo) {
      location.reload();
      return;
    }
    const r = await fetch("/api/logout", { method: "POST", headers });
    if (!r.ok) {
      E("Logout failed");
      return;
    }
    sessionStorage.removeItem("session");
    location.reload();
  }
  const headers = { Authorization: "Bearer " + key };
  useEffect(() => {
    if (!key) return;
    let active = true;
    const controller = new AbortController();
    const options = { headers, signal: controller.signal };
    let timer: number;
    async function refresh() {
      try {
        let r = await fetch(listURL, options);
        if (r.status === 401) {
          sessionStorage.removeItem("session");
          setKey("");
          set([]);
          return;
        }
        if (!r.ok) throw Error(await r.text());
        let a = await r.json();
        if (active) set(a);
        if (modal > 0) {
          let d = await fetch("/api/tickets?id=" + modal, options);
          if (d.ok) {
            let item = (await d.json())[0];
            if (active) Detail(item);
          }
        }
        let res = await fetch("/api/summary", options);
        if (res.ok) {
          let result = await res.json();
          if (active) Stats(result);
        }
      } catch (e) {
        if (active) E(String(e));
      } finally {
        // Never overlap a slow poll with another read of the same view.
        if (active) timer = window.setTimeout(refresh, 1500);
      }
    }
    refresh();
    return () => {
      active = false;
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [key, listURL, modal]);
  async function send(Action: string, extra = {}, token = "") {
    try {
      let r = await fetch("/api/tickets", {
        method: "POST",
        headers: {
          ...headers,
          "Content-Type": "application/json",
          "Idempotency-Key": token,
        },
        body: JSON.stringify({ Action, ID: modal, ...extra }),
      });
      if (!r.ok) throw Error(await r.text());
      let id = await r.json();
      Detail(
        (await (await fetch("/api/tickets?id=" + id, { headers })).json())[0],
      );
      M(id);
      E("");
    } catch (e) {
      E(String(e));
    }
  }
  function nav(i: number, s = "All statuses") {
    P(i);
    Offset(0);
    S(s);
    Q("");
    M(0);
  }
  if (sso === null) return <p>{error || "Connecting…"}</p>;
  if (sso && !key)
    return (
      <div className="shade">
        <article className="dialog">
          <h2>OpsPilot</h2>
          <a href="/auth/login">Sign in with your organization</a>
        </article>
      </div>
    );
  if (!key)
    return (
      <div className="shade">
        <article className="dialog">
          <h2>OpsPilot</h2>
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              let f = new FormData(e.currentTarget);
              try {
                let r = await fetch("/api/session", {
                  method: "POST",
                  body: JSON.stringify({ Key: f.get("key") }),
                });
                if (!r.ok) throw Error("Check your access key");
                let value = await r.json();
                sessionStorage.setItem("session", value);
                setKey(value);
                E("");
              } catch (e) {
                E(String(e));
              }
            }}
          >
            <label>
              Workspace access key
              <input type="password" name="key" required />
            </label>
            <button className="primary">Sign in</button>
            {error}
          </form>
        </article>
      </div>
    );
  let total = Object.values(stats.counts).reduce((a, b) => a + b, 0);
  let t = detail?.ID === modal ? detail : data.find((x) => x.ID === modal),
    count = (s: string) => stats.counts[s] || 0;
  let groups = ["Open", "In progress", "Approval", "Other"],
    counts = groups.map((s) => count(s));
  counts[3] = total - counts.slice(0, 3).reduce((a, b) => a + b, 0);
  let angle = 0,
    gradient = counts
      .map((n, i) => {
        let start = angle;
        angle += (360 * n) / (total || 1);
        return colors[i] + " " + start + "deg " + angle + "deg";
      })
      .join(",");
  let dates = Array.from({ length: days }, (_, i) => {
    let d = new Date();
    d.setDate(d.getDate() + i - days + 1);
    return d;
  });
  let volumes = dates.map((d) => stats.days[d.toISOString().slice(0, 10)] || 0);
  const example = demo && page === 0
    ? data.find((ticket) => ticket.Status === "Approval" && ticket.Cents === 4900)
    : undefined;
  let filtered = data;
  let due = (x: T) =>
    Math.ceil(
      (x.Created +
        (x.Priority === "High" ? 14400 : 86400) -
        Date.now() / 1000) /
        60,
    );
  return (
    <>
      <aside>
        <h2>
          <Layers color="#51dec0" size={29} />
          OpsPilot
        </h2>
        <small>WORKSPACE</small>
        {pages.map((s, i) => {
          let Icon = icons[i];
          return (
            <button
              key={s}
              className={page === i ? "active" : ""}
              onClick={() => nav(i)}
            >
              <Icon />
              {s}
              {i === 3 && <b>{count("Approval")}</b>}
            </button>
          );
        })}
        <footer>
          <button onClick={signout}>
            <KeyRound />
            {demo ? "Reset demo" : "Sign out"}
          </button>
          <hr />
          <strong>{data[0]?.Tenant || "OpsPilot"} workspace</strong>
          <p>Operations team</p>
        </footer>
      </aside>
      <main>
        <header>
          <span>
            Workspace <ChevronRight /> <strong>{pages[page]}</strong>
          </span>
          <button className="avatar" onClick={signout}>
            OP
          </button>
        </header>
        {demo && (
          <div className="preview">
            <span>Sample tickets and simulated routing. Refresh to reset.</span>
            {example && (
              <button onClick={() => M(example.ID)}>Review a $49 refund</button>
            )}
          </div>
        )}
        <section>
          <div className="row">
            <h1>{page ? pages[page] : "Operations overview"}</h1>
            <button
              className="primary"
              onClick={() => {
                setToken(crypto.randomUUID());
                M(-1);
              }}
            >
              <Plus />
              New ticket
            </button>
          </div>
          {!page && (
            <>
              <div className="cards">
                {[
                  "Total tickets",
                  "Open tickets",
                  "Pending approval",
                  "Resolved",
                ].map((s, i) => {
                  let Icon = [Inbox, Clock3, ShieldCheck, CheckCircle2][i];
                  return (
                    <button
                      key={s}
                      onClick={() =>
                        nav(
                          [1, 1, 3, 1][i],
                          ["All statuses", "Open", "All statuses", "Resolved"][
                            i
                          ],
                        )
                      }
                    >
                      <span>
                        <Icon style={{ color: colors[[1, 0, 2, 0][i]] }} />
                        {s}
                      </span>
                      <strong>
                        {
                          [
                            total,
                            count("Open"),
                            count("Approval"),
                            count("Resolved"),
                          ][i]
                        }
                      </strong>
                      <ArrowUpRight />
                    </button>
                  );
                })}
              </div>
              <div className="charts">
                <article>
                  <div className="row">
                    <h3>Ticket volume</h3>
                    <select value={days} onChange={(e) => D(+e.target.value)}>
                      {[7, 14].map((n) => (
                        <option key={n} value={n}>
                          Last {n} days
                        </option>
                      ))}
                    </select>
                  </div>
                  <div className="plot">
                    {volumes.map((n, i) => (
                      <div key={i}>
                        <div
                          className="bar"
                          style={{
                            height: (100 * n) / Math.max(1, ...volumes) + "%",
                          }}
                        >
                          <small>{n}</small>
                        </div>
                        <label>
                          {dates[i].toLocaleDateString(
                            "en-US",
                            days === 7
                              ? { weekday: "short" }
                              : { day: "numeric" },
                          )}
                        </label>
                      </div>
                    ))}
                  </div>
                </article>
                <article>
                  <h3>Ticket status</h3>
                  <div className="ringbox">
                    <div
                      className="ring"
                      style={{
                        background: total
                          ? "conic-gradient(" + gradient + ")"
                          : "#eee",
                      }}
                    >
                      <div>
                        <strong>{total}</strong>Total
                      </div>
                    </div>
                    <div>
                      {groups.map((s, i) => (
                        <p key={s}>
                          <i style={{ background: colors[i] }} />
                          {s}
                          <b>{counts[i]}</b>
                        </p>
                      ))}
                    </div>
                  </div>
                </article>
              </div>
            </>
          )}
          {page === 2 && <Designer auth={key} demo={demo} />}
          <article className="table">
            <div className="row">
              <h3>
                {
                  [
                    "Recent tickets",
                    "All tickets",
                    "Execution history",
                    "Refund requests",
                    "Failed runs",
                  ][page]
                }
              </h3>
              {!page ? (
                <button onClick={() => nav(1)}>
                  View all <ChevronRight />
                </button>
              ) : (
                <span>
                  <Search />
                  <input
                    placeholder="Search tickets"
                    value={q}
                    onChange={(e) => {
                      Offset(0);
                      Q(e.target.value);
                    }}
                  />
                  {page < 3 && (
                    <select
                      value={status}
                      onChange={(e) => {
                        Offset(0);
                        S(e.target.value);
                      }}
                    >
                      {["All statuses", ...Object.keys(stats.counts)].map(
                        (s) => (
                          <option key={s}>{s}</option>
                        ),
                      )}
                    </select>
                  )}
                </span>
              )}
            </div>
            <table>
              <thead>
                <tr>
                  {[
                    "Ticket",
                    "Customer",
                    "Status",
                    "Priority",
                    page === 2 ? "Attempts" : "Assignee",
                    "SLA",
                  ].map((s) => (
                    <th key={s}>{s}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {filtered.slice(0, page ? undefined : 6).map((x) => (
                  <tr key={x.ID} onClick={() => M(x.ID)}>
                    <td>
                      <button>
                        #{x.ID}　{x.Subject}
                      </button>
                    </td>
                    <td>{x.Customer}</td>
                    <td>
                      <em className={x.Status.split(" ")[0]}>{x.Status}</em>
                    </td>
                    <td>
                      <i
                        style={{
                          background:
                            x.Priority === "High"
                              ? colors[3]
                              : x.Priority === "Low"
                                ? colors[0]
                                : colors[2],
                        }}
                      />
                      {x.Priority}
                    </td>
                    <td>{page === 2 ? x.Attempts : x.Owner}</td>
                    <td>
                      {x.Status === "Resolved"
                        ? "—"
                        : due(x) <= 0
                          ? "Overdue"
                          : due(x) + "m"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {page > 0 && (offset > 0 || data.length === 100) && (
              <div className="tools">
                <button disabled={!offset} onClick={() => Offset(offset - 100)}>
                  Previous
                </button>
                Page {1 + offset / 100}
                <button
                  disabled={data.length < 100}
                  onClick={() => Offset(offset + 100)}
                >
                  Next
                </button>
              </div>
            )}
            {!filtered.length && (
              <p style={{ padding: 20 }}>No matching tickets</p>
            )}
          </article>
        </section>
      </main>
      {modal !== 0 && (
        <div className="shade" onClick={() => M(0)}>
          <article className="dialog" onClick={(e) => e.stopPropagation()}>
            <button style={{ float: "right" }} onClick={() => M(0)}>
              <X />
            </button>
            {modal < 0 ? (
              <form
                key={modal}
                data-token={token}
                onSubmit={(e) => {
                  e.preventDefault();
                  let f = new FormData(e.currentTarget);
                  if (modal === -2) {
                    sessionStorage.removeItem("session");
                    location.reload();
                    return;
                  }
                  send(
                    "create",
                    {
                      Subject: f.get("subject"),
                      Customer: f.get("customer"),
                      Cents: Math.round(Number(f.get("amount")) * 100),
                    },
                    e.currentTarget.dataset.token,
                  );
                }}
              >
                <h2>{modal === -2 ? "Workspace access" : "New ticket"}</h2>
                {modal === -2 ? (
                  <label>
                    Workspace key
                    <input required type="password" name="key" />
                  </label>
                ) : (
                  <>
                    <label>
                      Customer
                      <input required name="customer" />
                    </label>
                    <label>
                      Issue
                      <input
                        required
                        name="subject"
                        placeholder="Describe the issue"
                      />
                    </label>
                    <label>
                      Simulated refund in USD (optional)
                      <input
                        name="amount"
                        type="number"
                        step=".01"
                        min=".01"
                        max="100000"
                      />
                    </label>
                  </>
                )}
                <button className="primary">
                  {modal === -2 ? "Switch" : "Create ticket"}
                </button>
              </form>
            ) : (
              t && (
                <>
                  <small>
                    #{t.ID} · {t.Customer}
                  </small>
                  <h2>{t.Subject}</h2>
                  <em className={t.Status}>{t.Status}</em> {t.Priority} priority
                  · {t.Intent} {t.Sentiment}
                  <p>
                    Assigned to{" "}
                    <select
                      value={t.Owner}
                      onChange={(e) =>
                        send("assign", { Owner: e.target.value })
                      }
                    >
                      {[...new Set([t.Owner, "Unassigned", "Alex Kim", "Sam Rivera"])].map((s) => (
                        <option key={s}>{s}</option>
                      ))}
                    </select>
                  </p>
                  {!!t.Cents && (
                    <p>
                      Payment · ${(t.Cents / 100).toFixed(2)} · {t.Payment}
                    </p>
                  )}
                  {t.Draft && (
                    <blockquote>
                      <span>
                        <Sparkles />
                        Suggested reply
                      </span>
                      <p>{t.Draft}</p>
                      {t.Source}
                    </blockquote>
                  )}
                  <div className="actions">
                    {(t.Status === "Approval"
                      ? ["approve", "reject"]
                      : t.Status === "Failed"
                        ? ["retry"]
                        : ["Resolved", "Queued"].includes(t.Status)
                          ? []
                          : ["start", "escalate", "resolve"]
                    ).map((a) => (
                      <button
                        className="primary"
                        key={a}
                        onClick={() => send(a)}
                      >
                        {a}
                      </button>
                    ))}
                  </div>
                  {t.Trace?.map((s, i) => (
                    <p key={i}>{s}</p>
                  ))}
                  <h3>Activity</h3>
                  {t.History.map((s, i) => (
                    <p key={i}>{s}</p>
                  ))}
                </>
              )
            )}
          </article>
        </div>
      )}
      {error && (
        <button className="error" onClick={() => E("")}>
          {error}
          <X />
        </button>
      )}
    </>
  );
}
if (!document.getElementById("root")?.hasAttribute("data-preview"))
  createRoot(document.getElementById("root")!).render(<App />);

