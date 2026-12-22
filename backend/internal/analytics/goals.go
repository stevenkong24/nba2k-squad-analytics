package analytics

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// The directions of a goal. Both include the target itself.
const (
	AtMost  = "at_most"
	AtLeast = "at_least"
)

// Goal is what the squad wants one team metric to be in a game.
type Goal struct {
	ID        string  `json:"id"`
	Metric    string  `json:"metric"`
	Direction string  `json:"direction"`
	Target    float64 `json:"target"` // a percentage is a fraction
}

// GoalMetric says whether a team metric can be a goal. Win rate and margin are the result itself.
func GoalMetric(key string) bool {
	return key != WinRateKey && key != MarginKey && slices.ContainsFunc(teamFormulas, func(f formula[*Game]) bool { return f.key == key })
}

// GoalRange is the lowest and highest target that makes sense for a metric.
func GoalRange(key string) (low, high float64) {
	switch {
	case strings.HasSuffix(key, "_pct"):
		return 0, 1
	case key == "rebound_margin":
		return -300, 300
	}
	return 0, 300
}

// Goals shows how often each goal was met. What it says about winning is an association.
type Goals struct {
	Items           []GoalResult `json:"items"`
	GuestGames      int          `json:"guest_games"`
	EndedEarlyGames int          `json:"ended_early_games"`
	// Automatic goals need this many wins and as many losses. Games that ended early are not counted for them.
	Needed int `json:"needed"`
	Wins   int `json:"wins"`
	Losses int `json:"losses"`
}

// GoalResult is one goal over many games.
type GoalResult struct {
	Goal
	Automatic  bool       `json:"automatic"` // worked out from wins and losses, not set by a person
	Met        Metric     `json:"met"`       // the share of the games with a value
	WhenMet    Record     `json:"when_met"`
	WhenMissed Record     `json:"when_missed"`
	Missing    int        `json:"missing_games"` // they have no value, so they count neither way
	Last       []GoalGame `json:"last"`          // the latest ten games, newest first
}

// GoalGame is one game. Value and Met are null when the metric has no value in it.
type GoalGame struct {
	Result
	Value *float64 `json:"value"`
	Met   *bool    `json:"met"`
}

// GoalsOf checks every goal against each game, oldest first, and adds automatic ones for statistics without a goal.
func GoalsOf(games []*Game, goals []Goal, squadWinRate float64) Goals {
	out := Goals{Items: []GoalResult{}}
	out.GuestGames, out.EndedEarlyGames = notes(games)
	for _, goal := range goals {
		out.Items = append(out.Items, goalResult(games, goal, squadWinRate))
	}
	var full []*Game // a shorter game has smaller counts
	for _, g := range games {
		if !g.EndedEarly {
			full = append(full, g)
		}
	}
	out.Needed, out.Wins = lowFrom, wins(full)
	out.Losses = len(full) - out.Wins
	for _, goal := range automaticGoals(full) {
		if !slices.ContainsFunc(goals, func(own Goal) bool { return own.Metric == goal.Metric }) {
			result := goalResult(games, goal, squadWinRate)
			result.Automatic = true
			out.Items = append(out.Items, result)
		}
	}
	return out
}

const (
	mostAutomatic = 3
	// leastGap is how much larger the share of wins that reach a target must be than that of losses. A judgement.
	leastGap = 0.25
)

// automaticMetrics are what a squad can work on, one for each part of the game, so goals do not repeat each other.
var automaticMetrics = []string{"efg_pct", "assists", "turnovers", "rebound_margin", "steals", "blocks", "fouls", "opponent_efg_pct"}

// automaticGoals finds what the squad does in at least half of its wins and clearly less often in its losses.
func automaticGoals(games []*Game) []Goal {
	type candidate struct {
		Goal
		gap float64
	}
	var found []candidate
	for _, key := range automaticMetrics {
		goal := Goal{ID: "auto-" + key, Metric: key, Direction: AtLeast}
		if lowerIsBetter[key] {
			goal.Direction = AtMost
		}
		var won, lost []float64
		for _, g := range games {
			if v := goal.value(g); v != nil && g.Won {
				won = append(won, *v)
			} else if v != nil {
				lost = append(lost, *v)
			}
		}
		if len(won) < lowFrom || len(lost) < lowFrom {
			continue
		}
		slices.Sort(won)
		// The easier of the middle two when their number is even, rounded to the easier whole number or percent.
		scale := 1.0
		if _, high := GoalRange(key); high == 1 {
			scale = 100
		}
		if goal.Direction == AtMost {
			goal.Target = math.Ceil(won[len(won)/2]*scale-rounding) / scale
		} else {
			goal.Target = math.Floor(won[(len(won)-1)/2]*scale+rounding) / scale
		}
		if gap := goal.share(won) - goal.share(lost); gap >= leastGap {
			found = append(found, candidate{goal, gap})
		}
	}
	slices.SortStableFunc(found, func(a, b candidate) int { return cmp.Compare(b.gap, a.gap) })
	out := []Goal{}
	for _, c := range found[:min(mostAutomatic, len(found))] {
		out = append(out, c.Goal)
	}
	return out
}

const rounding = 1e-9 // 45% typed and 9 of 20 are the same

func (goal Goal) metBy(value float64) bool {
	if goal.Direction == AtLeast {
		return value >= goal.Target-rounding
	}
	return value <= goal.Target+rounding
}

func (goal Goal) share(values []float64) float64 {
	met := 0
	for _, v := range values {
		if goal.metBy(v) {
			met++
		}
	}
	return float64(met) / float64(len(values))
}

// value is the goal's metric in one game, or nil.
func (goal Goal) value(g *Game) *float64 {
	i := slices.IndexFunc(teamFormulas, func(f formula[*Game]) bool { return f.key == goal.Metric })
	return teamFormulas[i].compute([]*Game{g}).Value
}

func goalResult(games []*Game, goal Goal, squadWinRate float64) GoalResult {
	out := GoalResult{Goal: goal, Last: []GoalGame{}}
	var met, missed []*Game
	for _, g := range games {
		one := GoalGame{Result: resultOf(g), Value: goal.value(g)}
		if one.Value == nil {
			out.Missing++
		} else {
			ok := goal.metBy(*one.Value)
			one.Met = &ok
			if ok {
				met = append(met, g)
			} else {
				missed = append(missed, g)
			}
		}
		out.Last = append(out.Last, one)
	}
	out.Last = out.Last[max(0, len(out.Last)-formGames):]
	slices.Reverse(out.Last)
	known := len(met) + len(missed)
	out.Met = metric(float64(len(met)), float64(known), known, len(games))
	out.WhenMet, out.WhenMissed = recordOf(met, squadWinRate), recordOf(missed, squadWinRate)
	return out
}
