package analytics

import (
	"slices"
	"testing"
)

func TestStory(t *testing.T) {
	missing := finished("", 10, 5, 10, 5, 10, 5, 10, 5)
	missing.Periods[3].Ours = nil
	early := finished("", 20, 0)
	early.EndedEarly = true
	conflict := finished("", 10, 5, 10, 5, 10, 5, 10, 5)
	conflict.Scored++
	for name, test := range map[string]struct {
		game *Game
		want []string
	}{
		"comeback": {finished("", 10, 20, 10, 10, 10, 8, 30, 5), []string{"Trailed 20–30 at half-time.",
			"The fourth quarter was the most one-sided: won 30–5.", "Came back from 8 down after three quarters."}},
		"lost lead": {finished("", 20, 10, 10, 10, 10, 10, 5, 30), []string{"Led 30–20 at half-time.",
			"The fourth quarter was the most one-sided: lost 5–30.", "Lost a lead of 10 after three quarters."}},
		"overtime":       {finished("", 10, 10, 10, 10, 10, 5, 5, 10, 8, 3), []string{"Level at 20–20 at half-time.", "It went to overtime."}}, // two quarters by 5
		"overtimes":      {finished("", 10, 10, 10, 10, 10, 10, 10, 10, 5, 5, 8, 3), []string{"Level at 20–20 at half-time.", "It took 2 overtimes."}},
		"missing":        {missing, []string{"Led 20–10 at half-time."}},
		"early":          {early, []string{"The game ended early."}},
		"conflict":       {conflict, []string{}},
		"without scores": {&Game{}, []string{}},
	} {
		if got := NewStory(test.game).Sentences; !slices.Equal(got, test.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestStoryBestLine(t *testing.T) {
	line := func(pts int) Line {
		return Line{Pts: n(pts), FGM: n(5), FGA: n(10), FTM: n(0), FTA: n(0), Reb: n(1), Ast: n(1), Stl: n(0), Blk: n(0), Tov: n(0), PF: n(0)}
	}
	g := &Game{Members: []Member{member("low", "", "PG", line(10)), member("a", "", "SG", line(20)), member("unknown", "", "SF", Line{Pts: n(50)}),
		member("b", "", "C", line(20))}}
	best := NewStory(g).Best
	if len(best) != 2 || best[0].PlayerID != "a" || best[1].PlayerID != "b" {
		t.Errorf("best %+v", best)
	}
	if got := NewStory(&Game{Members: g.Members[2:3]}).Best; got == nil || len(got) != 0 {
		t.Errorf("without a complete line %+v", got)
	}
}
