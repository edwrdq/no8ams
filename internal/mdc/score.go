package mdc

import (
	"cmp"
	"slices"
	"time"
)

type Stats struct {
	Days     int
	GapMins  int
	Earliest int
	Latest   int
}

type Ranked struct {
	Sections []Section
	Stats    Stats
	Score    int
}

func Analyze(sch []Section) Stats {
	byDay := map[time.Weekday][]Meeting{}
	var st Stats
	first := true

	for _, s := range sch {
		if len(s.Meet.Days) == 0 {
			continue
		}
		for _, d := range s.Meet.Days {
			byDay[d] = append(byDay[d], s.Meet)
		}
		if first || s.Meet.Start < st.Earliest {
			st.Earliest = s.Meet.Start
		}
		if first || s.Meet.End > st.Latest {
			st.Latest = s.Meet.End
		}
		first = false
	}

	st.Days = len(byDay)
	for _, ms := range byDay {
		slices.SortFunc(ms, func(a, b Meeting) int {
			return cmp.Compare(a.Start, b.Start)
		})
		for i := 1; i < len(ms); i++ {
			if gap := ms[i].Start - ms[i-1].End; gap > 0 {
				st.GapMins += gap
			}
		}
	}
	return st
}

func Score(st Stats, dayPenalty, gapPenalty int) int {
	return st.Days*dayPenalty + st.GapMins*gapPenalty
}

func Rank(schedules [][]Section, dayPenalty, gapPenalty, n int) []Ranked {
	out := make([]Ranked, len(schedules))
	for i, sch := range schedules {
		st := Analyze(sch)
		out[i] = Ranked{Sections: sch, Stats: st, Score: Score(st, dayPenalty, gapPenalty)}
	}
	slices.SortStableFunc(out, func(a, b Ranked) int {
		return cmp.Compare(a.Score, b.Score)
	})
	if n > 0 && n < len(out) {
		out = out[:n]
	}
	return out
}
