package mdc

import (
	"fmt"
	"strings"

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
		}

		out = append(out, sec)
	}

	return out
}
