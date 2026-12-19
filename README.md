# no8ams

an MCP server that builds conflict-free class schedules for MDC(miami dade college) 

you tell your AI assistant which courses you need, how you like your day (nothing before 9, your campus, etc.), and no8ams pulls the search, excluding sections that dont match 

read-only, never logs in or registers you 

![alt text](image.png)

## why an MCP 

- it cant be a cli tool since there is judgement in it — an llm (even a super tiny local model) is better at interpreting "i hate long days", "i wanna spend longer on campus to study", etc 

## what it does 

 - scrapes MDC's peoplesoft class search (defaults to spring 2027)
 - filters sections by start time, end time, longest class, longest day, and campus 
 - backtracking search over combinations that skips conflicting classes 
 - caps the search at 50k schedules, over that it reports `truncated: true` so search is like tightened
 - ranks by `gap_preference` and `day_preference`, returning stats per schedule — days on campus, gap minutes between classes, earliest start, latest end 
 - reports how many sections each course had before and after your filters were applied

## install 

you need Go 

```sh 

    git clone https://github.com/edwrdq/no8ams
    cd no8ams
    go build -o no8ams-mcp ./cmd/no8ams-mcp 
``` 
Claude Code: `claude mcp add no8ams /full/path/to/no8ams-mcp`
or a `.mcp.json` with `{"mcpServers": {"no8ams": {"command": "/full/path/to/no8ams-mcp"}}}`

any client that can launch a local command over stdio works 
i imagine you could also just... ask an agent to install it, if you prefer . only tested that route with claude desktop but it does work 

## the tool: build_schedules 

claude make me a table 

| Parameter | Type | What it does |
|---|---|---|
| `courses` | list | 1 to 6 courses, each `{subject: "MAC", number: "2313"}` |
| `term` | string | MDC term code, default `2273` (Spring 2027) |
| `earliest_start` | string | No class starts before this, 24-hour `HH:MM` (e.g. `09:00`) |
| `latest_end` | string | No class ends after this, 24-hour `HH:MM` (e.g. `17:00`) |
| `max_class_minutes` | number | Longest allowed single class meeting, in minutes |
| `max_day_minutes` | number | Longest allowed stretch per day, from first class start to last class end, in minutes |
| `campuses` | list | Only these campuses, e.g. `West`. Online sections always pass |
| `gap_preference` | string | `short` (go home between classes), `long` (time on campus between classes), or `any` |
| `day_preference` | string | `fewer` (fewest days on campus), `more` (spread out), or `any` |
| `limit` | number | How many schedules to return, default 5, max 10 |

thank you for the table 

if you want long gaps, also set max_day_minutes or a day can end up with a huge space between classes

## limits 
 - MDC only for the term you ask for 
 - open sections only 
 - sections with no meeting time (online, arranged, TBA) dont count toward days or gaps for obvious reasons 
 - reads MDC's public search, breaks if peoplesoft changes its html. feel free to make a PR if that happens or just open an issue, ill do it myself or have an agent fix 

## ai usage 

wrote the Go with claude for questions and confirmation on bugs, used claude code and opencode for testing the finished tool, transcripts in docs/