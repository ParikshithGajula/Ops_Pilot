// Static Pages demo. All mutable data is confined to this document.
import { createRoot } from "react-dom/client";
import React from "react";
import App from "../main";

type Step = {
  ID: string;
  Kind: string;
  Value: string;
  After: string[];
  X: number;
  Y: number;
};
let rule: { Nodes: Step[]; Delay: number } = {
  Delay: 0,
  Nodes: [
    {
      ID: "billing",
      Kind: "Match",
      Value: "Billing",
      After: ["start"],
      X: 245,
      Y: 70,
    },
    {
      ID: "assign",
      Kind: "Assign",
      Value: "Alex Kim",
      After: ["billing"],
      X: 460,
      Y: 70,
    },
    {
      ID: "other",
      Kind: "Except",
      Value: "Billing",
      After: ["start"],
      X: 245,
      Y: 200,
    },
    {
      ID: "desk",
      Kind: "Assign",
      Value: "Sam Rivera",
      After: ["other"],
      X: 460,
      Y: 200,
    },
    {
      ID: "urgent",
      Kind: "Escalate",
      Value: "",
      After: ["assign"],
      X: 675,
      Y: 70,
    },
  ],
};
function plan(nodes: Step[]) {
  const done = new Set(["start"]);
  const ordered: Step[] = [];
  if (
    nodes.length > 32 ||
    new Set(nodes.map((n) => n.ID)).size !== nodes.length
  )
    return null;
  while (ordered.length < nodes.length) {
    const batch = nodes.filter(
      (n) =>
        !done.has(n.ID) && n.After.length && n.After.every((x) => done.has(x)),
    );
    if (!batch.length) return null;
    batch.forEach((n) => {
      done.add(n.ID);
      ordered.push(n);
    });
  }
  return ordered;
}
const now = () => Math.floor(Date.now() / 1000);
let next = 1048;
function create(
  Subject: string,
  Customer: string,
  Cents: number,
  Created = now(),
) {
  const Intent = /invoice|refund|charge|payment|price|receipt/i.test(Subject)
    ? "Billing"
    : /login|access|password|invite/i.test(Subject)
      ? "Access"
      : /api|outage|error|timeout|webhook/i.test(Subject)
        ? "Technical"
        : "General";
  const Priority = /outage|urgent|duplicate|fail/i.test(Subject)
    ? "High"
    : "Medium";
  const t = {
    ID: ++next,
    Subject,
    Customer,
    Cents,
    Created,
    Intent,
    Priority: Priority as string,
    Tenant: "Acme",
    Owner: "Unassigned",
    Status: "Open",
    Attempts: 1,
    Sentiment: "Neutral",
    Payment: Cents ? "Captured" : "",
    History: ["Ticket created · Demo workspace"],
    Trace: [] as string[],
    Source: Intent + " handbook",
    Draft:
      Intent === "Billing"
        ? "Please share the invoice reference so we can review the charge. Never send card details."
        : "Could you share the steps you tried and the result you expected?",
  };
  const active = new Set(["start"]);
  for (const n of plan(rule.Nodes) || []) {
    const match = [Intent, Priority, Cents ? "Refund" : "-"].includes(n.Value);
    const runs =
      (n.Kind === "Join"
        ? n.After.every((x) => active.has(x))
        : n.After.some((x) => active.has(x))) &&
      (n.Kind === "Match" ? match : n.Kind === "Except" ? !match : true);
    t.Trace.push([n.Kind, n.Value, runs ? "· ran" : "· skipped"].join(" "));
    if (!runs) continue;
    active.add(n.ID);
    if (n.Kind === "Assign") t.Owner = n.Value;
    if (n.Kind === "Escalate") {
      t.Status = "Escalated";
      t.Priority = "High";
    }
  }
  if (Cents) t.Status = "Approval";
  t.History.unshift("Routing complete · " + t.Status);
  return t;
}
const samples = [
  "Duplicate charge on renewal",
  "Webhook delivery timeout",
  "Invoice for annual plan",
  "Workspace invite expired",
  "CSV export request",
  "Password reset email missing",
  "API authentication error",
  "Update billing contact",
  "Dashboard language settings",
  "Request a product walkthrough",
  "Unable to access team files",
  "Receipt for last payment",
];
const people = [
  "Mia Chen",
  "Arjun Rao",
  "Ava Clark",
  "Leo Park",
  "Nora Ellis",
  "Iris Patel",
  "Alex Silva",
  "Lena Ortiz",
  "Kai Brown",
  "Sara Kim",
  "Noah Miles",
  "Ella Reed",
];
let tickets = Array.from({ length: 42 }, (_, i) => {
  const j = 41 - i;
  const t = create(
    samples[j % 12],
    people[(j + Math.floor(j / 12)) % 12],
    j % 12 === 0 ? 4900 : 0,
    now() - Math.floor(j * j * 320) - 240,
  );
  if (!t.Cents)
    t.Status = ["Resolved", "In progress", "Open", "Open", "Resolved"][j % 5];
  return t;
}).reverse();
const reply = (obj: unknown, status = 200) =>
  new Response(typeof obj === "string" ? obj : JSON.stringify(obj), { status });
