package mdc

import (
	"strings"
)

type Prefs struct {
	EarliestStart int
	LatestEnd     int
	Campuses      []string
}

func Allowed(s Section, p Prefs) bool {
	if len(s.Meet.Days) > 0 && s.Meet.Start < p.EarliestStart {
		return false
	}
	if len(s.Meet.Days) > 0 && p.LatestEnd > 0 && s.Meet.End > p.LatestEnd {
		return false
	}

	if len(p.Campuses) == 0 {
		return true
	}
	if s.Room == "TBA" {
		return true
	}
	for _, c := range p.Campuses {
		if strings.HasPrefix(s.Room, c+"-") {
			return true
		}
	}
	return false
}

func Filter(courses [][]Section, p Prefs) [][]Section {
	out := make([][]Section, len(courses))
	for i, secs := range courses {
		for _, s := range secs {
			if Allowed(s, p) {
				out[i] = append(out[i], s)
			}
		}
	}
	return out
}
