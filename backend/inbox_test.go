package main

import "testing"

func TestSearchPattern(t *testing.T) {
	for input, want := range map[string]string{"": "", "A_b": "%A!_b%", "100%!": "%100!%!!%", "alice": "%alice%"} {
		if got := searchPattern(input); got != want {
			t.Errorf("query %q produced %q, want %q", input, got, want)
		}
	}
}
