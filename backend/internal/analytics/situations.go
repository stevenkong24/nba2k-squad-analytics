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

// laterGames is the group that holds the fourth game of a session and every later one.
const laterGames = 4

// SessionOrder splits games by their place in the session. Later games also differ in lineups and opponents, so a
// change is no proof that anybody was tired.
type SessionOrder struct {
	Items   []OrderSplit `json:"items"` // only places that were played
	Undated int          `json:"undated_games"`
}

// OrderSplit is every game with one place in its session.
type OrderSplit struct {
	Place   int             `json:"place"` // 4 is the fourth and later
	Team    Summary         `json:"team"`
	Players []PlayerInOrder `json:"players"`
}

// PlayerInOrder is one player in those games.
type PlayerInOrder struct {
	PlayerID string `json:"player_id"`
	Summary
}

// SessionOrderOf splits games, oldest first. A game without a time has no place.
func SessionOrderOf(games []*Game, squadWinRate float64) SessionOrder {
	out := SessionOrder{Items: []OrderSplit{}, Undated: SessionsOf(games).Undated}
	var places [laterGames][]*Game
	for _, s := range sessions(games) {
		for i, g := range s.list {
			at := min(i, laterGames-1)
			places[at] = append(places[at], g)
		}
	}
	for i, list := range places {
		if len(list) == 0 {
			break
		}
		split := OrderSplit{Place: i + 1, Team: TeamSummary(list, squadWinRate), Players: []PlayerInOrder{}}
		for _, p := range byPlayer(list) {
			split.Players = append(split.Players, PlayerInOrder{p.key, PlayerSummary(p.items, squadWinRate)})
		}
		out.Items = append(out.Items, split)
	}
	return out
}

// topHeavyShare is the top scorer's share of our players' points from which a game is top-heavy. An even share of
// four is 25%, so this is a judgement: clearly more than one's part.
const topHeavyShare = 0.4

// Balance compares games in which one player carried the scoring with the others. It shows an association.
type Balance struct {
	Limit    float64 `json:"limit"`
	Balanced Summary `json:"balanced"`
	TopHeavy Summary `json:"top_heavy"`
	// LeftOut games lack a player's points or one of the four players, so shares cannot be compared.
	LeftOut int `json:"left_out_games"`
}

// BalanceOf splits games by the top scorer's share of the registered players' points.
func BalanceOf(games []*Game, squadWinRate float64) Balance {
	out := Balance{Limit: topHeavyShare}
	var balanced, heavy []*Game
	for _, g := range games {
		top, total, complete := 0, 0, len(g.Members) == squadSize
		for _, m := range g.Members {
			if m.Line.Pts == nil {
				complete = false
				break
			}
			top, total = max(top, *m.Line.Pts), total+*m.Line.Pts
		}
		switch {
		case !complete || total == 0:
			out.LeftOut++
		case float64(top) >= topHeavyShare*float64(total):
			heavy = append(heavy, g)
		default:
			balanced = append(balanced, g)
		}
	}
	out.Balanced, out.TopHeavy = TeamSummary(balanced, squadWinRate), TeamSummary(heavy, squadWinRate)
	return out
}
