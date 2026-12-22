package analytics

// closeMargin is the largest final margin of a close game: two possessions, a judgement.
const closeMargin = 5

// Closeness compares close games with the others, for the squad and each player. It shows an association.
type Closeness struct {
	Limit   int               `json:"limit"`
	Team    CloseSplit        `json:"team"`
	Players []PlayerCloseness `json:"players"`
	// EndedEarly games are on neither side, because their score was not final.
	EndedEarly int `json:"ended_early_games"`
}

// CloseSplit is one subject on both sides.
type CloseSplit struct {
	Close Summary `json:"close"`
	Other Summary `json:"other"`
	// Difference is close minus other. A metric is left out when either side has fewer than 5 games with it.
	Difference map[string]float64 `json:"difference"`
}

// PlayerCloseness is one player on both sides.
type PlayerCloseness struct {
	PlayerID string `json:"player_id"`
	CloseSplit
}

// ClosenessOf splits games by their final margin.
func ClosenessOf(games []*Game, squadWinRate float64) Closeness {
	out := Closeness{Limit: closeMargin, Players: []PlayerCloseness{}}
	var tight, other []*Game
	for _, g := range games {
		switch margin := g.Scored - g.Conceded; {
		case g.EndedEarly:
			out.EndedEarly++
		case max(margin, -margin) <= closeMargin:
			tight = append(tight, g)
		default:
			other = append(other, g)
		}
	}
	split := func(a, b Summary) CloseSplit { return CloseSplit{a, b, difference(a.Metrics, b.Metrics)} }
	out.Team = split(TeamSummary(tight, squadWinRate), TeamSummary(other, squadWinRate))
	delete(out.Team.Difference, MarginKey) // the split is made by it
	near := map[*Game]bool{}
	for _, g := range tight {
		near[g] = true
	}
	for _, p := range byPlayer(append(tight, other...)) {
		var a, b []Appearance
		for _, one := range p.items {
			if near[one.Game] {
				a = append(a, one)
			} else {
				b = append(b, one)
			}
		}
		out.Players = append(out.Players, PlayerCloseness{p.key, split(PlayerSummary(a, squadWinRate), PlayerSummary(b, squadWinRate))})
	}
	return out
}

// byPlayer groups every member's appearances.
func byPlayer(games []*Game) []group[Appearance] {
	return groupBy(Appearances(games, func(Member) bool { return true }), func(a Appearance) string { return a.Member.PlayerID })
}
