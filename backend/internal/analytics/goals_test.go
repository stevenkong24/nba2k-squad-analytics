package analytics

import (
	"slices"
	"testing"
)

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

func TestAutomaticGoals(t *testing.T) {
	game := func(won bool, l Line) *Game { return &Game{Won: won, Ours: l} }
	play := func(won bool, lines ...Line) (out []*Game) {
		for _, l := range lines {
			out = append(out, game(won, l))
		}
		return out
	}
	// Turnovers separate wins from losses. Steals go the wrong way, blocks and fouls are always equal, and assists differ in one game.
	line := func(tov, ast, stl int) Line {
		return Line{Tov: n(tov), Ast: n(ast), Stl: n(stl), Blk: n(3), PF: n(4)}
	}
	won := play(true, line(5, 20, 1), line(6, 20, 1), line(7, 20, 1), line(8, 20, 1), line(12, 20, 1))
	lost := play(false, line(7, 20, 9), line(11, 20, 9), line(12, 20, 9), line(13, 20, 9), line(14, 19, 9))
	own := func(got Goals) (out []Goal) {
		for _, i := range got.Items {
			if i.Automatic {
				out = append(out, i.Goal)
			}
		}
		return out
	}
	all := append(slices.Clone(won), lost...)
	got := GoalsOf(all, nil, 0.5)
	if goals := own(got); len(goals) != 1 || goals[0] != (Goal{"auto-turnovers", "turnovers", AtMost, 7}) {
		t.Errorf("goals %+v", goals)
	}
	if r := got.Items[0]; r.WhenMet.Wins != 3 || r.WhenMet.Losses != 1 || r.WhenMissed.Wins != 2 || r.WhenMissed.Losses != 4 {
		t.Errorf("record %+v", r)
	}

	// Four losses are too few, and neither a game without the value nor one that ended early makes up for it.
	early := game(false, line(20, 1, 1))
	early.EndedEarly = true
	few := GoalsOf(append(slices.Clone(all[:9]), game(false, Line{}), early), nil, 0.5)
	if len(own(few)) != 0 || few.Needed != 5 || few.Wins != 5 || few.Losses != 5 {
		t.Errorf("too few games %+v", few)
	}
	if none := GoalsOf(nil, nil, 0.5); len(none.Items) != 0 || none.Wins != 0 {
		t.Errorf("no games %+v", none)
	}

	// A person's goal replaces the automatic one.
	if mine := GoalsOf(all, []Goal{{"a", "turnovers", AtMost, 5}}, 0.5); len(mine.Items) != 1 || mine.Items[0].Automatic {
		t.Errorf("own goal %+v", mine.Items)
	}

	// The three clearest are kept, percentages round down to a whole one, and an even number of wins takes the easier middle.
	better := Line{Tov: n(5), Ast: n(25), Stl: n(9), PF: n(2), FGM: n(20), TPM: n(0), FGA: n(37)}
	worse := Line{Tov: n(9), Ast: n(15), Stl: n(2), PF: n(3), FGM: n(10), TPM: n(0), FGA: n(37)}
	sixth := better
	sixth.Ast = n(27)
	goals := own(GoalsOf(append(play(true, better, better, better, sixth, sixth, sixth), play(false, worse, worse, worse, worse, worse)...), nil, 0.5))
	if len(goals) != 3 || goals[0] != (Goal{"auto-efg_pct", "efg_pct", AtLeast, 0.54}) || goals[1].Target != 25 || goals[2].Metric != "turnovers" {
		t.Errorf("clearest goals %+v", goals)
	}
}
