package analytics

import "testing"

func TestGoals(t *testing.T) {
	game := func(won bool, turnovers *int, made, tried int) *Game {
		return &Game{Won: won, Ours: Line{Tov: turnovers, FGM: n(made), FGA: n(tried)}}
	}
	games := []*Game{game(true, n(9), 9, 20), game(false, n(10), 8, 20), game(false, nil, 0, 0), game(false, n(3), 10, 20)}
	got := GoalsOf(games, []Goal{{"a", "turnovers", AtMost, 9}, {"b", "fg_pct", AtLeast, 0.45}}, 0.25)

	few := got.Items[0]
	check(t, "turnovers at the exact limit", few.Met, 2.0/3, 3)
	if few.WhenMet.Wins != 1 || few.WhenMet.Games != 2 || few.WhenMissed.Games != 1 || few.Missing != 1 {
		t.Errorf("turnovers %+v", few)
	}
	if few.Met.Reliability != Insufficient || few.WhenMet.WinRate.Reliability != Insufficient {
		t.Error("three games were called reliable")
	}
	if len(few.Last) != 4 || *few.Last[0].Value != 3 || few.Last[1].Value != nil || few.Last[1].Met != nil || *few.Last[2].Met {
		t.Errorf("last games %+v", few.Last)
	}
	check(t, "a percentage at the exact limit, without attempts in one game", got.Items[1].Met, 2.0/3, 3)

	for range 12 {
		games = append(games, game(true, n(20), 1, 2))
	}
	few = GoalsOf(games, []Goal{{"a", "turnovers", AtMost, 9}}, 0.5).Items[0]
	if len(few.Last) != 10 || few.WhenMissed.WinRate.Reliability != Low {
		t.Errorf("sixteen games %+v", few)
	}

	none := GoalsOf(nil, []Goal{{"a", "turnovers", AtMost, 9}}, 0.5)
	checkNone(t, "no games", none.Items[0].Met, NoGames, 0)
	checkNone(t, "never recorded", GoalsOf(games[2:3], []Goal{{"a", "turnovers", AtMost, 9}}, 0.5).Items[0].Met, NotRecorded, 0)
	if none.Items[0].Last == nil || GoalsOf(games, nil, 0.5).Items == nil {
		t.Error("an empty list is null")
	}
	for key, want := range map[string]bool{"turnovers": true, "win_rate": false, "margin": false, "game_score": false} {
		if GoalMetric(key) != want {
			t.Errorf("%s: want %v", key, want)
		}
	}
}
