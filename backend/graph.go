package main

import (
	"fmt"
	"regexp"
	"strings"
)

type Node struct {
	ID, Kind, Value string
	After           []string
	X, Y            float64
}

var validID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

func validate(nodes []Node) error {
	if len(nodes) > 32 {
		return fmt.Errorf("maximum 32 steps")
	}
	steps := []Step{{Name: "start"}}
	for _, n := range nodes {
		if !validID.MatchString(n.ID) || len(n.After) == 0 || len(n.After) > 32 {
			return fmt.Errorf("connect every node to a predecessor")
		}
		switch n.Kind {
		case "Match", "Except":
			switch n.Value {
			case "Billing", "Access", "Technical", "General", "High", "Medium", "Refund":
			default:
				return fmt.Errorf("select a valid condition")
			}
		case "Assign":
			if strings.TrimSpace(n.Value) == "" || len(n.Value) > 100 {
				return fmt.Errorf("enter an assignee")
			}
		case "Escalate", "Join":
		default:
			return fmt.Errorf("unsupported action")
		}
		steps = append(steps, Step{Name: n.ID, After: n.After})
	}
	_, e := plan(steps)
	return e
}

// Each branch writes its own result. Fold effects in stable topological order after all branches finish.
func route(t *Ticket) error {
	nodes := t.Rule.Nodes
	if err := validate(nodes); err != nil {
		return err
	}
	active := make([]bool, len(nodes)+1)
	active[0] = true
	ids := map[string]int{"start": 0}
	for i, n := range nodes {
		ids[n.ID] = i + 1
	}
	steps := []Step{{"start", nil, func() error { return nil }}}
	for i, n := range nodes {
		steps = append(steps, Step{n.ID, n.After, func() error {
			on := n.Kind == "Join"
			for _, p := range n.After {
				if n.Kind == "Join" {
					on = on && active[ids[p]]
				} else {
					on = on || active[ids[p]]
				}
			}
			match := n.Value == t.Priority || n.Value == t.Intent || (n.Value == "Refund" && t.Cents > 0)
			if n.Kind == "Match" {
				on = on && match
			}
			if n.Kind == "Except" {
				on = on && !match
			}
			active[i+1] = on
			return nil
		}})
	}
	if e := execute(steps); e != nil {
		return e
	}
	levels, _ := plan(steps)
	for _, batch := range levels {
		for _, s := range batch {
			i := ids[s.Name]
			if i == 0 {
				continue
			}
			n := nodes[i-1]
			state := "skipped"
			if active[i] {
				state = "ran"
				switch n.Kind {
				case "Assign":
					t.Owner = n.Value
				case "Escalate":
					t.Status = "Escalated"
					t.Priority = "High"
				}
			}
			t.Trace = append(t.Trace, n.Kind+" "+n.Value+" · "+state)
		}
	}
	return nil
}
