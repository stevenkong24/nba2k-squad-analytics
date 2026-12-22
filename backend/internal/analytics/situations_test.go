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

func TestSessionOrder(t *testing.T) {
	var games []*Game
	add := func(day, count, points int) {
		for i := range count {
			games = append(games, at(scored(60+i, 50, member("a", "", "PG", Line{Pts: n(points + i)})), day, 10+i, 0))
		}
	}
	add(1, 1, 10)
	add(2, 5, 20)
	games = append(games, scored(10, 20))
	got := SessionOrderOf(games, 0.5)
	if len(got.Items) != 4 || got.Undated != 1 {
		t.Fatalf("order %+v", got)
	}
	for i, want := range []int{2, 1, 1, 2} {
		if s := got.Items[i]; s.Place != i+1 || s.Team.Record.Games != want {
			t.Errorf("place %d: %+v", i+1, s.Team.Record)
		}
	}
	check(t, "first", got.Items[0].Players[0].Metrics["points"], 15, 2)
	check(t, "fourth and later", got.Items[3].Players[0].Metrics["points"], 23.5, 2)
	if got.Items[0].Players[0].Metrics["points"].Reliability != Insufficient {
		t.Error("two games were called reliable")
	}
	if none := SessionOrderOf(nil, 0.5); none.Items == nil || len(none.Items) != 0 {
		t.Errorf("no games %+v", none)
	}
}
