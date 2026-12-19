package mdc

import "testing"

func at(room, days string, start, end int) Section {
	s := sec(days, start, end)
	s.Room = room
	return s
}

func TestAllowed(t *testing.T) {
	base := Prefs{EarliestStart: 540, LatestEnd: 1020, Campuses: []string{"West"}}

	tests := []struct {
		name string
		s    Section
		p    Prefs
		want bool
	}{
		{"7am blocked", at("West-Bldg 2", "MoWe", 420, 520), base, false},
		{"exactly 9am ok", at("West-Bldg 2", "MoWe", 540, 640), base, true},

		{"ends exactly 5pm ok", at("West-Bldg 2", "MoWe", 900, 1020), base, true},
		{"ends 5:01pm blocked", at("West-Bldg 2", "MoWe", 900, 1021), base, false},
		{"evening class blocked", at("West-Bldg 2", "MoWe", 1190, 1290), base, false},
		{"no LatestEnd means no limit", at("West-Bldg 2", "MoWe", 1190, 1290),
			Prefs{EarliestStart: 540, Campuses: []string{"West"}}, true},

		{"online ok", Section{Room: "TBA"}, base, true},
		{"TBA room with times ok", at("TBA", "TuTh", 600, 700), base, true},

		{"other campus blocked", at("Kendall-Bldg 3", "TuTh", 600, 700), base, false},
		{"no campus preference", at("Kendall-Bldg 3", "TuTh", 600, 700),
			Prefs{EarliestStart: 540}, true},
		{"either of two campuses", at("Kendall-Bldg 3", "TuTh", 600, 700),
			Prefs{Campuses: []string{"West", "Kendall"}}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Allowed(tc.s, tc.p); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFilterKeepsCoursePositions(t *testing.T) {
	p := Prefs{EarliestStart: 540}
	courses := [][]Section{
		{at("West-Bldg 2", "Mo", 420, 520), at("West-Bldg 2", "Mo", 600, 700)},
		{at("West-Bldg 2", "Tu", 420, 520)},
	}

	got := Filter(courses, p)

	if len(got) != 2 {
		t.Fatalf("got %d courses, want2 (positions must be preserved)", len(got))
	}
	if len(got[0]) != 1 {
		t.Errorf("course 0: got %d sections, want 1", len(got[0]))
	}
	if len(got[1]) != 0 {
		t.Errorf("course 1: got %d sections, want 0", len(got[1]))
	}
}
