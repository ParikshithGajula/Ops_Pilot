import React, { useState, useEffect } from "react";
import {
  ReactFlow,
  Background,
  Controls,
  MarkerType,
  addEdge,
  useNodesState,
  useEdgesState,
  Node,
  Edge,
  Position,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
type Step = {
  ID: string;
  Kind: string;
  After: string[];
  Value: string;
  X: number;
  Y: number;
};
const kinds = ["Match", "Except", "Assign", "Escalate", "Join"];
const values = [
  "Billing",
  "Access",
  "Technical",
  "General",
  "High",
  "Medium",
  "Refund",
];
const root: Node = {
  id: "start",
  position: { x: 24, y: 125 },
  type: "input",
  sourcePosition: Position.Right,
  data: { label: "Ticket triaged" },
  deletable: false,
};
function node(s: Step): Node {
  return {
    id: s.ID,
    position: { x: s.X, y: s.Y },
    sourcePosition: Position.Right,
    targetPosition: Position.Left,
    data: { kind: s.Kind, value: s.Value, label: s.Kind + " " + s.Value },
  };
}
export default function Designer({
  auth,
  demo,
}: {
  auth: string;
  demo?: boolean;
}) {
  const [nodes, N, changeN] = useNodesState<Node>([root]),
    [edges, F, changeF] = useEdgesState<Edge>([]);
  const [id, I] = useState("start"),
    [msg, M] = useState("Loading…"),
    [delay, D] = useState(0),
    [loaded, L] = useState(false),
    [notes, A] = useState<string[]>([]);
  const headers = { Authorization: "Bearer " + auth };
  const selected = nodes.find((n) => n.id === id) || root;
  useEffect(() => {
    fetch("/api/rule", { headers })
      .then((r) => r.json())
      .then((v) => {
        let steps: Step[] = v.Nodes || [];
        if (!steps.length && v.Match) {
          steps = [
            {
              ID: "condition",
              Kind: "Match",
              After: ["start"],
              Value: v.Match,
              X: 225,
              Y: 125,
            },
            {
              ID: "owner",
              Kind: "Assign",
              After: ["condition"],
              Value: v.Owner,
              X: 435,
              Y: 125,
            },
          ];
          if (v.Escalate)
            steps.push({
              ID: "urgent",
              Kind: "Escalate",
              After: ["owner"],
              Value: "",
              X: 635,
              Y: 125,
            });
        }
        N([root, ...steps.map(node)]);
        F(
          steps.flatMap((s) =>
            s.After.map((source) => ({
              id: source + ":" + s.ID,
              source,
              target: s.ID,
            })),
          ),
        );
        D(v.Delay);
        L(true);
        M("");
      })
      .catch(() => M("Unable to load workflow"));
    fetch("/api/notifications", { headers })
      .then((r) => r.json())
      .then(A)
      .catch(() => M("Unable to fetch notifications"));
  }, [auth]);
  function add(kind: string) {
    let source = selected.id,
      target = crypto.randomUUID();
    let s = node({
      ID: target,
      Kind: kind,
      Value:
        kind === "Assign"
          ? "Alex Kim"
          : kind === "Match" || kind === "Except"
            ? "Billing"
            : "",
      After: [source],
      X: selected.position.x + 210,
      Y:
        selected.position.y +
        edges.filter((e) => e.source === source).length * 90,
    });
    N([...nodes, s]);
    F([...edges, { id: source + ":" + target, source, target }]);
    I(target);
    M("Unsaved changes");
  }
  function edit(v: string) {
    N(
      nodes.map((n) =>
        n.id === id
          ? {
              ...n,
              data: { ...n.data, value: v, label: n.data.kind + " " + v },
            }
          : n,
      ),
    );
    M("Unsaved changes");
  }
  async function save() {
    const Nodes = nodes
      .filter((n) => n.id !== "start")
      .map((n) => ({
        ID: n.id,
        Kind: n.data.kind,
        Value: n.data.value,
        X: n.position.x,
        Y: n.position.y,
        After: edges.filter((e) => e.target === n.id).map((e) => e.source),
      }));
    try {
      let r = await fetch("/api/rule", {
        method: "POST",
        headers,
        body: JSON.stringify({ Nodes, Delay: delay }),
      });
      M(r.ok ? "Published for new tickets" : await r.text());
    } catch {
      M("Unable to publish");
    }
  }
  return (
    <article className="designer">
      <div className="row">
        <h3>Ticket routing</h3>
        <button className="primary" disabled={!loaded} onClick={save}>
          Publish workflow
        </button>
      </div>
      <p>
        Select a step to add a branch. Drag between handles to connect steps.
        Select an edge and press Delete to disconnect.
      </p>
      <div className="tools">
        {kinds.map((k) => (
          <button disabled={!loaded} key={k} onClick={() => add(k)}>
            + {k}
          </button>
        ))}
        {!demo && (
          <label>
            Delay (s){" "}
            <input
              type="number"
              min="0"
              max="86400"
              value={delay}
              onChange={(e) => D(+e.target.value)}
            />
          </label>
        )}
      </div>
      <div style={{ height: 350, background: "#f6faf9" }}>
        <ReactFlow
          nodes={nodes.map((n) => ({
            ...n,
            className: n.id === selected.id ? "chosen" : "",
          }))}
          edges={edges}
          onNodesChange={changeN}
          onEdgesChange={changeF}
          onNodeClick={(_, n) => I(n.id)}
          onConnect={(c) => F(addEdge(c, edges))}
          defaultEdgeOptions={{
            type: "smoothstep",
            markerEnd: { type: MarkerType.ArrowClosed },
          }}
          deleteKeyCode={["Delete", "Backspace"]}
          minZoom={0.2}
        >
          <Background />
          <Controls showInteractive={false} />
        </ReactFlow>
      </div>
      <div className="tools">
        <b>{String(selected.data.kind || "Ticket triaged")}</b>
        {["Match", "Except"].includes(String(selected.data.kind)) && (
          <select
            aria-label="Condition"
            value={String(selected.data.value)}
            onChange={(e) => edit(e.target.value)}
          >
            {values.map((v) => (
              <option key={v}>{v}</option>
            ))}
          </select>
        )}
        {selected.data.kind === "Assign" && (
          <input
            aria-label="Assignee"
            value={String(selected.data.value)}
            onChange={(e) => edit(e.target.value)}
          />
        )}
        {selected.id !== "start" && (
          <button
            onClick={() => {
              N(nodes.filter((n) => n.id !== id));
              F(edges.filter((e) => e.source !== id && e.target !== id));
              I("start");
            }}
          >
            Remove step
          </button>
        )}
        <output>{msg}</output>
      </div>
      <p>
        Join requires every incoming branch. Other steps accept any active
        input. Refunds always require admin approval.
      </p>
      {!demo && <Recurring auth={auth} />}
      <details>
        <summary>Recent notifications ({notes.length})</summary>
        {notes.map((n, i) => (
          <p key={i}>{n}</p>
        ))}
      </details>
    </article>
  );
}

function Recurring({ auth }: { auth: string }) {
  const [form, set] = useState({ Subject: "", Minutes: 0, Next: 0 });
  const [message, notify] = useState("");
  const [ready, loaded] = useState(false);
  const headers = { Authorization: "Bearer " + auth };
  useEffect(() => {
    fetch("/api/schedule", { headers })
      .then((r) => {
        if (!r.ok) throw Error();
        return r.json();
      })
      .then((x) => {
        set(x);
        loaded(true);
      })
      .catch(() => notify("Could not load schedule"));
  }, [auth]);
  async function save(Minutes: number) {
    try {
      const r = await fetch("/api/schedule", {
        method: "POST",
        headers,
        body: JSON.stringify({ Subject: form.Subject, Minutes }),
      });
      if (!r.ok) {
        notify(await r.text());
        return;
      }
      set(await r.json());
      notify(Minutes ? "Schedule enabled" : "Schedule paused");
    } catch {
      notify("Could not save schedule");
    }
  }
  return (
    <details className="repeat">
      <summary>Recurring workflow · {form.Next ? "Active" : "Paused"}</summary>
      <p>
        Automatically create a review ticket using the published workflow.
        Saving resets the next run.
      </p>
      <form
        className="tools"
        onSubmit={(e) => {
          e.preventDefault();
          save(form.Minutes || 60);
        }}
      >
        <label>
          Review subject{" "}
          <input
            required
            maxLength={200}
            value={form.Subject}
            onChange={(e) => set({ ...form, Subject: e.target.value })}
          />
        </label>
        <label>
          Every (minutes){" "}
          <input
            type="number"
            min={1}
            max={43200}
            required
            value={form.Minutes || 60}
            onChange={(e) => set({ ...form, Minutes: Number(e.target.value) })}
          />
        </label>
        <button disabled={!ready}>Save schedule</button>
        {!!form.Next && (
          <button type="button" onClick={() => save(0)}>
            Pause schedule
          </button>
        )}
        <output>{message}</output>
      </form>
      {!!form.Next && (
        <p>
          Next run at save time · {new Date(form.Next * 1000).toLocaleString()}
        </p>
      )}
    </details>
  );
}
