package mdc

import "testing"

func TestCombineSkipsConflicts(t *testing.T) {
	a1 := sec("MoWe", 600, 700)
	a2 := sec("TuTh", 600, 700)
	b1 := sec("MoWe", 650, 750)

	got := Combine([][]Section{{a1, a2}, {b1}})
	if len(got) != 1 {
		t.Fatalf("got %d schedules, want 1", len(got))
	}
}

func TestCombineNoConflicts(t *testing.T) {
	a := []Section{sec("Mo", 600, 700), sec("Tu", 600, 700)}
	b := []Section{sec("We", 600, 700), sec("Th", 600, 700), sec("Fr", 600, 700)}

	got := Combine([][]Section{a, b})
	if len(got) != 6 {
		t.Fatalf("got %d schedules, want 6 (2 x 3)", len(got))
	}
}
