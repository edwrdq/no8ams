package mdc

import "testing"

func TestCombineSkipsConflicts(t *testing.T) {
	a1 := sec("MoWe", 600, 700)
	a2 := sec("TuTh", 600, 700)
	b1 := sec("MoWe", 650, 750)

	got, _ := Combine([][]Section{{a1, a2}, {b1}}, Prefs{}, 1000)
	if len(got) != 1 {
		t.Fatalf("got %d schedules, want 1", len(got))
	}
}

func TestCombineNoConflicts(t *testing.T) {
	a := []Section{sec("Mo", 600, 700), sec("Tu", 600, 700)}
	b := []Section{sec("We", 600, 700), sec("Th", 600, 700), sec("Fr", 600, 700)}

	got, _ := Combine([][]Section{a, b}, Prefs{}, 1000)
	if len(got) != 6 {
		t.Fatalf("got %d schedules, want 6 (2 x 3)", len(got))
	}
}

func TestCombineCap(t *testing.T) {
	a := []Section{sec("Mo", 600, 700), sec("Tu", 600, 700)}
	b := []Section{sec("We", 600, 700), sec("Th", 600, 700), sec("Fr", 600, 700)}

	got, truncated := Combine([][]Section{a, b}, Prefs{}, 4)
	if len(got) != 4 || !truncated {
		t.Fatalf("max 4: got %d, truncated %v; want 4, true", len(got), truncated)
	}

	got, truncated = Combine([][]Section{a, b}, Prefs{}, 6)
	if len(got) != 6 || truncated {
		t.Fatalf("max 6: got %d, truncated %v; want 6, false", len(got), truncated)
	}
}
