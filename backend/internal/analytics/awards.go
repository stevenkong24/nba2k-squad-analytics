package analytics

import "time"

// monthlyGames is how many games with a value a player needs in a month for its award, as for a ranking.
const monthlyGames = lowFrom

// Award goes to whoever has the highest value, and to all of them when it is shared. Nobody gets one without a value.
type Award struct {
	Key     string        `json:"key"` // player, scorer, matchup or improved
	Winners []AwardWinner `json:"winners"`
}

// AwardWinner is one holder of an award.
type AwardWinner struct {
	PlayerID string  `json:"player_id"`
	Value    float64 `json:"value"`
	Games    int     `json:"games"`         // with the value
	Assumed  int     `json:"assumed_games"` // of a matchup award: games in which nobody confirmed whom they guarded
}

// Month is one calendar month and its awards.
type Month struct {
	Month  string  `json:"month"` // such as 2026-12
	Games  int     `json:"games"`
	Awards []Award `json:"awards"`
}

// MonthsOf gives the awards of each month in which dated games were played, newest first.
func MonthsOf(games []*Game, zone *time.Location) []Month {
	out := []Month{}
	var earlier, now []*Game
	name := ""
	finish := func() {
		if len(now) > 0 {
			out = append([]Month{{name, len(now), awardsOf(now, earlier, monthlyGames)}}, out...)
		}
		earlier, now = append(earlier, now...), nil
	}
	for _, g := range games {
		if g.PlayedAt == nil {
			continue
		}
		if month := g.PlayedAt.In(zone).Format("2006-01"); month != name {
			finish()
			name = month
		}
		now = append(now, g)
	}
	finish()
	return out
}

// awardsOf compares players over one period. least is how many games with the value a player needs in it. Improvement
// is measured against the player's earlier games, of which it always takes 5.
func awardsOf(period, earlier []*Game, least int) []Award {
	before := map[string]Metric{}
	for _, p := range byPlayer(earlier) {
		before[p.key] = gameScoreOf(p.items)
	}
	awards := []Award{{Key: "player"}, {Key: "scorer"}, {Key: "matchup"}, {Key: "improved"}}
	for _, p := range byPlayer(period) {
		give := func(award int, m Metric, value func(float64) float64, assumed int) {
			if m.Value == nil || m.SampleSize < least {
				return
			}
			awards[award].offer(AwardWinner{p.key, value(*m.Value), m.SampleSize, assumed})
		}
		same := func(v float64) float64 { return v }
		score := gameScoreOf(p.items)
		give(0, score, same, 0)
		give(1, PerGame(lines(p.items, func(a Appearance) Line { return a.Member.Line }), func(l Line) *int { return l.Pts }), same, 0)
		guarded, assumed := matchupsOf(p.items, false), 0
		for _, m := range guarded {
			if _, ok := values(m.Member.Line.Pts, m.rival.Line.Pts); ok && m.Member.Guarded.Classification == Assumed {
				assumed++
			}
		}
		give(2, matchupPlusMinus(guarded), same, assumed)
		if old := before[p.key]; old.Value != nil && old.SampleSize >= lowFrom && score.Value != nil && *score.Value > *old.Value {
			give(3, score, func(v float64) float64 { return v - *old.Value }, 0)
		}
	}
	out := []Award{}
	for _, a := range awards {
		if len(a.Winners) > 0 {
			out = append(out, a)
		}
	}
	return out
}

func gameScoreOf(list []Appearance) Metric {
	return GameScore(lines(list, func(a Appearance) Line { return a.Member.Line }))
}

func (a *Award) offer(w AwardWinner) {
	switch {
	case len(a.Winners) == 0 || !sameValue(w.Value, a.Winners[0].Value) && w.Value > a.Winners[0].Value:
		a.Winners = []AwardWinner{w}
	case sameValue(w.Value, a.Winners[0].Value):
		a.Winners = append(a.Winners, w)
	}
}
