package mdc

import "testing"

func sec(days string, start, end int) Section {
	d, _ := parseDays(days)
	return Section{Meet: Meeting{Days: d, Start: start, End: end}}
}

func TestConflicts(t *testing.T) {
	tests := []struct {
		name string
		a, b Section
		want bool
	}{
		{"same time same days", sec("MoWe", 600, 700), sec("MoWe", 600, 700), true},
		{"overlap partway", sec("MoWe", 600, 700), sec("We", 650, 750), true},
		{"back to back", sec("TuTh", 600, 700), sec("TuTh", 700, 800), false},
		{"different days", sec("MoWe", 600, 700), sec("TuTh", 600, 700), false},
		{"TBA never conflicts", Section{}, sec("MoWe", 600, 700), false},
		{"one contains the other", sec("Fr", 600, 900), sec("Fr", 700, 800), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Conflicts(tc.a, tc.b); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
