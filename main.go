package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/edwrdq/no8ams/internal/mdc"
)

func main() {
	client, err := mdc.New()
	if err != nil {
		log.Fatal(err)
	}
	doc, err := client.Open()
	if err != nil {
		log.Fatal(err)
	}

	doc, err = client.SetTerm(doc, "2273")
	if err != nil {
		log.Fatal(err)
	}
	html, err := doc.Html()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("testdata/term.html", []byte(html), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("term:", doc.Find(`select[name^="CLASS_SRCH_WRK2_STRM"] option[selected]`).Text())

	doc, err = client.Search(doc, "MAC", "2313")
	if err != nil {
		log.Fatal(err)
	}
	html, err = doc.Html()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("testdata/mac2313.html", []byte(html), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("found:", strings.Contains(doc.Text(), "class section(s) found"))

	for _, s := range mdc.ParseSections(doc) {
		fmt.Printf("%-6s %-7s %-6s %-22s %s\n",
			s.Nbr, s.Section, s.Days+" "+s.Start+"-"+s.End, s.Room, s.Instructor)
	}
}
