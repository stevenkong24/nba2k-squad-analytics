package analytics

import "testing"

func TestGameLog(t *testing.T) {
	rival := Line{Pts: n(20), FGM: n(10), FGA: n(25)}
	first := &Game{ID: "1", Won: true, Scored: 60, Conceded: 50, Members: []Member{{BuildID: "b", Position: "PG", Line: gameA,
		Guarded: Guarded{Classification: Assumed, Opponents: []Rival{{Position: "PG", Line: rival}}}}}}
	// Missing points and an unavailable matchup: no Game Score, no opponent and no plus/minus, never zero.
	second := &Game{ID: "2", Scored: 40, Conceded: 55, Members: []Member{{BuildID: "b", Position: "SG",
		Line: without(gameB, func(l *Line) { l.Pts = nil }), Guarded: Guarded{Classification: Unavailable}}}}
	log := GameLog(Appearances([]*Game{first, second}, func(Member) bool { return true }))

	if len(log) != 2 || log[0].GameID != "2" || log[1].GameID != "1" {
		t.Fatalf("want newest first, got %+v", log)
	}
	newer, older := log[0], log[1]
	if newer.Won || newer.Margin != -15 || newer.Position != "SG" || newer.GameScore != nil || newer.Opponent != nil ||
		newer.PlusMinus != nil || newer.Matchup != Unavailable || newer.Line.Pts != nil || *newer.Line.Ast != 4 {
		t.Errorf("newer %+v", newer)
	}
	if !older.Won || older.Matchup != Assumed || *older.OpponentPosition != "PG" || *older.Opponent.FGA != 25 ||
		*older.PlusMinus != 5 || older.GameScore != nil { // gameA has no rebounds, steals, blocks or fouls
		t.Errorf("older %+v", older)
	}
	shot := Line{FGM: n(6), FGA: n(10), TPM: n(2), TPA: n(5), FTM: n(0), FTA: n(0)}
	first.Members[0].Line = shot
	s := GameLog(Appearances([]*Game{first}, func(Member) bool { return true }))[0]
	if *s.TwoMade != 4 || *s.TwoAttempts != 5 || *s.TwoPct != 0.8 || *s.ThreePct != 0.4 || s.FreeThrowPct != nil {
		t.Errorf("splits %+v", s) // no free-throw attempts: null, never zero
	}
	first.Members[0].Line = without(shot, func(l *Line) { l.TPA = nil })
	s = GameLog(Appearances([]*Game{first}, func(Member) bool { return true }))[0]
	if s.ThreePct != nil || s.TwoAttempts != nil || s.TwoPct != nil || *s.TwoMade != 4 {
		t.Errorf("missing 3PA %+v", s)
	}
	full := Line{Pts: n(10), FGM: n(4), FGA: n(8), FTM: n(2), FTA: n(2), Reb: n(5), Ast: n(3), Stl: n(1), Blk: n(0), Tov: n(2), PF: n(1)}
	first.Members[0].Line = full
	log = GameLog(Appearances([]*Game{first}, func(Member) bool { return true }))
	// 10 + 1.6 − 5.6 − 0 + 2 + 2.1 + 1 + 0 − 2 − 0.4
	if g := log[0].GameScore; g == nil || *g < 8.7-1e-9 || *g > 8.7+1e-9 {
		t.Errorf("Game Score %v", g)
	}
}
