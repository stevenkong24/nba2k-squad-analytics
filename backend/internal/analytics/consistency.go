package analytics

import (
	"math"
	"slices"
)

// farFromUsual is how many points, or points of Game Score, a game must be from a player's median to be a big or a poor
// one. It is a judgement. A fixed distance is the same yardstick for everyone, so a steady player has few of both.
const farFromUsual = 5

// Spread says how much one statistic differs from game to game.
type Spread struct {
	SampleSize  int         `json:"sample_size"` // games that recorded it
	Reliability Reliability `json:"reliability"`
	Low         *float64    `json:"low"`
	Median      *float64    `json:"median"`
	High        *float64    `json:"high"`
	// The middle half of the games lies between the quartiles. These four are nil with fewer than 5 games.
	LowerQuartile *float64 `json:"lower_quartile"`
	UpperQuartile *float64 `json:"upper_quartile"`
	Big           *int     `json:"big_games"`  // 5 or more above the median
	Poor          *int     `json:"poor_games"` // 5 or more below it
}

// Consistency is how steady one player is.
type Consistency struct {
	PlayerID  string `json:"player_id"`
	Points    Spread `json:"points"`
	GameScore Spread `json:"game_score"`
}

// ConsistencyOf describes every player in the games, in a fixed order that is no ranking.
func ConsistencyOf(games []*Game) []Consistency {
	out := []Consistency{}
	for _, g := range groupBy(Appearances(games, func(Member) bool { return true }), func(a Appearance) string { return a.Member.PlayerID }) {
		var points, scores []float64
		for _, a := range g.items {
			if v, ok := values(a.Member.Line.Pts); ok {
				points = append(points, v[0])
			}
			if v := GameScore([]Line{a.Member.Line}).Value; v != nil {
				scores = append(scores, *v)
			}
		}
		out = append(out, Consistency{g.key, spreadOf(points), spreadOf(scores)})
	}
	return out
}

func spreadOf(list []float64) Spread {
	out := Spread{SampleSize: len(list), Reliability: ReliabilityOf(len(list))}
	if len(list) == 0 {
		return out
	}
	sorted := slices.Sorted(slices.Values(list))
	at := func(share float64) *float64 {
		place := share * float64(len(sorted)-1)
		below := math.Floor(place)
		v := sorted[int(below)]
		if rest := place - below; rest > 0 {
			v += rest * (sorted[int(below)+1] - v)
		}
		return &v
	}
	out.Low, out.Median, out.High = at(0), at(0.5), at(1)
	if out.Reliability == Insufficient {
		return out
	}
	out.LowerQuartile, out.UpperQuartile = at(0.25), at(0.75)
	big, poor := 0, 0
	for _, v := range sorted {
		if v >= *out.Median+farFromUsual {
			big++
		} else if v <= *out.Median-farFromUsual {
			poor++
		}
	}
	out.Big, out.Poor = &big, &poor
	return out
}