window.fetch = async (input, init) => {
  const url = new URL(String(input), "https://demo.invalid");
  const p = url.pathname,
    q = url.searchParams;
  const x = JSON.parse(String(init?.body || "{}"));
  if (p === "/api/mode") return reply({ sso: false });
  if (p === "/api/summary") {
    const counts: Record<string, number> = {},
      days: Record<string, number> = {};
    tickets.forEach((t) => {
      const day = new Date(t.Created * 1000).toISOString().slice(0, 10);
      counts[t.Status] = (counts[t.Status] || 0) + 1;
      days[day] = (days[day] || 0) + 1;
    });
    return reply({ counts, days });
  }
  if (p === "/api/notifications")
    return reply(
      tickets
        .filter((t) => ["Approval", "Escalated", "Resolved"].includes(t.Status))
        .slice(0, 10)
        .map((t) => "#" + t.ID + " · " + t.Status),
    );
  if (p === "/api/rule") {
    if (init?.method === "POST") {
      if (!plan(x.Nodes))
        return reply("Check disconnected steps or cycles", 400);
      rule = x;
    }
    return reply(rule);
  }
  if (p === "/api/tickets") {
    if (init?.method !== "POST") {
      const off = Number(q.get("offset"));
      return reply(
        tickets
          .filter(
            (t) =>
              (!q.get("id") || t.ID === Number(q.get("id"))) &&
              (!q.get("status") || t.Status === q.get("status")) &&
              [t.Subject, t.Owner, t.Customer, t.ID]
                .join(" ")
                .toLowerCase()
                .includes((q.get("q") || "").toLowerCase()),
          )
          .slice(off, off + 100),
      );
    }
    if (x.Action === "create") {
      const t = create(x.Subject, x.Customer, x.Cents);
      tickets.unshift(t);
      return reply(t.ID);
    }
    const t = tickets.find((t) => t.ID === x.ID);
    if (!t) return reply("Missing ticket", 404);
    switch (x.Action) {
      case "assign":
        t.Owner = x.Owner;
        break;
      case "resolve":
        t.Status = "Resolved";
        break;
      case "escalate":
        t.Status = "Escalated";
        t.Priority = "High";
        break;
      case "start":
        t.Status = "In progress";
        break;
      case "approve":
        t.Payment = "Refunded";
        t.Status = "Resolved";
        break;
      case "reject":
        t.Payment = "Declined";
        t.Status = "Open";
        break;
    }
    t.History.unshift(x.Action + " · " + t.Status);
    return reply(t.ID);
  }
  return reply("This feature requires the local server", 404);
};
createRoot(document.getElementById("root")!).render(<App demo />);

