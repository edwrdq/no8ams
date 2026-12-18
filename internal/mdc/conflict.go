package mdc

import "time"

func Conflicts(a, b Section) bool {
	if len(a.Meet.Days) == 0 || len(b.Meet.Days) == 0 {
		return false
	}
	if !shareDay(a.Meet.Days, b.Meet.Days) {
		return false
	}
	return a.Meet.Start < b.Meet.End && b.Meet.Start < a.Meet.End
}

func shareDay(a, b []time.Weekday) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}
