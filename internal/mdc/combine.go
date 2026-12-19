package mdc

func Combine(courses [][]Section) [][]Section {
	var results [][]Section
	var pick func(i int, chosen []Section)

	pick = func(i int, chosen []Section) {
		if i == len(courses) {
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
	return results
}

func fits(chosen []Section, s Section) bool {
	for _, c := range chosen {
		if Conflicts(c, s) {
			return false
		}
	}
	return true
}
