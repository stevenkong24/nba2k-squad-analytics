package discord

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
)

const (
	longestText  = 1900 // Discord takes 2,000 characters, and the code block around the text needs some
	longestName  = 8    // in the table, so a row fits on a phone
	mostRecords  = 3
	labelWidth   = 15
	notAvailable = "—"
)

// recordValues writes the value of each record worth telling.
var recordValues = map[string]string{
	"points": "%.0f points", "rebounds": "%.0f rebounds", "assists": "%.0f assists", "steals": "%.0f steals", "blocks": "%.0f blocks",
	"three_made": "%.0f threes", "fgm": "%.0f field goals", analytics.GameScoreKey: "%.1f Game Score",
	"matchup_plus_minus": "%+.0f matchup +/-", "fg_pct": "%.0f%% FG",
}

// Text writes a session's recap for a code block. It only formats numbers of the report.
func Text(d analytics.SessionDetail, names reports.Names, zone *time.Location) string {
	name := func(id string) string {
		if n := clean(names.Players[id]); n != "" {
			return n
		}
		return "Unknown player"
	}
	title := fmt.Sprintf("🏀 %s: %d–%d", d.Start.In(zone).Format("Monday, January 2"), d.Wins, d.Losses)
	best := row("Best line", entries(d, d.Best, name)) + row("Toughest line", entries(d, d.Worst, name))
	// Most important last: a text that is too long loses parts from the front of this list.
	records, lineup, awards, more, table, games := row("Records", recordsOf(d, name)), row("Main lineup", lineupOf(d, name)), awardsOf(d, name),
		tableOf(d, name, false, moreColumns), tableOf(d, name, true, mainColumns), gamesOf(d)
	for _, part := range []*string{nil, &records, &lineup, &more, &awards, &table, &games} {
		if part != nil {
			*part = ""
		}
		var blocks []string
		for _, b := range []string{title + "\n" + games, table, more, awards, best, lineup + records} {
			if b = strings.TrimRight(b, "\n"); b != "" {
				blocks = append(blocks, b)
			}
		}
		if text := strings.Join(blocks, "\n\n"); utf8.RuneCountInString(text) <= longestText {
			return text
		}
	}
	return string([]rune(title + "\n\n" + best)[:longestText])
}

// clean keeps a name on one line and inside the code block.
func clean(name string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(name, "`", "'")), " ")
}

// row writes a label with one item on each line, or nothing without items.
func row(label string, items []string) string {
	var b strings.Builder
	for _, item := range items {
		fmt.Fprintf(&b, "%-*s%s\n", labelWidth, label, item)
		label = ""
	}
	return b.String()
}

func gamesOf(d analytics.SessionDetail) string {
	out := make([]string, len(d.Results))
	for i, r := range d.Results {
		result := "L"
		if r.Won {
			result = "W"
		}
		out[i] = fmt.Sprintf("%s %d–%d", result, r.Scored, r.Conceded)
		if r.EndedEarly {
			out[i] += " (ended early)"
		}
	}
	return strings.Join(out, " · ")
}

// column is one average in a table. A percentage has scale 100.
type column struct {
	label, key, format string
	width              int
	scale              float64
}

// Two tables, because one with every column would be too wide for a phone.
var (
	mainColumns = []column{{"PTS", "points", "%.1f", 5, 1}, {"REB", "rebounds", "%.1f", 5, 1}, {"AST", "assists", "%.1f", 5, 1},
		{"FG%", "fg_pct", "%.0f", 4, 100}, {"3P%", "three_pct", "%.0f", 4, 100}}
	moreColumns = []column{{"STL", "steals", "%.1f", 5, 1}, {"BLK", "blocks", "%.1f", 5, 1}, {"TO", "turnovers", "%.1f", 5, 1},
		{"eFG%", "efg_pct", "%.0f", 5, 100}, {"TS%", "ts_pct", "%.0f", 5, 100}}
)

