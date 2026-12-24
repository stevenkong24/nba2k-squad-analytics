package analytics

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func start(day int) time.Time { return time.Date(2027, 1, day, 23, 30, 0, 0, time.UTC) }

func stats(pts, fga, fta, tov, reb int) Line {
	return Line{Pts: n(pts), FGA: n(fga), FTA: n(fta), Tov: n(tov), Reb: n(reb)}
}

func member(player, build, position string, l Line) Member {
	return Member{PlayerID: player, BuildID: build, Position: position, BuildPosition: "PG", Line: l,
		Guarded: Guarded{Classification: Unavailable}}
}

// season is three games of players a and b. Game 2 has c instead of b, and a plays it with another build at C.
func season() []*Game {
	guard := func(m Member, class string, rivals ...Rival) Member {
		m.Guarded = Guarded{Classification: class, Opponents: rivals}
		return m
	}
	return []*Game{
		{ID: "1", AddedAt: start(1), Won: true, Scored: 60, Conceded: 50, Ours: stats(50, 40, 10, 8, 20), Opponent: stats(50, 45, 4, 9, 30),
			Members: []Member{guard(member("a", "a1", "PG", stats(20, 16, 5, 4, 5)), Assumed, Rival{"PG", stats(10, 8, 0, 1, 3)}),
				guard(member("b", "b1", "C", stats(30, 24, 5, 4, 15)), Confirmed, Rival{"PF", Line{Pts: n(12)}})}},
		{ID: "2", AddedAt: start(4), Won: false, Scored: 40, Conceded: 45, EndedEarly: true, Opponent: stats(45, 40, 2, 5, 25),
			Members: []Member{guard(member("a", "a2", "C", stats(10, 9, 0, 1, 10)), Confirmed, Rival{"C", stats(8, 5, 0, 0, 9)}, Rival{"PF", stats(9, 5, 0, 0, 2)}),
				member("c", "c1", "PG", Line{})}},
		{ID: "3", AddedAt: start(20), Won: true, Scored: 70, Conceded: 50, Guest: true, Ours: stats(70, 50, 10, 5, 30), Opponent: stats(50, 40, 8, 9, 20),
			Members: []Member{guard(member("a", "a1", "PG", Line{Pts: n(30), Reb: n(5)}), Confirmed, Rival{"", stats(20, 10, 0, 0, 0)}),
				member("b", "b1", "C", stats(20, 20, 0, 1, 5))}},
	}
}

func of(player string) func(Member) bool { return func(m Member) bool { return m.PlayerID == player } }

func TestTeamLine(t *testing.T) {
	row := func(pts int) Line { return Line{Pts: n(pts), Ast: n(1)} }
	five := []Line{row(1), row(2), row(3), row(4), row(5)}
	total, conflict := TeamLine(Line{}, five)
	if *total.Pts != 15 || *total.Ast != 5 || total.Reb != nil || conflict {
		t.Errorf("five rows add up to %+v", total)
	}
	if total, _ := TeamLine(Line{}, five[:4]); total.Pts != nil {
		t.Error("four rows were taken for a team")
	}
	if total, _ := TeamLine(Line{}, append(slices.Clone(five[:4]), Line{})); total.Pts != nil {
		t.Error("a missing value counted as zero")
	}
	total, conflict = TeamLine(Line{Pts: n(16), Reb: n(7)}, five)
	if *total.Pts != 16 || *total.Reb != 7 || *total.Ast != 5 || !conflict {
		t.Errorf("the totals row gave %+v, conflict %v", total, conflict)
	}
}

func TestPlayerSummary(t *testing.T) {
	games := season()
	s := PlayerSummary(Appearances(games, of("a")), SquadWinRate(games))
	if s.Record.Games != 3 || s.Record.Wins != 2 {
		t.Errorf("record %+v", s.Record)
	}
	m := s.Metrics
	check(t, "points", m["points"], 20, 3)
	check(t, "turnovers", m["turnovers"], 2.5, 2) // not recorded in game 3
	checkNone(t, "assists", m["assists"], NotRecorded, 0)
	check(t, "rebound share", m["rebound_share"], (5.0+5)/(20+30+30+20), 2) // our total is missing in game 2
	check(t, "usage", m["usage_proxy"], (16+0.44*5+4)/(40+0.44*10+8), 1)
	check(t, "scoring share", m["scoring_share"], 50.0/120, 2)
	check(t, "matchup plus/minus", m[plusMinusKey], ((20.0-10)+(30-20))/2, 2) // two opponents in game 2
	if !m["usage_proxy"].Estimate || !m["rebound_share"].Estimate || m["points"].Estimate {
		t.Error("the wrong metrics are marked as estimates")
	}

	// The shares of everybody who is not an AI player add up to the whole.
	sum := 0.0
	for _, p := range []string{"a", "b"} {
		sum += *PlayerSummary(Appearances(games[:1], of(p)), 0.5).Metrics["usage_proxy"].Value
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("usage adds up to %v", sum)
	}

	none := PlayerSummary(nil, 0.5)
	if none.Record.Games != 0 || none.Record.AdjustedWinRate != nil {
		t.Errorf("no games: %+v", none.Record)
	}
	for key, m := range none.Metrics {
		checkNone(t, key, m, NoGames, 0)
	}
}

