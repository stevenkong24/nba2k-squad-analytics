package analytics

import (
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
}

// GoalResult is one goal over many games.
type GoalResult struct {
	Goal
	Met        Metric     `json:"met"` // the share of the games with a value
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

// GoalsOf checks every goal against each game, oldest first.
func GoalsOf(games []*Game, goals []Goal, squadWinRate float64) Goals {
	out := Goals{Items: []GoalResult{}}
	out.GuestGames, out.EndedEarlyGames = notes(games)
	for _, goal := range goals {
		out.Items = append(out.Items, goalResult(games, goal, squadWinRate))
	}
	return out
}

func goalResult(games []*Game, goal Goal, squadWinRate float64) GoalResult {
	out := GoalResult{Goal: goal, Last: []GoalGame{}}
	compute := teamFormulas[slices.IndexFunc(teamFormulas, func(f formula[*Game]) bool { return f.key == goal.Metric })].compute
	var met, missed []*Game
	for _, g := range games {
		one := GoalGame{Result: resultOf(g), Value: compute([]*Game{g}).Value}
		if one.Value == nil {
			out.Missing++
		} else {
			const rounding = 1e-9 // 45% typed and 9 of 20 are the same
			ok := *one.Value <= goal.Target+rounding
			if goal.Direction == AtLeast {
				ok = *one.Value >= goal.Target-rounding
			}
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
