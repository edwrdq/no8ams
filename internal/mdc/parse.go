package mdc

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Section struct {
	Class      string
	Section    string
	Nbr        string
	Days       string
	Start, End string
	Room       string
	Instructor string
	Meet       Meeting
}

type Meeting struct {
	Days       []time.Weekday
	Start, End int
}

func text(doc *goquery.Document, name string, i int) string {
	return strings.TrimSpace(doc.Find(fmt.Sprintf(`[id="%s$%d"]`, name, i)).Text())
}

func ParseSections(doc *goquery.Document) []Section {
	var out []Section
	for i := 0; ; i++ {
		nbr := doc.Find(fmt.Sprintf(`[id="MTG_CLASS_NBR$%d"]`, i))
		if nbr.Length() == 0 {
			break
		}
		sec := Section{
			Nbr:        strings.TrimSpace(nbr.Text()),
			Room:       text(doc, "MTG_ROOM", i),
			Instructor: text(doc, "MTG_INSTR", i),
		}

		if f := strings.Fields(text(doc, "MTG_CLASSNAME", i)); len(f) > 0 {
			sec.Section = f[0]
		}

		if p := strings.Fields(text(doc, "MTG_DAYTIME", i)); len(p) == 4 {
			sec.Days, sec.Start, sec.End = p[0], p[1], p[3]
			m, err := ParseMeeting(p[0], p[1], p[3])
			if err != nil {
				log.Printf("section %s: %v", sec.Nbr, err)
			} else {
				sec.Meet = m
			}
		}

		out = append(out, sec)
	}

	return out
}

var dayMap = map[string]time.Weekday{
	"Su": time.Sunday, "Mo": time.Monday, "Tu": time.Tuesday, "We": time.Wednesday, "Th": time.Thursday, "Fr": time.Friday, "Sa": time.Saturday,
}

func parseDays(s string) ([]time.Weekday, error) {
	var out []time.Weekday
	for i := 0; i+2 <= len(s); i += 2 {
		d, ok := dayMap[s[i:i+2]]
		if !ok {
			return nil, fmt.Errorf("unknown day %q in %q", s[i:i+2], s)
		}
		out = append(out, d)
	}
	return out, nil
}

func minutes(s string) (int, error) {
	t, err := time.Parse("3:04PM", s)
	if err != nil {
		return 0, fmt.Errorf("bad time %q: %w", s, err)
	}
	return t.Hour()*60 + t.Minute(), nil
}

func ParseMeeting(days, start, end string) (Meeting, error) {
	d, err := parseDays(days)
	if err != nil {
		return Meeting{}, err
	}
	s, err := minutes(start)
	if err != nil {
		return Meeting{}, err
	}
	e, err := minutes(end)
	if err != nil {
		return Meeting{}, err
	}
	return Meeting{Days: d, Start: s, End: e}, nil
}
