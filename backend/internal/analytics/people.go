package analytics

// PositionSplit is the part of a summary that was played at one position.
type PositionSplit struct {
	Position string `json:"position"`
	// OutOfPosition counts the games in which the build has another position.
	OutOfPosition int `json:"out_of_position_games"`
	Summary
}

// ByPosition splits appearances by position played.
func ByPosition(list []Appearance, squadWinRate float64) []PositionSplit {
	out := []PositionSplit{}
	for _, g := range groupBy(list, func(a Appearance) string { return a.Member.Position }) {
		s := PositionSplit{Position: g.key, Summary: PlayerSummary(g.items, squadWinRate)}
		for _, a := range g.items {
			if a.Member.BuildPosition != a.Member.Position {
				s.OutOfPosition++
			}
		}
		out = append(out, s)
	}
	return out
}

// Entry is one subject in a list, such as a player, a build or a lineup.
type Entry struct {
	ID string `json:"id"`
	// Rank is null with fewer than 5 games, or without a value to rank by.
	Rank *int `json:"rank"`
	Summary
}

// By groups appearances by a key of the member, such as its build.
func By(list []Appearance, key func(Member) string, squadWinRate float64) []Entry {
	out := []Entry{}
	for _, g := range groupBy(list, func(a Appearance) string { return key(*a.Member) }) {
		out = append(out, Entry{ID: g.key, Summary: PlayerSummary(g.items, squadWinRate)})
	}
	return out
}

// Together compares a subject's games with one teammate, or one teammate's build, against its other games. It shows an
// association. It does not show that the teammate is the cause.
type Together struct {
	ID      string  `json:"id"`
	With    Summary `json:"with"`
	Without Summary `json:"without"`
	// Difference is with minus without. A metric is left out when either side has fewer than 5 games with it.
	Difference map[string]float64 `json:"difference"`
}

// WithAndWithout compares a subject with each teammate that key names.
func WithAndWithout(list []Appearance, key func(Member) string, squadWinRate float64) []Together {
	var pairs []pair
	for _, a := range list {
		for i := range a.Game.Members {
			if m := a.Game.Members[i]; m.PlayerID != a.Member.PlayerID {
				pairs = append(pairs, pair{key(m), a})
			}
		}
	}
	out := []Together{}
	for _, g := range groupBy(pairs, func(p pair) string { return p.teammate }) {
		in := map[*Game]bool{}
		for _, p := range g.items {
			in[p.Game] = true
		}
		var with, without []Appearance
		for _, a := range list {
			if in[a.Game] {
				with = append(with, a)
			} else {
				without = append(without, a)
			}
		}
		t := Together{g.key, PlayerSummary(with, squadWinRate), PlayerSummary(without, squadWinRate), map[string]float64{}}
		for name, m := range t.With.Metrics {
			other := t.Without.Metrics[name]
			if m.Value != nil && other.Value != nil && m.Reliability != Insufficient && other.Reliability != Insufficient {
				t.Difference[name] = *m.Value - *other.Value
			}
		}
		out = append(out, t)
	}
	return out
}

type pair struct {
	teammate string
	Appearance
}
