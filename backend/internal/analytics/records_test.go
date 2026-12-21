package analytics

import (
	"fmt"
	"testing"
)

func TestAllLines(t *testing.T) {
	line := func(pts, reb, ast, fgm, fga int) Line {
		return Line{Pts: n(pts), Reb: n(reb), Ast: n(ast), Stl: n(0), Blk: n(0), Tov: n(1), PF: n(2), FGM: n(fgm), FGA: n(fga),
			TPM: n(0), TPA: n(0), FTM: n(0), FTA: n(0)}
	}
	game := func(id string, members ...Member) *Game { return &Game{ID: id, Members: members} }
	games := []*Game{
		game("1", Member{PlayerID: "ann", BuildID: "a", Line: line(41, 10, 3, 16, 20)}, Member{PlayerID: "bo", BuildID: "b", Line: line(8, 2, 1, 3, 12)}),
		game("2", Member{PlayerID: "ann", BuildID: "a", Line: line(12, 11, 10, 5, 9)}, Member{PlayerID: "bo", BuildID: "b", Line: line(30, 1, 1, 12, 25)}),
		// Bo's rebounds were not read: no record or milestone may count them, and his points still tie Ann's 30.
		game("3", Member{PlayerID: "bo", BuildID: "b", Line: without(line(41, 0, 0, 14, 30), func(l *Line) { l.Reb = nil })}),
	}
	got := AllLines(Appearances(games, func(Member) bool { return true }))

	if len(got.Items) != 5 || got.Items[0].GameID != "3" || got.Items[4].PlayerID != "ann" {
		t.Fatalf("lines %+v", got.Items)
	}
	record := func(key, kind string) string {
		for _, r := range got.Records {
			if r.Key == key && r.Kind == kind {
				out := ""
				for _, e := range r.Entries {
					out += fmt.Sprintf("%s%s:%.3g ", e.PlayerID, e.GameID, e.Value)
				}
				return out
			}
		}
		return "none"
	}
	for _, tc := range []struct{ key, kind, want string }{
		{"points", "fame", "bo3:41 ann1:41 bo2:30 "}, // a tie keeps the newer game first
		{"rebounds", "fame", "ann2:11 ann1:10 bo1:2 "},
		{"fg_pct", "fame", "ann1:0.8 bo2:0.48 bo3:0.467 "}, // Ann's 5 of 9 is too few shots
		{"fg_pct", "shame", "bo1:0.25 bo3:0.467 bo2:0.48 "},
		{"missed_shots", "shame", "bo3:16 bo2:13 bo1:9 "},
		{"turnovers", "fame", "none"},
		{"matchup_plus_minus", "fame", ""}, // nobody guarded anyone known
	} {
		if g := record(tc.key, tc.kind); g != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.kind, tc.key, g, tc.want)
		}
	}
	milestones := ""
	for _, l := range got.Items {
		milestones += fmt.Sprint(l.Milestones)
	}
	if milestones != "[40_points][30_points][triple_double][][double_double 40_points]" {
		t.Errorf("milestones %s", milestones)
	}
	if m := fmt.Sprintf("%+v", got.Milestones); m != "[{PlayerID:ann DoubleDoubles:2 TripleDoubles:1 ThirtyPoints:1 FortyPoints:1} "+
		"{PlayerID:bo DoubleDoubles:0 TripleDoubles:0 ThirtyPoints:2 FortyPoints:1}]" {
		t.Errorf("counts %s", m)
	}
}
