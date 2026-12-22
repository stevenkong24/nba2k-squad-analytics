package analytics

import (
	"testing"
	"time"
)

func at(g *Game, day, hour, minute int) *Game {
	t := time.Date(2027, 1, day, hour, minute, 0, 0, time.UTC)
	g.PlayedAt = &t
	return g
}

func TestSessions(t *testing.T) {
	games := []*Game{
		at(finished("a", 1, 0), 1, 22, 0), at(finished("b", 0, 1), 2, 0, 30), // past midnight
		at(finished("c", 1, 0), 2, 4, 30), // exactly the gap
		at(finished("d", 1, 0), 2, 8, 31), // a minute more
		{ID: "undated"},
	}
	got := SessionsOf(games)
	if len(got.Items) != 2 || got.Undated != 1 {
		t.Fatalf("sessions %+v", got)
	}
	if last, before := got.Items[0], got.Items[1]; last.ID != "d" || last.Games != 1 || before.ID != "a" || before.Games != 3 || before.Wins != 2 || before.Losses != 1 ||
		!before.End.Equal(*games[2].PlayedAt) {
		t.Errorf("sessions %+v", got.Items)
	}
	if none := SessionsOf(nil); none.Items == nil {
		t.Error("no games give no list")
	}
	if _, ok := SessionOf(games, nil, "undated", 0.5); ok {
		t.Error("an undated game has a session")
	}
}

func TestSessionRecap(t *testing.T) {
	line := func(pts int) Line {
		return Line{Pts: n(pts), FGM: n(5), FGA: n(10), FTM: n(0), FTA: n(0), Reb: n(10), Ast: n(1), Stl: n(0), Blk: n(0), Tov: n(0), PF: n(0)}
	}
	old, one, two := at(finished("old", 1, 0), 1, 20, 0), at(finished("one", 1, 0), 5, 20, 0), at(finished("two", 0, 1), 5, 21, 0)
	old.Members = []Member{member("a", "", "PG", line(50)), member("b", "", "C", line(1))}
	one.Members = []Member{member("a", "", "PG", line(20)), member("b", "", "C", line(12))}
	two.Members = []Member{member("a", "", "PG", line(10)), member("b", "", "C", Line{Pts: n(8)})}
	pair := Lineup{ID: "ab", Members: make([]Place, 2), Games: []*Game{old, one, two}}
	got, ok := SessionOf([]*Game{old, one, two}, []Lineup{pair, {ID: "abc", Members: make([]Place, 3), Games: []*Game{one}}}, "two", 0.5)
	if !ok || got.ID != "one" || len(got.Results) != 2 || got.Results[0].GameID != "one" || len(got.Lines) != 4 {
		t.Fatalf("recap %+v", got)
	}
	a, b := got.Players[0], got.Players[1]
	if a.Games != 2 || *a.Totals.Pts != 30 || *b.Totals.Pts != 20 || b.Totals.Reb != nil { // b's second game lacks rebounds
		t.Errorf("players %+v", got.Players)
	}
	check(t, "points", a.Metrics["points"], 15, 2)
	if len(got.Best) != 1 || got.Best[0].PlayerID != "a" || got.Best[0].GameID != "one" || len(got.Worst) != 1 || got.Worst[0].GameID != "two" {
		t.Errorf("best %+v worst %+v", got.Best, got.Worst)
	}
	second := false
	for _, r := range got.Records {
		if r.GameID == "old" {
			t.Errorf("a record of another session %+v", r)
		}
		second = second || r.Key == "points" && r.Kind == "fame" && r.GameID == "one" && r.PlayerID == "a" && r.Place == 2
	}
	if !second {
		t.Errorf("records %+v", got.Records)
	}
	if w := winners(got.Awards); w["scorer"] != "a 15.0/2 " || w["improved"] != "" {
		t.Errorf("awards %v", w)
	}
	if len(got.Lineups) != 1 || got.Lineups[0].ID != "ab" || got.Lineups[0].Games != 2 || got.Lineups[0].Wins != 1 {
		t.Errorf("lineups %+v", got.Lineups)
	}

	// One complete line is the best and not also the worst.
	if got, _ := SessionOf([]*Game{{ID: "x", PlayedAt: one.PlayedAt, Members: one.Members[:1]}}, nil, "x", 0.5); len(got.Best) != 1 || len(got.Worst) != 0 {
		t.Errorf("one line: %+v %+v", got.Best, got.Worst)
	}
	if got, _ := SessionOf([]*Game{{ID: "x", PlayedAt: one.PlayedAt}}, nil, "x", 0.5); got.Best == nil || len(got.Best) != 0 || got.Lines == nil {
		t.Errorf("no lines: %+v", got)
	}
}