func TestTeamSummary(t *testing.T) {
	m := TeamSummary(season(), 0.5).Metrics
	check(t, "scored", m["points_scored"], 170.0/3, 3)
	check(t, "conceded", m["points_conceded"], 145.0/3, 3)
	check(t, "margin", m[MarginKey], 25.0/3, 3)
	check(t, "rebounds", m["rebounds"], 25, 2)
	check(t, "rebound margin", m["rebound_margin"], 0, 2)
	check(t, "forced", m["turnovers_forced"], 23.0/3, 3)
	checkNone(t, "opponent shooting", m["opponent_fg_pct"], NotRecorded, 0)
}

func TestSplitsAddUp(t *testing.T) {
	list := Appearances(season(), of("a"))
	total := PlayerSummary(list, 0.5).Record
	builds := By(list, func(m Member) string { return m.BuildID }, 0.5)
	if len(builds) != 2 || builds[0].ID != "a1" || builds[0].Record.Games+builds[1].Record.Games != total.Games || builds[0].Record.Wins != 2 {
		t.Errorf("builds %+v", builds)
	}
	split := ByPosition(list, 0.5)
	if len(split) != 2 || split[0].Position != "C" || split[0].OutOfPosition != 1 || split[0].Record.Games != 1 ||
		split[1].Position != "PG" || split[1].OutOfPosition != 0 || split[1].Record.Games != 2 {
		t.Errorf("positions %+v", split)
	}
}

func TestRecentChange(t *testing.T) {
	list := func(count int) (games []*Game) {
		for i := range count {
			g := &Game{ID: fmt.Sprint(i), Won: true, Scored: 60, Conceded: 50, Ours: stats(60, 40, 0, 5, 20), Opponent: stats(50, 40, 0, 5, 20)}
			if i >= count-5 {
				g.Scored, g.Conceded, g.Ours.Reb = 66, 47, n(23)
			}
			games = append(games, g)
		}
		return games
	}
	change := NewOverview(list(12)).RecentChange
	if change["points_scored"] != 6 || change["points_conceded"] != -3 || change["rebound_margin"] != 3 {
		t.Errorf("the last five against the seven before gave %v", change)
	}
	for _, count := range []int{0, 1, 5, 9} {
		if got := NewOverview(list(count)).RecentChange; got == nil || len(got) != 0 {
			t.Errorf("%d games gave a change: %v", count, got)
		}
	}
	games := list(10)
	games[9].Ours.Reb = nil
	change = NewOverview(games).RecentChange
	if _, ok := change["rebound_margin"]; ok || change["points_scored"] != 6 {
		t.Errorf("a value missing from one recent game gave %v", change)
	}
}

func TestOverview(t *testing.T) {
	games := season()
	games[1].Conflict = true
	o := NewOverview(games)
	if o.Form[0].GameID != "3" || o.Form[0].Margin != 20 || o.Form[1].Margin != -5 || len(o.Form) != 3 || *o.Streak != (Streak{true, 1}) || o.GuestGames != 1 || o.EndedEarlyGames != 1 ||
		strings.Join(o.ConflictGameIDs, "") != "2" || o.Record.Wins != 2 {
		t.Errorf("overview %+v", o)
	}
	games[1].Won = true
	if s := NewOverview(games).Streak; *s != (Streak{true, 3}) {
		t.Errorf("streak %+v", s)
	}
	if o := NewOverview(nil); o.Form == nil || o.Streak != nil || o.ConflictGameIDs == nil || o.Record.Games != 0 {
		t.Errorf("empty overview %+v", o)
	}
}

