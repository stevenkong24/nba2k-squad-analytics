package analytics

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func n(v int) *int { return &v }

// Two complete games. Sums: PTS 45, FGM 17, FGA 35, 3PM 5, 3PA 13, FTM 6, FTA 8, OREB 3, AST 11, TOV 4.
var (
	gameA = Line{Pts: n(25), FGM: n(9), FGA: n(20), TPM: n(3), TPA: n(8), FTM: n(4), FTA: n(5), OReb: n(1), Ast: n(7), Tov: n(3)}
	gameB = Line{Pts: n(20), FGM: n(8), FGA: n(15), TPM: n(2), TPA: n(5), FTM: n(2), FTA: n(3), OReb: n(2), Ast: n(4), Tov: n(1)}
	// Attempts are all zero: a real box score, not missing data.
	noShots = Line{Pts: n(0), FGM: n(0), FGA: n(0), TPM: n(0), TPA: n(0), FTM: n(0), FTA: n(0), OReb: n(0), Ast: n(2), Tov: n(0)}
)

func without(l Line, drop func(*Line)) Line { drop(&l); return l }

func check(t *testing.T, name string, got Metric, want float64, sample int) {
	t.Helper()
	if got.Value == nil || math.Abs(*got.Value-want) > 1e-9 || got.SampleSize != sample || got.UnavailableReason != nil {
		t.Errorf("%s: want %v over %d games, got %s", name, want, sample, show(got))
	}
}

func checkNone(t *testing.T, name string, got Metric, reason string, sample int) {
	t.Helper()
	if got.Value != nil || got.UnavailableReason == nil || *got.UnavailableReason != reason || got.SampleSize != sample {
		t.Errorf("%s: want no value because of %s over %d games, got %s", name, reason, sample, show(got))
	}
}

func show(m Metric) string { b, _ := json.Marshal(m); return string(b) }

func TestRatios(t *testing.T) {
	for _, tc := range []struct {
		name    string
		formula func([]Line) Metric
		want    float64 // over both games, worked out by hand
		onlyA   float64 // gameA alone
		drop    func(*Line)
	}{
		{"FG%", FieldGoalPct, 17.0 / 35, 9.0 / 20, func(l *Line) { l.FGA = nil }},
		{"3P%", ThreePointPct, 5.0 / 13, 3.0 / 8, func(l *Line) { l.TPM = nil }},
		{"FT%", FreeThrowPct, 6.0 / 8, 4.0 / 5, func(l *Line) { l.FTA = nil }},
		{"eFG%", EffectiveFieldGoalPct, 19.5 / 35, 10.5 / 20, func(l *Line) { l.TPM = nil }},
		{"TS%", TrueShootingPct, 45 / 77.04, 25 / 44.4, func(l *Line) { l.Pts = nil }},
		{"AST/TO", AssistTurnover, 11.0 / 4, 7.0 / 3, func(l *Line) { l.Tov = nil }},
		// Possessions: A = 20+2.2-1+3 = 24.2, B = 15+1.32-2+1 = 15.32.
		{"possessions", Possessions, 39.52 / 2, 24.2, func(l *Line) { l.OReb = nil }},
		{"offensive rating", OffensiveRating, 4500 / 39.52, 2500 / 24.2, func(l *Line) { l.Pts = nil }},
	} {
		check(t, tc.name, tc.formula([]Line{gameA, gameB}), tc.want, 2)
		check(t, tc.name+", one game incomplete", tc.formula([]Line{gameA, without(gameB, tc.drop)}), tc.onlyA, 1)
		checkNone(t, tc.name+", nothing recorded", tc.formula([]Line{{}, {}}), NotRecorded, 0)
		checkNone(t, tc.name+", no games", tc.formula(nil), NoGames, 0)
		if tc.name != "possessions" {
			checkNone(t, tc.name+", zero denominator", tc.formula([]Line{noShots}), NoAttempts, 1)
		}
	}
}

func TestPerGame(t *testing.T) {
	assists := func(l Line) *int { return l.Ast }
	check(t, "both", PerGame([]Line{gameA, gameB}, assists), 5.5, 2)
	check(t, "missing is not zero", PerGame([]Line{gameA, {}}, assists), 7, 1)
	check(t, "zero counts", PerGame([]Line{gameA, {Ast: n(0)}}, assists), 3.5, 2)
	check(t, "negative", PerGame([]Line{{PlusMinus: n(-6)}, {PlusMinus: n(2)}}, func(l Line) *int { return l.PlusMinus }), -2, 2)
	checkNone(t, "never recorded", PerGame([]Line{{}}, assists), NotRecorded, 0)
}

func TestWinRate(t *testing.T) {
	check(t, "30-15", WinRate(30, 45), 2.0/3, 45)
	check(t, "winless", WinRate(0, 3), 0, 3)
	checkNone(t, "no games", WinRate(0, 0), NoGames, 0)
}

func TestDefensiveRating(t *testing.T) {
	check(t, "both", DefensiveRating([]Defence{{gameA, 21}, {gameB, 18}}), 3900/39.52, 2)
	check(t, "one incomplete", DefensiveRating([]Defence{{gameA, 21}, {Line{}, 18}}), 2100/24.2, 1)
	checkNone(t, "none", DefensiveRating(nil), NoGames, 0)
}

func TestOnlyRatingsAndPossessionsAreEstimates(t *testing.T) {
	games := []Line{gameA}
	for name, m := range map[string]Metric{"possessions": Possessions(games), "offence": OffensiveRating(games), "defence": DefensiveRating([]Defence{{gameA, 1}})} {
		if !m.Estimate {
			t.Errorf("%s is not marked as an estimate", name)
		}
	}
	if TrueShootingPct(games).Estimate || FieldGoalPct(games).Estimate {
		t.Error("shooting percentages are exact")
	}
}

func TestSubtractAI(t *testing.T) {
	team := Line{Minutes: n(100), Pts: n(60), FGM: n(24), FGA: n(50), Ast: n(12), Reb: nil, Tov: n(8), PlusMinus: n(25)}
	ai := Line{Minutes: n(20), Pts: n(6), FGM: n(3), FGA: n(8), Ast: n(0), Reb: n(5), Tov: nil, PlusMinus: n(5)}

	got := SubtractAI(team, ai)
	if want := (Line{Pts: n(54), FGM: n(21), FGA: n(42), Ast: n(12)}); !reflect.DeepEqual(got, want) {
		t.Errorf("got points %v, turnovers %v", got.Pts, got.Tov)
	}
	if *team.Pts != 60 {
		t.Error("the recorded team totals were changed")
	}
	if got := SubtractAI(team, ai, ai); *got.Pts != 48 {
		t.Errorf("two AI teammates: got %d points", *got.Pts)
	}
	if got := SubtractAI(team); *got.Pts != 60 {
		t.Errorf("no AI teammate: got %d points", *got.Pts)
	}
}
