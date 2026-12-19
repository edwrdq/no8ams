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

func TestAllowedClassLength(t *testing.T) {
	tests := []struct {
		name string
		s    Section
		p    Prefs
		want bool
	}{
		{"exactly at limit", sec("MoWe", 600, 710), Prefs{MaxClassLength: 110}, true},
		{"one minute over", sec("MoWe", 600, 711), Prefs{MaxClassLength: 110}, false},
		{"limit off", sec("MoWe", 600, 900), Prefs{}, true},
		{"online section", sec("", 0, 0), Prefs{MaxClassLength: 110}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Allowed(tt.s, tt.p); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSpanOK(t *testing.T) {
	cap6 := Prefs{MaxDaySpan: 360}
	tests := []struct {
		name string
		sch  []Section
		p    Prefs
		want bool
	}{
		{"single class", []Section{sec("Mo", 540, 600)}, cap6, true},
		{"same day exactly 360", []Section{sec("Mo", 540, 600), sec("Mo", 840, 900)}, cap6, true},
		{"same day 361", []Section{sec("Mo", 540, 600), sec("Mo", 841, 901)}, cap6, false},
		{"different days dont add up", []Section{sec("Mo", 540, 600), sec("Tu", 900, 960)}, cap6, true},
		{"multi-day section counts on each day", []Section{sec("MoWe", 540, 600), sec("We", 900, 960)}, cap6, false},
		{"online ignored", []Section{sec("", 0, 0), sec("Mo", 540, 600)}, cap6, true},
		{"cap off", []Section{sec("Mo", 0, 1400)}, Prefs{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SpanOK(tt.sch, tt.p); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
