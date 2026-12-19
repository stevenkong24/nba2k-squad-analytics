// Package analytics computes statistics from verified box scores. It does no I/O. docs/analytics.md explains the formulas.
package analytics

// FormulaVersion rises whenever any result could change, which makes stored snapshots stale.
const FormulaVersion = 1

// ftaWeight estimates how many possessions a free throw uses. It comes from real basketball, not NBA 2K.
const ftaWeight = 0.44

// Reasons why a metric has no value.
const (
	NoGames     = "no_games"
	NotRecorded = "not_recorded"
	NoAttempts  = "no_attempts"
)

// Metric is one result with the evidence behind it. A nil Value always comes with a reason.
type Metric struct {
	Value             *float64    `json:"value"`
	SampleSize        int         `json:"sample_size"` // games that had every input
	Reliability       Reliability `json:"reliability"`
	Estimate          bool        `json:"estimate"`
	UnavailableReason *string     `json:"unavailable_reason"`
}

// Line is one box-score row, for a player or a team. Nil means not recorded.
type Line struct {
	Minutes, Pts, FGM, FGA, TPM, TPA, FTM, FTA, OReb, DReb, Reb, Ast, Stl, Blk, Tov, PF, PlusMinus *int
}

// Defence is one game seen from the defending side. Team includes AI teammates, because all five players defended.
type Defence struct {
	Team     Line
	Conceded int
}

// PerGame averages one statistic over the games that recorded it.
func PerGame(lines []Line, stat func(Line) *int) Metric {
	return ratio(lines, func(l Line) (float64, float64, bool) {
		v, ok := values(stat(l))
		if !ok {
			return 0, 0, false
		}
		return v[0], 1, true
	})
}

// FieldGoalPct is made over attempted field goals.
func FieldGoalPct(lines []Line) Metric {
	return share(lines, func(l Line) (made, attempted *int) { return l.FGM, l.FGA })
}

// ThreePointPct is made over attempted three-pointers.
func ThreePointPct(lines []Line) Metric {
	return share(lines, func(l Line) (made, attempted *int) { return l.TPM, l.TPA })
}

// FreeThrowPct is made over attempted free throws.
func FreeThrowPct(lines []Line) Metric {
	return share(lines, func(l Line) (made, attempted *int) { return l.FTM, l.FTA })
}

// AssistTurnover is assists per turnover.
func AssistTurnover(lines []Line) Metric {
	return share(lines, func(l Line) (assists, turnovers *int) { return l.Ast, l.Tov })
}

// EffectiveFieldGoalPct counts a made three-pointer as one and a half field goals.
func EffectiveFieldGoalPct(lines []Line) Metric {
	return ratio(lines, func(l Line) (float64, float64, bool) {
		v, ok := values(l.FGM, l.TPM, l.FGA)
		if !ok {
			return 0, 0, false
		}
		return v[0] + 0.5*v[1], v[2], true
	})
}

// TrueShootingPct is points per two shooting possessions.
func TrueShootingPct(lines []Line) Metric {
	return ratio(lines, func(l Line) (float64, float64, bool) {
		v, ok := values(l.Pts, l.FGA, l.FTA)
		if !ok {
			return 0, 0, false
		}
		return v[0], 2 * (v[1] + ftaWeight*v[2]), true
	})
}

// WinRate is wins over games.
func WinRate(wins, games int) Metric { return metric(float64(wins), float64(games), games, games) }

// Possessions estimates how many possessions a team used per game.
func Possessions(team []Line) Metric {
	m := ratio(team, func(l Line) (float64, float64, bool) {
		p, ok := possessions(l)
		return p, 1, ok
	})
	m.Estimate = true
	return m
}

// OffensiveRating estimates points scored per 100 possessions.
func OffensiveRating(team []Line) Metric {
	m := ratio(team, func(l Line) (float64, float64, bool) {
		p, ok := possessions(l)
		pts, okPts := values(l.Pts)
		if !ok || !okPts {
			return 0, 0, false
		}
		return 100 * pts[0], p, true
	})
	m.Estimate = true
	return m
}

// DefensiveRating estimates points conceded per 100 possessions.
func DefensiveRating(games []Defence) Metric {
	m := ratio(games, func(g Defence) (float64, float64, bool) {
		p, ok := possessions(g.Team)
		return 100 * float64(g.Conceded), p, ok
	})
	m.Estimate = true
	return m
}

// SubtractAI removes AI teammates from our team totals. A total becomes unknown when an AI teammate's value is unknown.
func SubtractAI(team Line, ai ...Line) Line {
	for _, a := range ai {
		total, part := team.counts(), a.counts()
		for i := range total {
			if *total[i] == nil || *part[i] == nil {
				*total[i] = nil
				continue
			}
			v := **total[i] - **part[i]
			*total[i] = &v
		}
	}
	// Neither adds up across teammates.
	team.Minutes, team.PlusMinus = nil, nil
	return team
}

func (l *Line) counts() []**int {
	return []**int{&l.Pts, &l.FGM, &l.FGA, &l.TPM, &l.TPA, &l.FTM, &l.FTA, &l.OReb, &l.DReb, &l.Reb, &l.Ast, &l.Stl, &l.Blk,
		&l.Tov, &l.PF}
}

func possessions(l Line) (float64, bool) {
	v, ok := values(l.FGA, l.FTA, l.OReb, l.Tov)
	if !ok {
		return 0, false
	}
	return v[0] + ftaWeight*v[1] - v[2] + v[3], true
}

func share(lines []Line, parts func(Line) (numerator, denominator *int)) Metric {
	return ratio(lines, func(l Line) (float64, float64, bool) {
		v, ok := values(parts(l))
		if !ok {
			return 0, 0, false
		}
		return v[0], v[1], true
	})
}

// ratio divides sums by sums, using only the games for which parts returns true.
func ratio[T any](games []T, parts func(T) (numerator, denominator float64, ok bool)) Metric {
	var n, d float64
	used := 0
	for _, g := range games {
		if gn, gd, ok := parts(g); ok {
			n, d, used = n+gn, d+gd, used+1
		}
	}
	return metric(n, d, used, len(games))
}

func metric(numerator, denominator float64, used, games int) Metric {
	m := Metric{SampleSize: used, Reliability: ReliabilityOf(used)}
	reason := ""
	switch {
	case games == 0:
		reason = NoGames
	case used == 0:
		reason = NotRecorded
	case denominator <= 0:
		reason = NoAttempts
	default:
		v := numerator / denominator
		m.Value = &v
		return m
	}
	m.UnavailableReason = &reason
	return m
}

// values reads every input, or reports false when any is missing.
func values(in ...*int) ([]float64, bool) {
	out := make([]float64, len(in))
	for i, p := range in {
		if p == nil {
			return nil, false
		}
		out[i] = float64(*p)
	}
	return out, true
}
