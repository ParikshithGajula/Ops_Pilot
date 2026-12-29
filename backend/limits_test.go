package main

import (
	"net/http/httptest"
	"testing"
)

func TestRateBoundary(t *testing.T) {
	r := httptest.NewRequest("POST", "/api/session", nil)
	for i := 0; i < 60; i++ {
		if !allowed(r) {
			t.Fatal("early throttle")
		}
	}
	if allowed(r) {
		t.Fatal("missing throttle")
	}
	r.RemoteAddr = "192.0.2.7:1234"
	if !allowed(r) {
		t.Fatal("unrelated client blocked")
	}
}
