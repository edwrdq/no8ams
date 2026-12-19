package mdc

import (
	"strings"
	"time"
)

type Prefs struct {
	EarliestStart  int
	LatestEnd      int
	MaxClassLength int
	MaxDaySpan     int
	Campuses       []string
}

func Allowed(s Section, p Prefs) bool {
	if len(s.Meet.Days) > 0 && s.Meet.Start < p.EarliestStart {
		return false
	}
	if len(s.Meet.Days) > 0 && p.LatestEnd > 0 && s.Meet.End > p.LatestEnd {
		return false
	}
	if len(s.Meet.Days) > 0 && p.MaxClassLength > 0 && s.Meet.End-s.Meet.Start > p.MaxClassLength {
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

func SpanOK(sch []Section, p Prefs) bool {
	if p.MaxDaySpan == 0 {
		return true
	}
	first := map[time.Weekday]int{}
	last := map[time.Weekday]int{}
	for _, s := range sch {
		for _, d := range s.Meet.Days {
			if f, ok := first[d]; !ok || s.Meet.Start < f {
				first[d] = s.Meet.Start
			}
			if s.Meet.End > last[d] {
				last[d] = s.Meet.End
			}
		}
	}
	for d, f := range first {
		if last[d]-f > p.MaxDaySpan {
			return false
		}
	}
	return true
}

func FilterSchedules(schedules [][]Section, p Prefs) [][]Section {
	var out [][]Section
	for _, s := range schedules {
		if SpanOK(s, p) {
			out = append(out, s)
		}
	}
	return out
}
