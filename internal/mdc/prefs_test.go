package mdc

import "testing"

func TestAllowed(t *testing.T) {
	prefs := Prefs{EarliestStart: 540, Campuses: []string{"West"}}

	tests := []struct {
		name string
		s    Section
		p    Prefs
		want bool
	}{
		{"7am blocked", Section{Room: "West-Bldg 2", Meet: sec("MoWe", 420, 520).Meet}, prefs, false},
		{"exactly 9am ok", Section{Room: "West-Bldg 2", Meet: sec("MoWe", 540, 640).Meet}, prefs, true},
		{"online ok", Section{Room: "TBA"}, prefs, true},
		{"other campus blocked", Section{Room: "Kendall-Bldg 3", Meet: sec("TuTh", 600, 700).Meet}, prefs, false},
		{"no campus preference", Section{Room: "Kendall-Bldg 3", Meet: sec("TuTh", 600, 700).Meet}, Prefs{EarliestStart: 540}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Allowed(tc.s, tc.p); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
