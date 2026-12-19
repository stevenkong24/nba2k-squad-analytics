package analytics

import (
	"cmp"
	"slices"
)

// Rank sorts entries by a metric and numbers those with at least 5 games, or minGames if that is more. Win rate is
// ranked by its adjusted value. The others follow without a rank.
func Rank(entries []Entry, key string, minGames int) []Entry {
	out := slices.Clone(entries)
	enough := max(minGames, lowFrom)
	score := func(e Entry) (float64, bool) {
		if key == WinRateKey {
			if e.Record.AdjustedWinRate == nil || e.Record.Games < enough {
				return 0, false
			}
			return *e.Record.AdjustedWinRate, true
		}
		m := e.Metrics[key]
		if m.Value == nil || m.SampleSize < enough {
			return 0, false
		}
		if lowerIsBetter[key] {
			return -*m.Value, true
		}
		return *m.Value, true
	}
	slices.SortFunc(out, func(a, b Entry) int {
		x, xok := score(a)
		y, yok := score(b)
		if xok != yok {
			if xok {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(y, x), cmp.Compare(b.Record.Games, a.Record.Games), cmp.Compare(a.ID, b.ID))
	})
	for i := range out {
		out[i].Rank = nil
		if _, ok := score(out[i]); ok {
			rank := i + 1
			out[i].Rank = &rank
		}
	}
	return out
}

// PlayerMetric and TeamMetric say whether a metric exists for a subject of that kind.
func PlayerMetric(key string) bool { return playerFormulas.find(key) != nil }

// TeamMetric says whether a team has this metric.
func TeamMetric(key string) bool { return teamFormulas.find(key) != nil }

// MatchupMetric says whether a matchup has this metric.
func MatchupMetric(key string) bool { return matchupFormulas.find(key) != nil }

func (f formulas[T]) find(key string) *formula[T] {
	for i := range f {
		if f[i].key == key {
			return &f[i]
		}
	}
	return nil
}
