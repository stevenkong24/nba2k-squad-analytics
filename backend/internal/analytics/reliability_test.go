package analytics

import (
	"math"
	"testing"
)

func TestReliabilityTiers(t *testing.T) {
	for games, want := range map[int]Reliability{
		0: Insufficient, 4: Insufficient, 5: Low, 14: Low, 15: Moderate, 29: Moderate, 30: High, 500: High,
	} {
		if got := WinRate(0, games).Reliability; got != want {
			t.Errorf("%d games: got %s, want %s", games, got, want)
		}
	}
	// The tier follows the games that had the statistic, not the games played.
	lines := make([]Line, 30)
	lines[0].Ast = n(5)
	if got := PerGame(lines, func(l Line) *int { return l.Ast }).Reliability; got != Insufficient {
		t.Errorf("one recorded game out of 30 is %s", got)
	}
}

func TestLongRecordOutranksShortPerfectOne(t *testing.T) {
	long, short := NewRecord(30, 45, 0.5), NewRecord(2, 2, 0.5)
	if math.Abs(*long.AdjustedWinRate-35.0/55) > 1e-9 || math.Abs(*short.AdjustedWinRate-7.0/12) > 1e-9 {
		t.Errorf("adjusted %v and %v", *long.AdjustedWinRate, *short.AdjustedWinRate)
	}
	if *long.AdjustedWinRate <= *short.AdjustedWinRate {
		t.Error("2-0 outranks 30-15")
	}
	if short.Wins != 2 || short.Losses != 0 || *short.WinRate.Value != 1 || long.Losses != 15 {
		t.Error("the raw record is missing")
	}
}

func TestNoGamesGivesNoRates(t *testing.T) {
	r := NewRecord(0, 0, 0.5)
	if r.WinRate.Value != nil || r.AdjustedWinRate != nil || r.Interval != nil {
		t.Errorf("got %+v", r)
	}
}

// Published values: Newcombe (1998), Statistics in Medicine 17, 857-872, Wilson score without continuity correction.
func TestWilsonInterval(t *testing.T) {
	for _, tc := range []struct {
		wins, games int
		low, high   float64
	}{
		{81, 263, 0.2553, 0.3662}, {15, 148, 0.0624, 0.1605}, {0, 20, 0, 0.1611}, {1, 29, 0.0061, 0.1718},
	} {
		got := wilson(tc.wins, tc.games)
		if math.Abs(got.Low-tc.low) > 5e-5 || math.Abs(got.High-tc.high) > 5e-5 {
			t.Errorf("%d/%d: got %.4f-%.4f, want %.4f-%.4f", tc.wins, tc.games, got.Low, got.High, tc.low, tc.high)
		}
	}
	if got := wilson(20, 20); got.High != 1 {
		t.Errorf("perfect record reaches %v", got.High)
	}
}