func TestTrends(t *testing.T) {
	games := season()
	a := Appearances(games, of("a"))
	show := func(points []Point) string {
		var out []string
		for _, p := range points {
			s := "gap"
			if p.Metric.Value != nil {
				s = fmt.Sprintf("%g", *p.Metric.Value)
			}
			if p.Rolling != nil && p.Rolling.Value != nil {
				s += fmt.Sprintf("~%g/%d", *p.Rolling.Value, p.Rolling.SampleSize)
			}
			out = append(out, s)
		}
		return strings.Join(out, " ")
	}
	if got := show(PlayerTrend(a, "points", nil)); got != "20~20/1 10~15/2 30~20/3" {
		t.Errorf("points %s", got)
	}
	if got := show(PlayerTrend(a, "turnovers", nil)); got != "4~4/1 1~2.5/2 gap~2.5/2" {
		t.Errorf("turnovers %s", got)
	}
	// 1 January 2027 is a Friday. The weeks start on 28 December, 4, 11 and 18 January.
	weeks := PlayerTrend(a, "points", time.UTC)
	if got := show(weeks); got != "20 10 gap 30" || weeks[0].Start.Format("01-02") != "12-28" || *weeks[2].Metric.UnavailableReason != NoGames {
		t.Errorf("weeks %s from %s", got, weeks[0].Start)
	}
	// Half past eleven on Sunday in UTC is already Monday further east.
	games[0].AddedAt = start(3)
	east := time.FixedZone("east", 3600)
	if got := len(PlayerTrend(a[:2], "points", time.UTC)); got != 2 {
		t.Errorf("%d weeks in UTC", got)
	}
	if got := len(PlayerTrend(a[:2], "points", east)); got != 1 {
		t.Errorf("%d weeks in the east", got)
	}

	var many []*Game
	for i := range 12 {
		many = append(many, &Game{ID: fmt.Sprint(i), Scored: i})
	}
	last := TeamTrend(many, "points_scored", nil)[11]
	check(t, "rolling", *last.Rolling, 6.5, 10)
	if PlayerTrend(a, "nope", nil) != nil || TeamTrend(nil, "nope", nil) != nil || MatchupTrend(a, "nope", false, nil) != nil {
		t.Error("an unknown metric gave a series")
	}
	if got := len(MatchupTrend(a, "opponent_points", false, nil)); got != 2 {
		t.Errorf("%d matchup points", got)
	}
}

func TestRank(t *testing.T) {
	entry := func(id string, wins, games int, turnovers float64) Entry {
		return Entry{ID: id, Summary: Summary{NewRecord(wins, games, 0.5), Metrics{"turnovers": metric(turnovers, 1, games, games)}}}
	}
	list := []Entry{entry("few", 4, 4, 0), entry("b", 5, 5, 3), entry("a", 5, 5, 2), entry("long", 30, 45, 1)}
	show := func(list []Entry) string {
		var out []string
		for _, e := range list {
			rank := 0
			if e.Rank != nil {
				rank = *e.Rank
			}
			out = append(out, fmt.Sprint(e.ID, rank))
		}
		return strings.Join(out, " ")
	}
	for _, tc := range []struct {
		key  string
		min  int
		want string
	}{
		{WinRateKey, 0, "a1 b2 long3 few0"}, // (5+5)/15 = .667 against (30+5)/55 = .636; a tie follows the ID
		{WinRateKey, 10, "long1 a0 b0 few0"},
		{"turnovers", 1, "long1 a2 b3 few0"}, // fewer is better, and the limit never falls below 5
		{"nope", 0, "long0 a0 b0 few0"},
	} {
		if got := show(Rank(list, tc.key, tc.min)); got != tc.want {
			t.Errorf("%s from %d games: %s", tc.key, tc.min, got)
		}
	}
	if list[0].Rank != nil || list[0].ID != "few" {
		t.Error("ranking changed its input")
	}
}

func TestWithAndWithout(t *testing.T) {
	list := Appearances(season(), of("a"))
	got := WithAndWithout(list, func(m Member) string { return m.PlayerID }, 0.5)
	if len(got) != 2 || got[0].ID != "b" || got[0].With.Record.Games != 2 || got[0].Without.Record.Games != 1 || len(got[0].Difference) != 0 {
		t.Errorf("got %+v", got)
	}
	var games []*Game
	for i := range 10 {
		g := &Game{ID: fmt.Sprint(i), Won: i < 5, Members: []Member{{PlayerID: "a", Line: Line{Pts: n(i)}}}}
		if i < 5 {
			g.Members = append(g.Members, Member{PlayerID: "b"})
		}
		games = append(games, g)
	}
	b := WithAndWithout(Appearances(games, of("a")), func(m Member) string { return m.PlayerID }, 0.5)[0]
	if b.Difference["points"] != 2-7 || b.Difference[WinRateKey] != 1 {
		t.Errorf("difference %v", b.Difference)
	}
	always := WithAndWithout(Appearances(games[:5], of("a")), func(m Member) string { return m.PlayerID }, 0.5)[0]
	if always.Without.Record.Games != 0 || len(always.Difference) != 0 {
		t.Errorf("always present: %+v", always)
	}
}

