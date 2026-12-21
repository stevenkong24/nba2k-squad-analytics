package analytics

import "slices"

// The classifications of a matchup.
const (
	Confirmed   = "confirmed"
	Assumed     = "assumed"
	Unavailable = "unavailable"
)

// Coverage says how many games a matchup result rests on, and how well.
type Coverage struct {
	Confirmed   int `json:"confirmed"`
	Assumed     int `json:"assumed"`
	Unavailable int `json:"unavailable"`
	// Several counts confirmed games with more than one opponent. Their totals cannot be divided, so no metric uses them.
	Several int `json:"several_opponents"`
}

// CoverageOf counts the games by classification.
func CoverageOf(list []Appearance) (c Coverage) {
	for _, a := range list {
		switch a.Member.Guarded.Classification {
		case Confirmed:
			c.Confirmed++
			if len(a.Member.Guarded.Opponents) > 1 {
				c.Several++
			}
		case Assumed:
			c.Assumed++
		default:
			c.Unavailable++
		}
	}
	return c
}

// OpenGames lists the games, newest first, in which a matchup still has to be recorded.
func OpenGames(list []Appearance) []Result {
	var games []*Game
	for _, a := range list {
		if a.Member.Guarded.Open && (len(games) == 0 || games[len(games)-1] != a.Game) {
			games = append(games, a.Game)
		}
	}
	return ResultsOf(games)
}

// matchup is a game in which a member guarded exactly one known opponent.
type matchup struct {
	Appearance
	rival Rival
}

func matchupsOf(list []Appearance, confirmedOnly bool) []matchup {
	var out []matchup
	for _, a := range list {
		if g := a.Member.Guarded; len(g.Opponents) == 1 && (g.Classification == Confirmed || g.Classification == Assumed && !confirmedOnly) {
			out = append(out, matchup{a, g.Opponents[0]})
		}
	}
	return out
}

var matchupPlusMinus = perGameOf(func(m matchup) (float64, bool) {
	v, ok := values(m.Member.Line.Pts, m.rival.Line.Pts)
	if !ok {
		return 0, false
	}
	return v[0] - v[1], true
})

var matchupFormulas = formulas[matchup]{
	{key: "opponent_points", compute: opponentPoints},
	{key: "opponent_assists", compute: rivals(func(l Line) *int { return l.Ast })},
	{key: "opponent_rebounds", compute: rivals(func(l Line) *int { return l.Reb })},
	{key: "turnovers_forced", compute: rivals(func(l Line) *int { return l.Tov })},
	{key: "opponent_fg_pct", compute: func(m []matchup) Metric { return FieldGoalPct(lines(m, rivalLine)) }},
	{key: "opponent_three_pct", compute: func(m []matchup) Metric { return ThreePointPct(lines(m, rivalLine)) }},
	{key: "opponent_efg_pct", compute: func(m []matchup) Metric { return EffectiveFieldGoalPct(lines(m, rivalLine)) }},
	{key: "opponent_ts_pct", compute: opponentTrueShooting},
	{key: "steals", compute: own(func(l Line) *int { return l.Stl })},
	{key: "blocks", compute: own(func(l Line) *int { return l.Blk })},
	{key: MarginKey, compute: perGameOf(func(m matchup) (float64, bool) { return margin(m.Game) })},
	{key: plusMinusKey, compute: matchupPlusMinus},
}

var opponentPoints = rivals(func(l Line) *int { return l.Pts })

func opponentTrueShooting(m []matchup) Metric { return TrueShootingPct(lines(m, rivalLine)) }

func rivalLine(m matchup) Line { return m.rival.Line }

func rivals(stat func(Line) *int) func([]matchup) Metric {
	return func(m []matchup) Metric { return PerGame(lines(m, rivalLine), stat) }
}

func own(stat func(Line) *int) func([]matchup) Metric {
	return func(m []matchup) Metric {
		return PerGame(lines(m, func(m matchup) Line { return m.Member.Line }), stat)
	}
}

// Defence is what happened when somebody guarded one known opponent. It describes the pair, not one defender's merit.
type Defence struct {
	PlayerID *string `json:"player_id"`
	BuildID  *string `json:"build_id"`
	// Position and OpponentPosition are set when grouping by position. An unrecorded opponent position is null.
	Position         *string  `json:"position"`
	OpponentPosition *string  `json:"opponent_position"`
	Games            int      `json:"games"`
	Coverage         Coverage `json:"coverage"`
	Metrics          Metrics  `json:"metrics"`
}

// DefenceBy groups matchups by "defender", "build" (a defender with one build) or "position" (ours against theirs).
func DefenceBy(list []Appearance, by string, confirmedOnly bool) []Defence {
	if by == "position" {
		return defenceByPosition(matchupsOf(list, confirmedOnly))
	}
	groups := groupBy(list, func(a Appearance) string {
		if by == "build" {
			return a.Member.PlayerID + ":" + a.Member.BuildID
		}
		return a.Member.PlayerID
	})
	out := []Defence{}
	for _, g := range groups {
		used := matchupsOf(g.items, confirmedOnly)
		d := Defence{PlayerID: &g.items[0].Member.PlayerID, Games: len(used), Coverage: CoverageOf(g.items), Metrics: matchupFormulas.all(used)}
		if by == "build" {
			d.BuildID = &g.items[0].Member.BuildID
		}
		out = append(out, d)
	}
	return out
}

func defenceByPosition(list []matchup) []Defence {
	out := []Defence{}
	for _, g := range groupBy(list, func(m matchup) string { return m.Member.Position + ":" + m.rival.Position }) {
		first := g.items[0]
		d := Defence{Position: &first.Member.Position, Games: len(g.items), Metrics: matchupFormulas.all(g.items),
			Coverage: CoverageOf(appearancesOf(g.items))}
		if first.rival.Position != "" {
			d.OpponentPosition = &first.rival.Position
		}
		out = append(out, d)
	}
	return out
}

func appearancesOf(list []matchup) []Appearance {
	out := make([]Appearance, len(list))
	for i, m := range list {
		out[i] = m.Appearance
	}
	return out
}

type group[T any] struct {
	key   string
	items []T
}

// groupBy collects items with the same key. Groups are sorted by key, so a result never depends on the order of rows.
func groupBy[T any](items []T, key func(T) string) []group[T] {
	at := map[string]int{}
	var out []group[T]
	for _, item := range items {
		k := key(item)
		i, ok := at[k]
		if !ok {
			i = len(out)
			at[k] = i
			out = append(out, group[T]{key: k})
		}
		out[i].items = append(out[i].items, item)
	}
	slices.SortFunc(out, func(a, b group[T]) int {
		if a.key < b.key {
			return -1
		}
		return 1
	})
	return out
}
