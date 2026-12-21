package analytics

// Metrics holds results by key. The keys are the ones the API accepts for trends and rankings.
type Metrics map[string]Metric

// formula computes one metric. An estimate only approximates what it is named after.
type formula[T any] struct {
	key      string
	compute  func([]T) Metric
	estimate bool
}

type formulas[T any] []formula[T]

func (f formulas[T]) all(items []T) Metrics {
	out := Metrics{}
	for _, one := range f {
		m := one.compute(items)
		m.Estimate = one.estimate
		out[one.key] = m
	}
	return out
}

// Keys of metrics that other code names.
const (
	WinRateKey   = "win_rate"
	MarginKey    = "margin"
	plusMinusKey = "matchup_plus_minus"
)

// lowerIsBetter lists what a ranking sorts upwards.
var lowerIsBetter = map[string]bool{"turnovers": true, "fouls": true, "points_conceded": true, "opponent_fg_pct": true,
	"opponent_three_pct": true, "opponent_efg_pct": true, "opponent_rebounds": true, "opponent_points": true, "opponent_assists": true}

// box lists the statistics that a player and a team share.
func box[T any](line func(T) Line) formulas[T] {
	per := func(key string, stat func(Line) *int) formula[T] {
		return formula[T]{key: key, compute: func(items []T) Metric { return PerGame(lines(items, line), stat) }}
	}
	of := func(key string, f func([]Line) Metric) formula[T] {
		return formula[T]{key: key, compute: func(items []T) Metric { return f(lines(items, line)) }}
	}
	return formulas[T]{
		per("rebounds", func(l Line) *int { return l.Reb }), per("assists", func(l Line) *int { return l.Ast }),
		per("steals", func(l Line) *int { return l.Stl }), per("blocks", func(l Line) *int { return l.Blk }),
		per("turnovers", func(l Line) *int { return l.Tov }), per("fouls", func(l Line) *int { return l.PF }),
		per("fgm", func(l Line) *int { return l.FGM }), per("fga", func(l Line) *int { return l.FGA }),
		per("three_made", func(l Line) *int { return l.TPM }), per("three_attempts", func(l Line) *int { return l.TPA }),
		per("two_made", TwoMade), per("two_attempts", TwoAttempts),
		per("ftm", func(l Line) *int { return l.FTM }), per("fta", func(l Line) *int { return l.FTA }),
		of("two_pct", TwoPointPct),
		of("fg_pct", FieldGoalPct), of("three_pct", ThreePointPct), of("ft_pct", FreeThrowPct),
		of("efg_pct", EffectiveFieldGoalPct), of("ts_pct", TrueShootingPct), of("ast_to", AssistTurnover),
	}
}

func lines[T any](items []T, line func(T) Line) []Line {
	out := make([]Line, len(items))
	for i, item := range items {
		out[i] = line(item)
	}
	return out
}

var playerFormulas = append(box(func(a Appearance) Line { return a.Member.Line }), formulas[Appearance]{
	{key: WinRateKey, compute: func(list []Appearance) Metric { return winRate(gamesOf(list)) }},
	{key: "points", compute: func(list []Appearance) Metric {
		return PerGame(lines(list, func(a Appearance) Line { return a.Member.Line }), func(l Line) *int { return l.Pts })
	}},
	{key: GameScoreKey, compute: func(list []Appearance) Metric {
		return GameScore(lines(list, func(a Appearance) Line { return a.Member.Line }))
	}},
	{key: "rebound_share", estimate: true, compute: ratioOf(func(a Appearance) (float64, float64, bool) {
		v, ok := values(a.Member.Line.Reb, a.Game.Ours.Reb, a.Game.Opponent.Reb)
		if !ok {
			return 0, 0, false
		}
		return v[0], v[1] + v[2], true
	})},
	{key: "usage_proxy", estimate: true, compute: ratioOf(func(a Appearance) (float64, float64, bool) {
		mine, ok := possessions(a.Member.Line)
		team, complete := possessions(a.Game.Ours)
		return mine, team, ok && complete
	})},
	{key: "scoring_share", compute: ratioOf(func(a Appearance) (float64, float64, bool) {
		v, ok := values(a.Member.Line.Pts, a.Game.Ours.Pts)
		if !ok {
			return 0, 0, false
		}
		return v[0], v[1], true
	})},
	{key: plusMinusKey, compute: func(list []Appearance) Metric {
		return matchupPlusMinus(matchupsOf(list, false))
	}},
}...)

