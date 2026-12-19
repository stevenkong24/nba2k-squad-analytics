package analytics

import "math"

// Starting choices, not derived from data. Raise FormulaVersion when changing one.
const (
	lowFrom      = 5 // fewer games are never ranked or recommended
	moderateFrom = 15
	highFrom     = 30
	priorGames   = 10 // how many squad-average games are mixed into an adjusted value
	z95          = 1.959963984540054
)

// Reliability says how far a sample can be trusted.
type Reliability string

// Reliability tiers, from docs/analytics.md.
const (
	Insufficient Reliability = "insufficient"
	Low          Reliability = "low"
	Moderate     Reliability = "moderate"
	High         Reliability = "high"
)

// ReliabilityOf returns the tier for a number of games.
func ReliabilityOf(games int) Reliability {
	switch {
	case games >= highFrom:
		return High
	case games >= moderateFrom:
		return Moderate
	case games >= lowFrom:
		return Low
	}
	return Insufficient
}

// Interval is a 95% Wilson score interval.
type Interval struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
}

// Record is a win-loss record. The adjusted win rate is for ranking only and never appears without the raw numbers.
type Record struct {
	Games           int       `json:"games"`
	Wins            int       `json:"wins"`
	Losses          int       `json:"losses"`
	WinRate         Metric    `json:"win_rate"`
	AdjustedWinRate *float64  `json:"adjusted_win_rate"`
	Interval        *Interval `json:"interval"`
}

// NewRecord summarises wins over games. squadWinRate is the average that small samples are pulled towards.
func NewRecord(wins, games int, squadWinRate float64) Record {
	r := Record{Games: games, Wins: wins, Losses: games - wins, WinRate: WinRate(wins, games)}
	if r.WinRate.Value != nil {
		adjusted := Shrink(*r.WinRate.Value, games, squadWinRate)
		r.AdjustedWinRate, r.Interval = &adjusted, wilson(wins, games)
	}
	return r
}

// Shrink pulls a value towards the squad average. The fewer the games, the stronger the pull.
func Shrink(value float64, games int, average float64) float64 {
	return (value*float64(games) + priorGames*average) / (float64(games) + priorGames)
}

func wilson(wins, games int) *Interval {
	n, p := float64(games), float64(wins)/float64(games)
	centre := p + z95*z95/(2*n)
	spread := z95 * math.Sqrt(p*(1-p)/n+z95*z95/(4*n*n))
	scale := 1 + z95*z95/n
	return &Interval{Low: max(0, (centre-spread)/scale), High: min(1, (centre+spread)/scale)}
}
