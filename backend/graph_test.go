package main

import "testing"

func TestRouting(t *testing.T) {
	for _, bad := range [][]Node{{{ID: "a", Kind: "Escalate", After: []string{"a"}}}, {{ID: "a", Kind: "Refund", After: []string{"start"}}}, {{ID: "a", Kind: "Escalate"}}} {
		if validate(bad) == nil {
			t.Fatal("invalid graph")
		}
	}
	v := Ticket{Intent: "Billing", Priority: "Medium"}
	v.Rule.Nodes = []Node{{ID: "a", Kind: "Match", Value: "Billing", After: []string{"start"}}, {ID: "b", Kind: "Assign", Value: "Alex", After: []string{"a"}}, {ID: "c", Kind: "Except", Value: "Billing", After: []string{"start"}}, {ID: "d", Kind: "Join", After: []string{"b", "c"}}, {ID: "e", Kind: "Escalate", After: []string{"d"}}}
	if route(&v) != nil || v.Owner != "Alex" || v.Priority != "Medium" || len(v.Trace) != 5 {
		t.Fatal(v)
	}
}
