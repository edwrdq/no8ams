package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/edwrdq/no8ams/internal/mdc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type CourseArg struct {
	Subject string `json:"subject" jsonschema:"three-letter MDC subject code such as MAC"`
	Number  string `json:"number" jsonschema:"course number such as 2313"`
}

type BuildArgs struct {
	Courses       []CourseArg `json:"courses" jsonschema:"the courses to fit into one schedule (1 to 6)"`
	Term          string      `json:"term,omitempty" jsonschema:"MDC term code, defaults to 2273 which is Spring 2027"`
	EarliestStart string      `json:"earliest_start,omitempty" jsonschema:"no class starts before this time, 24-hour HH:MM such as 09:00"`
	LatestEnd     string      `json:"latest_end,omitempty" jsonschema:"no class ends after this time, 24-hour HH:MM such as 17:00"`
	MaxClassMins  int         `json:"max_class_minutes,omitempty" jsonschema:"longest allowed single class meeting in minutes"`
	MaxDayMins    int         `json:"max_day_minutes,omitempty" jsonschema:"longest allowed stretch per day from first class start to last class end, in minutes"`
	Campuses      []string    `json:"campuses,omitempty" jsonschema:"only these campuses, such as West or Kendall. Online sections always pass"`
	Limit         int         `json:"limit,omitempty" jsonschema:"how many schedules to return, default 5 and max 10"`
	GapPreference string      `json:"gap_preference,omitempty" jsonschema:"short = minimize waiting between classes, long = want time on campus between classes, any = no preference"`
	DayPreference string      `json:"day_preference,omitempty" jsonschema:"fewer = fewest days on campus, more = spread classes over more days, any = no preference"`
}

type SectionOut struct {
	Class      string `json:"class"`
	Section    string `json:"section"`
	ClassNbr   string `json:"class_number"`
	Days       string `json:"days"`
	Start      string `json:"start"`
	End        string `json:"end"`
	Room       string `json:"room"`
	Instructor string `json:"instructor"`
}

type ScheduleOut struct {
	Days     int          `json:"days_on_campus"`
	GapMins  int          `json:"gap_minutes"`
	Earliest string       `json:"earliest_start"`
	Latest   string       `json:"latest_end"`
	Sections []SectionOut `json:"sections"`
}

type Result struct {
	SectionsFound  map[string]int `json:"sections_found"`
	SectionsLeft   map[string]int `json:"sections_left_after_preferences"`
	TotalSchedules int            `json:"total_schedules"`
	Truncated      bool           `json:"truncated"`
	Schedules      []ScheduleOut  `json:"schedules"`
}

var (
	subjectRe = regexp.MustCompile(`^[A-Z]{3}$`)
	numberRe  = regexp.MustCompile(`^[0-9]{4}[A-Z]?$`)
)

func parseClock(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, fmt.Errorf("bad time %q, use 24-hour HH:MM", s)
	}
	return t.Hour()*60 + t.Minute(), nil
}

func clock(mins int) string {
	return fmt.Sprintf("%02d:%02d", mins/60, mins%60)
}

func weight(pref string, unit int) (int, error) {
	switch pref {
	case "short", "fewer":
		return unit, nil
	case "long", "more":
		return -unit, nil
	case "", "any":
		return 0, nil
	}
	return 0, fmt.Errorf("bad preference %q: use short, long, fewer, more or any", pref)
}

func buildSchedules(ctx context.Context, req *mcp.CallToolRequest, a BuildArgs) (*mcp.CallToolResult, any, error) {
	if n := len(a.Courses); n == 0 || n > 6 {
		return nil, nil, fmt.Errorf("give between 1 and 6 courses")
	}
	courses := make([]mdc.Course, len(a.Courses))
	for i, c := range a.Courses {
		if !subjectRe.MatchString(c.Subject) || !numberRe.MatchString(c.Number) {
			return nil, nil, fmt.Errorf("bad course %q %q: subject is 3 capital letters, number like 2313", c.Subject, c.Number)
		}
		courses[i] = mdc.Course{Subject: c.Subject, Number: c.Number}
	}

	earliest, err := parseClock(a.EarliestStart)
	if err != nil {
		return nil, nil, err
	}
	latest, err := parseClock(a.LatestEnd)
	if err != nil {
		return nil, nil, err
	}
	term := a.Term
	if term == "" {
		term = "2273"
	}
	limit := a.Limit
	if limit <= 0 || limit > 10 {
		limit = 5
	}

	gapW, err := weight(a.GapPreference, 1)
	if err != nil {
		return nil, nil, err
	}
	dayW, err := weight(a.DayPreference, 100)
	if err != nil {
		return nil, nil, err
	}

	prefs := mdc.Prefs{
		EarliestStart:  earliest,
		LatestEnd:      latest,
		MaxClassLength: a.MaxClassMins,
		MaxDaySpan:     a.MaxDayMins,
		Campuses:       a.Campuses,
	}

	all, err := mdc.FetchAll(term, courses)
	if err != nil {
		return nil, nil, err
	}
	filtered := mdc.Filter(all, prefs)
	schedules, truncated := mdc.Combine(filtered, prefs, 50000)

	res := Result{
		SectionsFound:  map[string]int{},
		SectionsLeft:   map[string]int{},
		TotalSchedules: len(schedules),
		Truncated:      truncated,
	}
	for i, c := range courses {
		name := c.Subject + " " + c.Number
		res.SectionsFound[name] = len(all[i])
		res.SectionsLeft[name] = len(filtered[i])
	}
	for _, r := range mdc.Rank(schedules, dayW, gapW, limit) {
		var out []SectionOut
		for _, s := range r.Sections {
			days := s.Days
			if len(s.Meet.Days) == 0 {
				days = "online/TBA"
			}
			out = append(out, SectionOut{s.Class, s.Section, s.Nbr, s.Days, s.Start, s.End, s.Room, s.Instructor})
		}
		res.Schedules = append(res.Schedules, ScheduleOut{
			Days:     r.Stats.Days,
			GapMins:  r.Stats.GapMins,
			Earliest: clock(r.Stats.Earliest),
			Latest:   clock(r.Stats.Latest),
			Sections: out,
		})
	}

	b, err := json.MarshalIndent(res, "", " ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, nil, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "no8ams", Version: "0.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name: "build_schedules",
		Description: "Build conflict-free class schedules at Miami Dade College from a list of courses. " +
			"Read-only: it never registers for classes. It only searches currently OPEN sections. " +
			"The result shows how many sections each course had before and after the preferences, " +
			"so if a course drops to 0 you can suggest loosening a preference. " +
			"Schedules come back ranked by gap_preference and day_preference, with stats for each. " +
			"If the user wants long gaps between classes, also set max_day_minutes so a day does not have a huge hole in it. " +
			"If truncated is true, more valid schedules exist than were searched, so ask the user to tighten preferences.",
	}, buildSchedules)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
