package analytics

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestGameScore(t *testing.T) {
	full := Line{Pts: n(20), FGM: n(8), FGA: n(15), FTM: n(2), FTA: n(4), Reb: n(5), Ast: n(10), Stl: n(2), Blk: n(1), Tov: n(3), PF: n(2)}
	want := 20 + 3.2 - 10.5 - 0.8 + 2 + 7 + 2 + 0.7 - 3 - 0.8
	check(t, "one game", GameScore([]Line{full}), want, 1)
	zero := Line{Pts: n(0), FGM: n(0), FGA: n(0), FTM: n(0), FTA: n(0), Reb: n(0), Ast: n(0), Stl: n(0), Blk: n(0), Tov: n(0), PF: n(0)}
	check(t, "zeros count", GameScore([]Line{full, zero}), want/2, 2)
	check(t, "an incomplete game does not", GameScore([]Line{full, without(full, func(l *Line) { l.Blk = nil })}), want, 1)
	checkNone(t, "nothing complete", GameScore([]Line{{Pts: n(9)}}), NotRecorded, 0)
	checkNone(t, "no games", GameScore(nil), NoGames, 0)
}

// duel returns games in which one build scores and its opponent answers. Every other count is zero, so Game Score is points.
func duel(build, position string, count, points, allowed, margin int) (out []*Game) {
	for range count {
		l := Line{Pts: n(points), FGM: n(0), FGA: n(0), FTM: n(0), FTA: n(0), Reb: n(0), Ast: n(0), Stl: n(0), Blk: n(0), Tov: n(0), PF: n(0)}
		out = append(out, &Game{Won: margin > 0, Scored: 50 + margin, Conceded: 50, Members: []Member{{PlayerID: build, BuildID: build, Position: position, Line: l,
			Guarded: Guarded{Classification: Assumed, Opponents: []Rival{{position, Line{Pts: n(allowed)}}}}}}})
	}
	return out
}

func TestRateBuilds(t *testing.T) {
	games := slices.Concat(duel("good", "PG", 10, 20, 10, 8), duel("bad", "PG", 10, 10, 20, -8), duel("few", "C", 4, 15, 30, 8))
	list := RateBuilds(games, map[string]string{"good": "PG", "bad": "PG", "few": "C", "unused": "C"})
	place := func(rank *int) int {
		if rank == nil {
			return 0
		}
		return *rank
	}
	var order []string
	for _, b := range list {
		order = append(order, fmt.Sprint(b.ID, place(b.Rank), place(b.PositionRank), b.PositionTotal))
	}
	if got := strings.Join(order, " "); got != "good1 1 2 bad2 2 2 few0 0 0 unused0 0 0" {
		t.Errorf("order %s", got)
	}

	wins, margins := 14.0/24, (80.0-80+32)/24
	good := list[0].Rating
	for key, want := range map[string]float64{
		GameScoreKey: 50 + 50*2.5/10, // 20 against 15, halfway is 17.5
		"defence":    50 + 50*2.5/10, // 10 against the 15 that both PGs allow; the C's 30 plays no part
		WinRateKey:   50 + 50*(1-wins)/2/0.25,
		MarginKey:    50 + 50*(8-margins)/2/10,
	} {
		if got := *part(t, &good, key).Score; math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %v instead of %v", key, got, want)
		}
	}
	want := 0.6*62.5 + 0.2*62.5 + 0.1*(50+100*(1-wins)) + 0.1*(50+2.5*(8-margins))
	if math.Abs(*good.Overall-want) > 1e-9 {
		t.Errorf("overall %v instead of %v", *good.Overall, want)
	}
	// The only build at a position is its own average there.
	if got := *part(t, &list[2].Rating, "defence").Score; got != 50 {
		t.Errorf("defence without a comparison %v", got)
	}
	if u := list[3].Rating; u.Overall != nil || len(u.Missing) != 4 {
		t.Errorf("a build without games has %+v", u)
	}

	// Without a known opponent the other parts carry the rating. Without box scores there is none.
	for _, g := range games {
		g.Members[0].Guarded = Guarded{Classification: Unavailable}
	}
	if r := RateBuilds(games, map[string]string{"good": "PG"})[0]; r.Rank == nil || math.Abs(r.Rating.AvailableWeight-0.8) > 1e-9 {
		t.Errorf("without matchups %+v", r)
	}
	for _, g := range games {
		g.Members[0].Line.Blk = nil
	}
	if r := RateBuilds(games, map[string]string{"good": "PG"})[0]; r.Rank != nil || r.Rating.Overall != nil {
		t.Errorf("without box scores %+v", r)
	}
}
