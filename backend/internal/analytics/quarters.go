package analytics

const quarters = 4

// Period is the score of one quarter or overtime. Nil means not recorded.
type Period struct{ Ours, Theirs *int }

// QuarterSplit is how one quarter went over every game that recorded it for both teams.
type QuarterSplit struct {
	Quarter  int    `json:"quarter"`
	Scored   Metric `json:"scored"`
	Conceded Metric `json:"conceded"`
	Margin   Metric `json:"margin"`
	Won      int    `json:"won"`
	Tied     int    `json:"tied"`
	Lost     int    `json:"lost"`
}

// Checkpoint is how games ended, by who led after some quarters.
type Checkpoint struct {
	After     int      `json:"after"` // quarters played
	Leading   Record   `json:"leading"`
	Tied      Record   `json:"tied"`
	Trailing  Record   `json:"trailing"`
	Comebacks []Result `json:"comebacks"`  // won after trailing here, newest first
	LostLeads []Result `json:"lost_leads"` // lost after leading here, newest first
}

// Quarters says when games are won and lost. The scores include AI teammates, whose points per quarter nobody knows.
type Quarters struct {
	Games       int            `json:"games"` // with at least one usable quarter
	Quarters    []QuarterSplit `json:"quarters"`
	Checkpoints []Checkpoint   `json:"checkpoints"`
	Overtime    Record         `json:"overtime"`
	// Games left out completely.
	EndedEarly  int `json:"ended_early_games"`
	Conflicts   int `json:"conflict_games"` // the quarters do not add up to the score
	NotRecorded int `json:"not_recorded_games"`
}

// NewQuarters summarises games, which are oldest first.
func NewQuarters(games []*Game, squadWinRate float64) Quarters {
	out := Quarters{Quarters: []QuarterSplit{}, Checkpoints: []Checkpoint{}}
	var usable, overtime []*Game
	for _, g := range games {
		switch {
		case g.EndedEarly:
			out.EndedEarly++
		case g.periodsConflict():
			out.Conflicts++
		case !g.anyPeriod():
			out.NotRecorded++
		default:
			usable = append(usable, g)
			if len(g.Periods) > quarters {
				overtime = append(overtime, g)
			}
		}
	}
	out.Games, out.Overtime = len(usable), recordOf(overtime, squadWinRate)
	for q := range quarters {
		split := QuarterSplit{Quarter: q + 1}
		value := func(pick func(ours, theirs int) int) Metric {
			return perGameOf(func(g *Game) (float64, bool) {
				ours, theirs, ok := g.period(q)
				return float64(pick(ours, theirs)), ok
			})(usable)
		}
		split.Scored = value(func(ours, _ int) int { return ours })
		split.Conceded = value(func(_, theirs int) int { return theirs })
		split.Margin = value(func(ours, theirs int) int { return ours - theirs })
		for _, g := range usable {
			ours, theirs, ok := g.period(q)
			switch {
			case !ok:
			case ours > theirs:
				split.Won++
			case ours < theirs:
				split.Lost++
			default:
				split.Tied++
			}
		}
		out.Quarters = append(out.Quarters, split)
	}
	for _, after := range []int{2, 3} {
		out.Checkpoints = append(out.Checkpoints, checkpoint(usable, after, squadWinRate))
	}
	return out
}

func checkpoint(games []*Game, after int, squadWinRate float64) Checkpoint {
	var leading, tied, trailing, comebacks, lost []*Game
	for _, g := range games {
		ours, theirs, ok := g.scoreAfter(after)
		switch {
		case !ok:
		case ours > theirs:
			leading = append(leading, g)
			if !g.Won {
				lost = append(lost, g)
			}
		case ours < theirs:
			trailing = append(trailing, g)
			if g.Won {
				comebacks = append(comebacks, g)
			}
		default:
			tied = append(tied, g)
		}
	}
	return Checkpoint{after, recordOf(leading, squadWinRate), recordOf(tied, squadWinRate), recordOf(trailing, squadWinRate),
		ResultsOf(comebacks), ResultsOf(lost)}
}

// period returns both scores of one period, counted from 0.
func (g *Game) period(i int) (ours, theirs int, ok bool) {
	if i >= len(g.Periods) || g.Periods[i].Ours == nil || g.Periods[i].Theirs == nil {
		return 0, 0, false
	}
	return *g.Periods[i].Ours, *g.Periods[i].Theirs, true
}

// scoreAfter adds up the first periods, or reports false when one is missing.
func (g *Game) scoreAfter(periods int) (ours, theirs int, ok bool) {
	for i := range periods {
		o, t, ok := g.period(i)
		if !ok {
			return 0, 0, false
		}
		ours, theirs = ours+o, theirs+t
	}
	return ours, theirs, true
}

func (g *Game) anyPeriod() bool {
	for i := range quarters {
		if _, _, ok := g.period(i); ok {
			return true
		}
	}
	return false
}

// periodsConflict tells whether a side's quarters are complete and do not add up to its score. One was misread, and
// nobody knows which.
func (g *Game) periodsConflict() bool {
	differs := func(score int, side func(Period) *int) bool {
		sum := 0
		for _, p := range g.Periods {
			v := side(p)
			if v == nil {
				return false
			}
			sum += *v
		}
		return len(g.Periods) >= quarters && sum != score
	}
	return differs(g.Scored, func(p Period) *int { return p.Ours }) || differs(g.Conceded, func(p Period) *int { return p.Theirs })
}
