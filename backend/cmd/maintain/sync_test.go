package main

import (
	"strings"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/combine"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
)

func TestAsker(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	ask := asker(strings.NewReader("maybe\nO\n h \nq\n"), &out)
	q := combine.Question{Title: "Both computers changed the game", Changes: []games.Change{{Field: "opponent_name", After: "Foes"}}}
	for _, want := range []combine.Side{combine.There, combine.Here} {
		if got, err := ask(q); err != nil || got != want {
			t.Errorf("got %v, %v, want %v", got, err, want)
		}
	}
	for range 2 { // quit, then the end of the input
		if _, err := ask(q); err == nil {
			t.Error("no answer was taken for an answer")
		}
	}
	if !strings.Contains(out.String(), "opponent_name: not recorded here, Foes on the other computer") {
		t.Errorf("got %s", out.String())
	}
}
