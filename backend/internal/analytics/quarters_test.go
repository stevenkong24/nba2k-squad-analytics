package analytics

import "testing"

// finished makes a finished game from the points of each period, ours and theirs in turn.
func finished(id string, points ...int) *Game {
	g := &Game{ID: id}
	for i := 0; i < len(points); i += 2 {
		g.Periods = append(g.Periods, Period{n(points[i]), n(points[i+1])})
		g.Scored, g.Conceded = g.Scored+points[i], g.Conceded+points[i+1]
	}
	g.Won = g.Scored > g.Conceded
	return g
}

func TestQuarters(t *testing.T) {
	missing := finished("missing", 10, 5, 10, 5, 10, 5, 10, 5)
	missing.Periods[1].Theirs = nil // no half-time score, and the sum cannot be checked
	early := finished("early", 20, 0)
	early.EndedEarly = true
	conflict := finished("conflict", 10, 5, 10, 5, 10, 5, 10, 5)
	conflict.Scored++
	got := NewQuarters([]*Game{
		finished("comeback", 10, 20, 10, 10, 10, 10, 30, 5),
		finished("lost lead", 20, 10, 10, 10, 10, 10, 5, 30),
		finished("overtime", 10, 10, 10, 10, 10, 5, 5, 10, 8, 3),
		missing, early, conflict, {ID: "nothing"},
	}, 0.5)

	if got.Games != 4 || got.EndedEarly != 1 || got.Conflicts != 1 || got.NotRecorded != 1 {
		t.Errorf("games %+v", got)
	}
	first, second, fourth := got.Quarters[0], got.Quarters[1], got.Quarters[3]
	check(t, "Q1 scored", first.Scored, 50.0/4, 4)
	check(t, "Q1 conceded", first.Conceded, 45.0/4, 4)
	check(t, "Q1 margin", first.Margin, 5.0/4, 4)
	if first.Won != 2 || first.Tied != 1 || first.Lost != 1 {
		t.Errorf("Q1 %+v", first)
	}
	check(t, "Q2 scored", second.Scored, 10, 3)              // both teams or neither
	check(t, "Q4 margin", fourth.Margin, (25.0-25-5+5)/4, 4) // without overtime
	if got.Overtime.Games != 1 || got.Overtime.Wins != 1 {
		t.Errorf("overtime %+v", got.Overtime)
	}
	half, third := got.Checkpoints[0], got.Checkpoints[1]
	if half.After != 2 || half.Leading.Games != 1 || half.Leading.Wins != 0 || half.Tied.Games != 1 || half.Tied.Wins != 1 || half.Trailing.Wins != 1 {
		t.Errorf("half-time %+v", half)
	}
	if third.Leading.Games != 2 || third.Leading.Wins != 1 || len(third.Comebacks) != 1 || third.Comebacks[0].GameID != "comeback" ||
		len(third.LostLeads) != 1 || third.LostLeads[0].GameID != "lost lead" {
		t.Errorf("after three quarters %+v", third)
	}

	none := NewQuarters(nil, 0.5)
	checkNone(t, "no games", none.Quarters[0].Margin, NoGames, 0)
	if none.Checkpoints[0].Comebacks == nil || none.Overtime.WinRate.Value != nil {
		t.Errorf("no games %+v", none)
	}
}
