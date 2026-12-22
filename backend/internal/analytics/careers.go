package analytics

// Career adds up what one player did in every counted game.
type Career struct {
	PlayerID string        `json:"player_id"`
	Games    int           `json:"games"`
	Totals   []CareerTotal `json:"totals"`
}

// CareerTotal is a running total and the next round number above it.
type CareerTotal struct {
	Key string `json:"key"`
	// Total is nil when no game recorded the value. With Missing games it is a least value, not the whole.
	Total     *int `json:"total"`
	Missing   int  `json:"missing_games"`
	Next      int  `json:"next"`
	Remaining int  `json:"remaining"`
}

// careerStats have the distance between two milestones, chosen so that each takes a similar number of games.
var careerStats = []struct {
	key  string
	step int
	of   func(Line) *int
}{
	{"points", 250, func(l Line) *int { return l.Pts }},
	{"rebounds", 100, func(l Line) *int { return l.Reb }},
	{"assists", 100, func(l Line) *int { return l.Ast }},
	{"steals", 50, func(l Line) *int { return l.Stl }},
	{"blocks", 50, func(l Line) *int { return l.Blk }},
	{"three_made", 50, func(l Line) *int { return l.TPM }},
}

// CareersOf describes every player in the games, in a fixed order that is no ranking.
func CareersOf(games []*Game) []Career {
	out := []Career{}
	for _, p := range byPlayer(games) {
		c := Career{PlayerID: p.key, Games: len(p.items)}
		for _, s := range careerStats {
			t, sum := CareerTotal{Key: s.key}, 0
			for _, a := range p.items {
				if v := s.of(a.Member.Line); v != nil {
					sum += *v
				} else {
					t.Missing++
				}
			}
			if t.Missing < len(p.items) {
				t.Total = &sum
			}
			t.Next = (sum/s.step + 1) * s.step // a total on a milestone has reached it
			t.Remaining = t.Next - sum
			c.Totals = append(c.Totals, t)
		}
		out = append(out, c)
	}
	return out
}
