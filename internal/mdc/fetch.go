package mdc

import (
	"errors"
	"fmt"
	"os"
	"sync"
)

type Course struct {
	Subject string
	Number  string
}

func FetchCourse(term string, c Course) ([]Section, error) {
	client, err := New()
	if err != nil {
		return nil, err
	}
	doc, err := client.Open()
	if err != nil {
		return nil, fmt.Errorf("%s %s: open: %w", c.Subject, c.Number, err)
	}
	doc, err = client.SetTerm(doc, term)
	if err != nil {
		return nil, fmt.Errorf("%s %s: term: %w", c.Subject, c.Number, err)
	}
	doc, err = client.Search(doc, c.Subject, c.Number)
	if err != nil {
		return nil, fmt.Errorf("%s %s: search: %w", c.Subject, c.Number, err)
	}

	secs := ParseSections(doc)

	if len(secs) == 0 {
		html, _ := doc.Html()
		os.WriteFile("testdata/"+c.Subject+c.Number+".html", []byte(html), 0o644)
		return nil, fmt.Errorf("%s %s: no sections found (closed, or not offered offered this term?)", c.Subject, c.Number)
	}
	for i := range secs {
		secs[i].Class = c.Subject + " " + c.Number
	}
	return secs, nil
}

func FetchAll(term string, courses []Course) ([][]Section, error) {
	out := make([][]Section, len(courses))
	errs := make([]error, len(courses))

	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)

	for i, c := range courses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i], errs[i] = FetchCourse(term, c)
		}()
	}
	wg.Wait()

	return out, errors.Join(errs...)
}
