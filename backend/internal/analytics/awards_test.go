package analytics

import (
	"fmt"
	"testing"
	"time"
)

// awarded is a complete line whose Game Score is its points minus 6.6.
func awarded(player string, points int) Member {
	return member(player, "", "PG", Line{Pts: n(points), FGM: n(1), FGA: n(10), FTM: n(0), FTA: n(0), Reb: n(0), Ast: n(0), Stl: n(0), Blk: n(0), Tov: n(0), PF: n(0)})
}

func winners(list []Award) map[string]string {
	out := map[string]string{}
	for _, a := range list {
		for _, w := range a.Winners {
			out[a.Key] += fmt.Sprintf("%s %.1f/%d ", w.PlayerID, w.Value, w.Games)
		}
	}
	return out
}

func TestAwards(t *testing.T) {
	guard := func(m Member, class string, points int) Member {
		m.Guarded = Guarded{Classification: class, Opponents: []Rival{{"PG", Line{Pts: n(points)}}}}
		return m
	}
	var earlier []*Game
	for range 5 {
		earlier = append(earlier, scored(1, 0, awarded("a", 20), awarded("b", 10)))
	}
	period := []*Game{
		scored(1, 0, guard(awarded("a", 20), Assumed, 5), guard(awarded("b", 30), Confirmed, 40), member("c", "", "C", Line{Pts: n(25)})),
		scored(1, 0, guard(awarded("a", 30), Confirmed, 20), awarded("b", 20)),
	}
	got := awardsOf(period, earlier, 1)
	want := map[string]string{"player": "a 18.4/2 b 18.4/2 ", "scorer": "a 25.0/2 b 25.0/2 c 25.0/1 ", "matchup": "a 12.5/2 ", "improved": "b 15.0/2 "}
	if w := winners(got); len(w) != 4 || w["player"] != want["player"] || w["scorer"] != want["scorer"] || w["matchup"] != want["matchup"] || w["improved"] != want["improved"] {
		t.Errorf("awards %v", w)
	}
	for _, a := range got {
		if a.Key == "matchup" && a.Winners[0].Assumed != 1 {
			t.Errorf("assumed %+v", a)
		}
	}
	if w := winners(awardsOf(period, earlier[:4], 1)); w["improved"] != "" { // too little to compare with
		t.Errorf("improved %v", w)
	}
	if w := winners(awardsOf(period, earlier, 3)); len(w) != 0 {
		t.Errorf("two games are too few %v", w)
	}
	if got := awardsOf(nil, nil, 1); got == nil || len(got) != 0 {
		t.Errorf("no games %v", got)
	}
}

func TestMonths(t *testing.T) {
	var games []*Game
	for i := range 5 {
		games = append(games, at(scored(1, 0, awarded("a", 10)), 10+i, 20, 0))
	}
	last := at(scored(1, 0, awarded("a", 50)), 32, 2, 0) // 1 February in UTC, still January in New York
	games = append(games, &Game{}, last)
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	if got := MonthsOf(games, newYork); len(got) != 1 || got[0].Month != "2027-01" || got[0].Games != 6 {
		t.Errorf("New York %+v", got)
	}
	got := MonthsOf(games, time.UTC)
	if len(got) != 2 || got[0].Month != "2027-02" || len(got[0].Awards) != 0 || winners(got[1].Awards)["player"] != "a 3.4/5 " || winners(got[1].Awards)["improved"] != "" {
		t.Errorf("UTC %+v", got)
	}
	if got := MonthsOf(nil, time.UTC); got == nil || len(got) != 0 {
		t.Errorf("no games %v", got)
	}
}
