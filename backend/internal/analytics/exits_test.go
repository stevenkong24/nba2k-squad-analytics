package analytics

import (
	"fmt"
	"testing"
)

func TestExits(t *testing.T) {
	graded, fouled := gradedOut, fouledOut
	game := func(id string, ann, bo, cy *string) *Game {
		return &Game{ID: id, Members: []Member{{PlayerID: "ann", LeftEarly: ann}, {PlayerID: "bo", LeftEarly: bo}, {PlayerID: "cy", LeftEarly: cy}}}
	}
	list := func(games ...*Game) []Appearance {
		return Appearances(games, func(Member) bool { return true })
	}
	all := list(game("1", &graded, nil, &graded), game("2", &graded, nil, nil), game("3", nil, &graded, nil), game("4", nil, nil, nil))

	lines := AllLines(all)
	want := "[{graded_out [{1 ann 2 [2 1]} {2 bo 1 [3]} {2 cy 1 [1]}]} {fouled_out []}]"
	if got := fmt.Sprint(lines.Exits); got != want {
		t.Errorf("exits %s, want %s", got, want)
	}
	if last := lines.Items[len(lines.Items)-1]; last.LeftEarly == nil || *last.LeftEarly != gradedOut {
		t.Errorf("the log of game 1 does not say it: %+v", last)
	}
	if got := fmt.Sprint(AllLines(nil).Exits); got != "[{graded_out []} {fouled_out []}]" {
		t.Errorf("no games: %s", got)
	}
	if got := LeftEarlyOf(list(game("1", &graded, &fouled, &graded))); got != (LeftEarly{GradedOut: 2, FouledOut: 1}) {
		t.Errorf("counts %+v", got)
	}
	if got := LeftEarlyOf(nil); got != (LeftEarly{}) {
		t.Errorf("counts without games %+v", got)
	}
}
