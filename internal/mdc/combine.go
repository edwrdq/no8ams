package mdc

func Combine(courses [][]Section, p Prefs, max int) (results [][]Section, truncated bool) {
	var pick func(i int, chosen []Section)

	pick = func(i int, chosen []Section) {
		if truncated {
			return
		}
		if i == len(courses) {
			if !SpanOK(chosen, p) {
				return
			}
			if len(results) >= max {
				truncated = true
				return
			}
			done := make([]Section, len(chosen))
			copy(done, chosen)
			results = append(results, done)
			return
		}
		for _, s := range courses[i] {
			if !fits(chosen, s) {
				continue
			}
			pick(i+1, append(chosen, s))
		}
	}

	pick(0, nil)
	return results, truncated
}

func fits(chosen []Section, s Section) bool {
	for _, c := range chosen {
		if Conflicts(c, s) {
			return false
		}
	}
	return true
}
