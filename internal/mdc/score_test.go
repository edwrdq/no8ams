package mdc

import (
	"testing"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name string
		sch  []Section
		want Stats
	}{
		{"single class", []Section{sec("Mo", 540, 600)}, Stats{1, 0, 540, 600}},
		{"same-day gap", []Section{sec("Mo", 540, 600), sec("Mo", 630, 690)}, Stats{1, 30, 540, 690}},
		{"different days no gap", []Section{sec("Mo", 540, 600), sec("Tu", 630, 690)}, Stats{2, 0, 540, 690}},
		{"multi-day section", []Section{sec("MoWe", 540, 600), sec("We", 660, 720)}, Stats{2, 60, 540, 720}},
		{"online ignored", []Section{sec("", 0, 0), sec("Mo", 540, 600)}, Stats{1, 0, 540, 600}},
		{"all online", []Section{sec("", 0, 0)}, Stats{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Analyze(tt.sch)
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRankPreference(t *testing.T) {
	tight := []Section{sec("Mo", 540, 600), sec("Mo", 600, 660)}
	loose := []Section{sec("Mo", 540, 600), sec("Mo", 720, 780)}
	both := [][]Section{loose, tight}

	got := Rank(both, 0, 1, 0)
	if got[0].Stats.GapMins != 0 {
		t.Fatalf("gaps cost points: first gap = %d, want 0", got[0].Stats.GapMins)
	}
	got = Rank(both, 0, -1, 0)
	if got[0].Stats.GapMins != 120 {
		t.Fatalf("gaps earn points: first gap = %d, want 120", got[0].Stats.GapMins)
	}
	got = Rank(both, 0, 1, 1)
	if len(got) != 1 {
		t.Fatalf("n=1: got %d results, want 1", len(got))
	}
}
