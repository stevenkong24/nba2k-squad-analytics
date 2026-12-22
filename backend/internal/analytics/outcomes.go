package analytics

// Outcomes compares the squad's wins with its losses. It shows an association, not what decides games.
type Outcomes struct {
	Won  Summary `json:"won"`
	Lost Summary `json:"lost"`
	// Difference is wins minus losses. It leaves out a metric when either side has fewer than 5 games with it, and the
	// metrics that follow from the result itself.
	Difference      map[string]float64 `json:"difference"`
	GuestGames      int                `json:"guest_games"`
	EndedEarlyGames int                `json:"ended_early_games"`
}

// NewOutcomes splits games by result.
func NewOutcomes(games []*Game, squadWinRate float64) Outcomes {
	var won, lost []*Game
	for _, g := range games {
		if g.Won {
			won = append(won, g)
		} else {
			lost = append(lost, g)
		}
	}
	out := Outcomes{Won: TeamSummary(won, squadWinRate), Lost: TeamSummary(lost, squadWinRate)}
	out.Difference = difference(out.Won.Metrics, out.Lost.Metrics)
	for _, key := range []string{WinRateKey, MarginKey, "points_scored", "points_conceded"} {
		delete(out.Difference, key)
	}
	out.GuestGames, out.EndedEarlyGames = notes(games)
	return out
}

// difference is a minus b for each metric that has at least 5 games on both sides.
func difference(a, b Metrics) map[string]float64 {
	out := map[string]float64{}
	for name, m := range a {
		other := b[name]
		if m.Value != nil && other.Value != nil && m.Reliability != Insufficient && other.Reliability != Insufficient {
			out[name] = *m.Value - *other.Value
		}
	}
	return out
}