// possessions estimates how many possessions ended with this player or team.
func possessions(l Line) (float64, bool) {
	v, ok := values(l.FGA, l.FTA, l.Tov)
	if !ok {
		return 0, false
	}
	return v[0] + ftaWeight*v[1] + v[2], true
}

var teamFormulas = append(box(func(g *Game) Line { return g.Ours }), formulas[*Game]{
	{key: WinRateKey, compute: winRate},
	{key: "points_scored", compute: perGameOf(func(g *Game) (float64, bool) { return float64(g.Scored), true })},
	{key: "points_conceded", compute: perGameOf(func(g *Game) (float64, bool) { return float64(g.Conceded), true })},
	{key: MarginKey, compute: perGameOf(margin)},
	{key: "opponent_fg_pct", compute: opponents(FieldGoalPct)},
	{key: "opponent_three_pct", compute: opponents(ThreePointPct)},
	{key: "opponent_efg_pct", compute: opponents(EffectiveFieldGoalPct)},
	{key: "turnovers_forced", compute: opponents(func(l []Line) Metric { return PerGame(l, func(l Line) *int { return l.Tov }) })},
	{key: "opponent_rebounds", compute: opponents(func(l []Line) Metric { return PerGame(l, func(l Line) *int { return l.Reb }) })},
	{key: "rebound_margin", compute: perGameOf(func(g *Game) (float64, bool) {
		v, ok := values(g.Ours.Reb, g.Opponent.Reb)
		if !ok {
			return 0, false
		}
		return v[0] - v[1], true
	})},
}...)

func margin(g *Game) (float64, bool) { return float64(g.Scored - g.Conceded), true }

func opponents(f func([]Line) Metric) func([]*Game) Metric {
	return func(games []*Game) Metric { return f(lines(games, func(g *Game) Line { return g.Opponent })) }
}

func winRate(games []*Game) Metric { return WinRate(wins(games), len(games)) }

func wins(games []*Game) (n int) {
	for _, g := range games {
		if g.Won {
			n++
		}
	}
	return n
}

// perGameOf averages a value over the games that have it.
func perGameOf[T any](value func(T) (float64, bool)) func([]T) Metric {
	return ratioOf(func(item T) (float64, float64, bool) {
		v, ok := value(item)
		return v, 1, ok
	})
}

// ratioOf divides sums by sums, using only the items for which parts returns true.
func ratioOf[T any](parts func(T) (numerator, denominator float64, ok bool)) func([]T) Metric {
	return func(items []T) Metric {
		var n, d float64
		used := 0
		for _, item := range items {
			if in, id, ok := parts(item); ok {
				n, d, used = n+in, d+id, used+1
			}
		}
		return metric(n, d, used, len(items))
	}
}

// Summary is a record with every metric of the same games.
type Summary struct {
	Record  Record  `json:"record"`
	Metrics Metrics `json:"metrics"`
}

// PlayerSummary summarises what members did themselves. squadWinRate is what small samples are pulled towards.
func PlayerSummary(list []Appearance, squadWinRate float64) Summary {
	return Summary{recordOf(gamesOf(list), squadWinRate), playerFormulas.all(list)}
}

// TeamSummary summarises what the team did.
func TeamSummary(games []*Game, squadWinRate float64) Summary {
	return Summary{recordOf(games, squadWinRate), teamFormulas.all(games)}
}

func recordOf(games []*Game, squadWinRate float64) Record {
	return NewRecord(wins(games), len(games), squadWinRate)
}

// SquadWinRate is the squad's average, or one half before the first game.
func SquadWinRate(games []*Game) float64 {
	if len(games) == 0 {
		return 0.5
	}
	return float64(wins(games)) / float64(len(games))
}