// tableOf writes each player's averages, after the number of games when that is asked for.
func tableOf(d analytics.SessionDetail, name func(string) string, games bool, columns []column) string {
	if len(d.Players) == 0 {
		return ""
	}
	width := len("Player")
	for _, p := range d.Players {
		width = max(width, min(longestName, utf8.RuneCountInString(name(p.PlayerID))))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%-*s", width, "Player")
	if games {
		fmt.Fprintf(&b, "%2s", "G")
	}
	for _, c := range columns {
		fmt.Fprintf(&b, "%*s", c.width, c.label)
	}
	b.WriteByte('\n')
	for _, p := range d.Players {
		short := []rune(name(p.PlayerID))
		if len(short) > longestName {
			short = append(short[:longestName-1], '…')
		}
		fmt.Fprintf(&b, "%-*s", width, string(short))
		if games {
			fmt.Fprintf(&b, "%2d", p.Games)
		}
		for _, c := range columns {
			value := notAvailable
			if v := p.Metrics[c.key].Value; v != nil {
				value = fmt.Sprintf(c.format, *v*c.scale)
			}
			fmt.Fprintf(&b, "%*s", c.width, value)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func awardsOf(d analytics.SessionDetail, name func(string) string) string {
	labels := map[string]string{"player": "Player", "scorer": "Top scorer", "matchup": "Matchup +/-", "improved": "Most improved"}
	formats := map[string]string{"player": "%.1f Game Score", "scorer": "%.1f points a game", "matchup": "%+.1f a game", "improved": "%+.1f Game Score on earlier games"}
	out := ""
	for _, a := range d.Awards {
		var items []string
		for _, w := range a.Winners {
			item := name(w.PlayerID) + " · " + fmt.Sprintf(formats[a.Key], w.Value)
			if w.Assumed > 0 {
				item += fmt.Sprintf(" (%d of %d assumed)", w.Assumed, w.Games)
			}
			items = append(items, item)
		}
		out += row(labels[a.Key], items)
	}
	return out
}

// entries writes the lines that hold the best or worst Game Score, which exists only when every count is recorded.
func entries(d analytics.SessionDetail, list []analytics.RecordEntry, name func(string) string) []string {
	var out []string
	for _, e := range list {
		i := slices.IndexFunc(d.Lines, func(l analytics.GameLine) bool { return l.GameID == e.GameID && l.PlayerID == e.PlayerID })
		if i < 0 {
			continue
		}
		l := d.Lines[i].Line
		var parts []string
		for _, s := range []struct {
			value  *int
			unit   string
			always bool
		}{{l.Pts, "pts", true}, {l.Reb, "reb", true}, {l.Ast, "ast", true}, {l.Stl, "stl", false}, {l.Blk, "blk", false}, {l.Tov, "TO", false}} {
			if s.value != nil && (s.always || *s.value > 0) {
				parts = append(parts, fmt.Sprintf("%d %s", *s.value, s.unit))
			}
		}
		if l.FGM != nil && l.FGA != nil {
			parts = append(parts, fmt.Sprintf("%d/%d FG", *l.FGM, *l.FGA))
		}
		// Two games of one player can have the same line.
		if item := name(e.PlayerID) + " · " + strings.Join(parts, ", "); !slices.Contains(out, item) {
			out = append(out, item)
		}
	}
	return out
}

func lineupOf(d analytics.SessionDetail, name func(string) string) []string {
	if len(d.Lineups) == 0 {
		return nil
	}
	l := slices.MaxFunc(d.Lineups, func(a, b analytics.SessionLineup) int {
		return cmp.Or(cmp.Compare(a.Games, b.Games), cmp.Compare(a.Wins, b.Wins))
	})
	members := make([]string, len(l.Members))
	for i, m := range l.Members {
		members[i] = strings.TrimSpace(name(m.PlayerID) + " " + m.Position)
	}
	return []string{fmt.Sprintf("%s · %d–%d", strings.Join(members, ", "), l.Wins, l.Games-l.Wins)}
}

// recordsOf names first places. Low points and records of nothing, such as 0 blocks, are left out.
func recordsOf(d analytics.SessionDetail, name func(string) string) []string {
	var out []string
	for _, r := range d.Records {
		format := recordValues[r.Key]
		if r.Kind != "fame" || r.Place != 1 || r.Value <= 0 || format == "" {
			continue
		}
		value := r.Value
		if r.Key == "fg_pct" {
			value *= 100
		}
		// Two games of one player can share a record.
		if item := name(r.PlayerID) + " · " + fmt.Sprintf(format, value) + ", 1st all-time"; !slices.Contains(out, item) {
			out = append(out, item)
		}
	}
	if more := len(out) - mostRecords; more > 0 {
		out = append(out[:mostRecords], fmt.Sprintf("and %d more", more))
	}
	return out
}
