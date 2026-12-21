// Package analytics computes statistics from verified box scores. It does no I/O. docs/analytics.md explains the formulas.
package analytics

// FormulaVersion rises whenever any result could change, which makes stored snapshots stale.
const FormulaVersion = 5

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
	Pts *int `json:"pts"`
	FGM *int `json:"fgm"`
	FGA *int `json:"fga"`
	TPM *int `json:"tpm"`
	TPA *int `json:"tpa"`
	FTM *int `json:"ftm"`
	FTA *int `json:"fta"`
	Reb *int `json:"reb"`
	Ast *int `json:"ast"`
	Stl *int `json:"stl"`
	Blk *int `json:"blk"`
	Tov *int `json:"tov"`
	PF  *int `json:"pf"`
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

// TwoPointPct is made over attempted two-pointers: field goals that are not three-pointers.
func TwoPointPct(lines []Line) Metric {
	return share(lines, func(l Line) (made, attempted *int) { return TwoMade(l), TwoAttempts(l) })
}

// TwoMade is FGM − 3PM, or nil when either is missing.
func TwoMade(l Line) *int { return minus(l.FGM, l.TPM) }

// TwoAttempts is FGA − 3PA, or nil when either is missing.
func TwoAttempts(l Line) *int { return minus(l.FGA, l.TPA) }

func minus(a, b *int) *int {
	if a == nil || b == nil {
		return nil
	}
	v := *a - *b
	return &v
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
	return ratio(lines, trueShooting)
}

// trueShooting returns the points and twice the shooting possessions of one line.
func trueShooting(l Line) (points, attempts float64, ok bool) {
	v, ok := values(l.Pts, l.FGA, l.FTA)
	if !ok {
		return 0, 0, false
	}
	return v[0], 2 * (v[1] + ftaWeight*v[2]), true
}

// WinRate is wins over games.
func WinRate(wins, games int) Metric { return metric(float64(wins), float64(games), games, games) }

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
	return team
}

func (l *Line) counts() []**int {
	return []**int{&l.Pts, &l.FGM, &l.FGA, &l.TPM, &l.TPA, &l.FTM, &l.FTA, &l.Reb, &l.Ast, &l.Stl, &l.Blk,
		&l.Tov, &l.PF}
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
func ratio(games []Line, parts func(Line) (numerator, denominator float64, ok bool)) Metric {
	return ratioOf(parts)(games)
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