func TestCombined(t *testing.T) {
	games := season()
	ab := []Place{{"b", "b1", "C"}, {"a", "a1", "PG"}}
	ac := []Place{{"a", "a2", "C"}, {"c", "c1", "PG"}}
	ab2 := []Place{{"a", "a2", "PG"}, {"b", "b1", "C"}}
	list := []Lineup{{"x", ab, []*Game{games[0], games[2]}}, {"y", ac, []*Game{games[1]}}, {"z", ab2, []*Game{games[0]}}}
	for by, want := range map[string]string{
		"lineup":   "x:2 y:1 z:1",
		"players":  "a,b:2 a,c:1", // game 1 is in x and z, and counts once
		"build":    "a1,b1:2 a2,b1:1 a2,c1:1",
		"position": "PG,C:3",
	} {
		var got []string
		for _, e := range Combined(list, by, 0.5) {
			got = append(got, fmt.Sprint(e.ID, ":", e.Record.Games))
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s: %v", by, got)
		}
	}
	e := Combined(list, "lineup", 0.5)[0]
	if e.GuestGames != 1 || e.EndedEarlyGames != 0 || e.Members[0].Position != "PG" || e.Members[0].PlayerID != "a" {
		t.Errorf("entry %+v", e)
	}
	twice := []Lineup{{"p", []Place{{"a", "a1", "PG"}, {"b", "b1", "PG"}}, games[:1]}, {"q", []Place{{"b", "b2", "PG"}, {"c", "c1", "PG"}}, games[1:2]}}
	if got := Combined(twice, "position", 0.5); len(got) != 1 || got[0].ID != "PG,PG" || got[0].Record.Games != 2 {
		t.Errorf("repeated positions: %+v", got)
	}

	members := MembersOf(list[0], 0.5)
	if members[0].PlayerID != "a" || *members[0].Metrics["points"].Value != 25 || members[1].Record.Games != 2 {
		t.Errorf("members %+v", members)
	}
	games[2].Members = append(games[2].Members, Member{PlayerID: "d"})
	company := CompanyOf(list[0], 0.5)
	if len(company) != 2 || len(company[0].PlayerIDs) != 0 || company[1].PlayerIDs[0] != "d" || company[0].Record.Games+company[1].Record.Games != 2 {
		t.Errorf("company %+v", company)
	}
}

func TestDefence(t *testing.T) {
	games := season()
	all := Appearances(games, func(Member) bool { return true })
	by := DefenceBy(all, "defender", false)
	a := by[0]
	if *a.PlayerID != "a" || a.Coverage != (Coverage{Confirmed: 2, Assumed: 1, Several: 1}) || a.Games != 2 {
		t.Errorf("a: %+v", a)
	}
	check(t, "opponent points", a.Metrics["opponent_points"], 15, 2)
	if c := DefenceBy(all, "defender", true)[0]; c.Games != 1 || *c.Metrics["opponent_points"].Value != 20 {
		t.Errorf("confirmed only: %+v", c)
	}
	b := by[1]
	checkNone(t, "missing is not zero", b.Metrics["opponent_rebounds"], NotRecorded, 0)
	check(t, "b plus/minus", b.Metrics[plusMinusKey], 18, 1)
	if c := by[2]; c.Games != 0 || c.Coverage.Unavailable != 1 || c.Metrics["opponent_points"].Value != nil {
		t.Errorf("c: %+v", c)
	}
	if builds := DefenceBy(all, "build", false); len(builds) != 4 || *builds[0].BuildID != "a1" {
		t.Errorf("builds %+v", builds)
	}

	games[0].Members[0].Guarded.Open, games[0].Members[1].Guarded.Open, games[2].Members[0].Guarded.Open = true, true, true
	if open := OpenGames(Appearances(games, func(Member) bool { return true })); len(open) != 2 || open[0].GameID != "3" || open[1].GameID != "1" {
		t.Errorf("open games %+v", open)
	}

	var cells []string
	for _, d := range DefenceBy(all, "position", false) {
		theirs := "?"
		if d.OpponentPosition != nil {
			theirs = *d.OpponentPosition
		}
		cells = append(cells, fmt.Sprintf("%s-%s %d/%d", *d.Position, theirs, d.Coverage.Confirmed, d.Coverage.Assumed))
		if theirs != *d.Position && d.Coverage.Assumed > 0 {
			t.Errorf("an assumed matchup crosses positions: %+v", d)
		}
	}
	if got := strings.Join(cells, ", "); got != "C-PF 1/0, PG-? 1/0, PG-PG 0/1" {
		t.Errorf("cells %s", got)
	}
}
