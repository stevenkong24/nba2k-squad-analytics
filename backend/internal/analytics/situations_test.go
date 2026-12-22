package analytics

import "testing"

func scored(ours, theirs int, members ...Member) *Game {
	return &Game{Scored: ours, Conceded: theirs, Won: ours > theirs, Members: members}
}

func TestCloseness(t *testing.T) {
	pts := func(v int) Member { return member("a", "", "PG", Line{Pts: n(v)}) }
	early := scored(10, 9, pts(99))
	early.EndedEarly = true
	games := []*Game{early, scored(50, 56, pts(10)), scored(56, 50, member("a", "", "PG", Line{}))}
	for range 5 {
		games = append(games, scored(55, 50, pts(20))) // exactly the limit
	}
	got := ClosenessOf(games, 0.5)
	if got.EndedEarly != 1 || got.Team.Close.Record.Games != 5 || got.Team.Other.Record.Games != 2 || got.Team.Other.Record.Wins != 1 {
		t.Errorf("team %+v", got)
	}
	if len(got.Players) != 1 || len(got.Players[0].Difference) != 0 { // two games on one side
		t.Fatalf("players %+v", got.Players)
	}
	check(t, "close points", got.Players[0].Close.Metrics["points"], 20, 5)
	check(t, "other points", got.Players[0].Other.Metrics["points"], 10, 1)

	for range 4 {
		games = append(games, scored(70, 50, pts(30)))
	}
	got = ClosenessOf(games, 0.5)
	if d := got.Players[0].Difference["points"]; d != 20-26 {
		t.Errorf("difference %v", d)
	}
	if _, ok := got.Team.Difference["margin"]; ok {
		t.Error("the margin differs by definition")
	}
	if none := ClosenessOf(nil, 0.5); none.Players == nil || none.Team.Close.Metrics["margin"].Value != nil {
		t.Errorf("no games %+v", none)
	}
}
