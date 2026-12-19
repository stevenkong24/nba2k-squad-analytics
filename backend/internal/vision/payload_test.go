package vision

import (
	"fmt"
	"testing"
)

func TestCombineGames(t *testing.T) {
	t.Parallel()
	text := func(s string) Field[string] {
		if s == "" {
			return Field[string]{Confidence: Low}
		}
		return Field[string]{&s, Medium}
	}
	num := func(n int) Field[int] { return Field[int]{&n, High} }
	row := func(tag string, pts int) Row { return Row{Gamertag: text(tag), Pts: num(pts)} }
	team := func(side string, rows ...Row) Team { return Team{Side: text(side), Players: rows} }

	// The second screenshot has the teams the other way round, another row order and another viewer.
	p := combineGames([]GamePayload{
		{Teams: []Team{team(Ours, row("A", 10), row(AIPlayer, 1), row(AIPlayer, 2)), team(Opponent, row("X", 5), row("", 7))},
			Matchups: []Matchup{{1, 2}}, Notes: []string{"n"}},
		{Teams: []Team{team(Opponent, row("x", 6), row("Y", 7)), team(Ours, row(AIPlayer, 1), row("A", 10), row(AIPlayer, 2))},
			Matchups: []Matchup{{2, 1}, {9, 1}}, Notes: []string{"n"}},
	})
	ours, theirs := p.Teams[0].Players, p.Teams[1].Players
	if show(ours[0].Pts) != "10 high" || show(ours[2].Pts) != "2 high" {
		t.Errorf("ours %s %s", show(ours[0].Pts), show(ours[2].Pts))
	}
	if show(theirs[1].Gamertag) != "Y medium" || show(theirs[1].Pts) != "7 high" {
		t.Errorf("a covered gamertag was not filled in: %s %s", show(theirs[1].Gamertag), show(theirs[1].Pts))
	}
	if show(theirs[0].Pts) != "null low" {
		t.Errorf("a conflict became %s", show(theirs[0].Pts))
	}
	if got := fmt.Sprint(p.Conflicts); got != "[{teams[1].players[0].gamertag [X x]} {teams[1].players[0].pts [5 6]}]" {
		t.Errorf("conflicts %s", got)
	}
	if fmt.Sprint(p.Matchups) != "[{1 2} {1 1}]" || len(p.Notes) != 1 {
		t.Errorf("matchups %v, notes %v", p.Matchups, p.Notes)
	}
}
