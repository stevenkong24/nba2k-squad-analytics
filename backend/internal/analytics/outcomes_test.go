package analytics

import (
	"math"
	"testing"
)

func TestOutcomes(t *testing.T) {
	var games []*Game
	add := func(count int, won bool, line Line) {
		for range count {
			games = append(games, &Game{Won: won, Scored: 60, Conceded: 50, Ours: line, Opponent: Line{Tov: n(4)}})
		}
	}
	shots := func(fgm, fga int) Line { return Line{FGM: n(fgm), FGA: n(fga), Tov: n(8), TPM: n(0), TPA: n(0)} }
	add(4, true, shots(10, 20))
	add(1, true, Line{FGM: n(20), FGA: n(20), Tov: n(3)})
	add(5, false, shots(8, 20))
	got := NewOutcomes(games, 0.5)
	if got.Won.Record.Games != 5 || got.Lost.Record.Losses != 5 {
		t.Errorf("records %+v %+v", got.Won.Record, got.Lost.Record)
	}
	check(t, "FG% in wins", got.Won.Metrics["fg_pct"], 0.6, 5) // sums over sums
	for key, want := range map[string]float64{"fg_pct": 0.2, "turnovers": -1} {
		if d, ok := got.Difference[key]; !ok || math.Abs(d-want) > 1e-9 {
			t.Errorf("%s differs by %v, %v", key, d, ok)
		}
	}
	// No attempts, not recorded, four games on one side, and what the result already says.
	for _, key := range []string{"three_pct", "rebounds", "three_attempts", "margin", "points_scored", "points_conceded", "win_rate"} {
		if d, ok := got.Difference[key]; ok {
			t.Errorf("%s differs by %v", key, d)
		}
	}
	unbeaten := NewOutcomes(games[:5], 1)
	if len(unbeaten.Difference) != 0 {
		t.Errorf("without losses %v", unbeaten.Difference)
	}
	checkNone(t, "FG% without losses", unbeaten.Lost.Metrics["fg_pct"], NoGames, 0)
}
