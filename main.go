package main

import (
	"fmt"
	"log"

	"github.com/edwrdq/no8ams/internal/mdc"
)

func main() {
	courses := []mdc.Course{
		{Subject: "MAC", Number: "2313"},
		{Subject: "STA", Number: "2023"},
		{Subject: "ENC", Number: "1102"},
	}

	all, err := mdc.FetchAll("2273", courses)
	if err != nil {
		log.Fatal(err)
	}
	for i, secs := range all {
		fmt.Printf("%s %s: %d sections\n", courses[i].Subject, courses[i].Number, len(secs))
	}

	prefs := mdc.Prefs{
		EarliestStart:  9 * 60,
		LatestEnd:      17 * 60,
		MaxClassLength: 110,
		MaxDaySpan:     6 * 60,
		Campuses:       []string{"West"},
	}
	filtered := mdc.Filter(all, prefs)
	for i, secs := range filtered {
		fmt.Printf("%s %s: %d of %d sections left\n",
			courses[i].Subject, courses[i].Number, len(secs), len(all[i]))
	}

	schedules, truncated := mdc.Combine(filtered, prefs, 50000)
	fmt.Println("conflict-free schedules:", len(schedules), "truncated:", truncated)
}
