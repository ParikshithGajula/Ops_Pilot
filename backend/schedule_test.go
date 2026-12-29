package main

import "testing"

func TestNextSlot(t *testing.T) {
	for _, pair := range [][2]int64{{99, 100}, {100, 160}, {159, 160}, {160, 220}, {321, 340}} {
		if next := nextSlot(100, pair[0], 60); next != pair[1] {
			t.Errorf("at %d got %d", pair[0], next)
		}
	}
}
