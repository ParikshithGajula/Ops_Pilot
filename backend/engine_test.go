package main

import (
	"sync/atomic"
	"testing"
)

func TestGraph(t *testing.T) {
	var calls atomic.Int32
	run := func() error { calls.Add(1); return nil }
	if execute([]Step{{"a", []string{"b"}, run}, {"b", []string{"a"}, run}, {"root", nil, run}}) == nil || calls.Load() != 0 {
		t.Fatal("cycle not rejected before execution")
	}
	if execute([]Step{{"join", []string{"a", "b"}, func() error {
		if calls.Load() != 2 {
			t.Error("early join")
		}
		return nil
	}}, {"a", nil, run}, {"b", nil, run}}) != nil {
		t.Fatal("valid graph failed")
	}
}
func TestSession(t *testing.T) {
	secret = []byte("01234567890123456789012345678901")

	token, e := issue("A/admin")
	if e != nil {
		t.Fatal(e)
	}
	if v, ok := verifyToken(token); !ok || v != "A/admin" {
		t.Fatal("bad claims")
	}
	if _, ok := verifyToken(token + "invalid"); ok {
		t.Fatal("invalid accepted")
	}
}
