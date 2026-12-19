package main

import (
	"fmt"
	"log"

	"github.com/edwrdq/no8ams/internal/mdc"
)

func main() {
	courses := []mdc.Course{
		{Subject: "MAC", Number: "2313"},
		{Subject: "PHY", Number: "2048"},
		{Subject: "ENC", Number: "1102"},
	}

	all, err := mdc.FetchAll("2273", courses)
	if err != nil {
		log.Fatal(err)
	}
	for i, secs := range all {
		fmt.Printf("%s %s: %d sections\n", courses[i].Subject, courses[i].Number, len(secs))
	}

	schedules := mdc.Combine(all)
	fmt.Println("conflict-free schedules:", len(schedules))
}
