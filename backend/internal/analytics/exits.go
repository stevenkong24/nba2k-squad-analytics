package analytics

import (
	"cmp"
	"slices"
)

// Exits ranks who left early most often for one reason.
type Exits struct {
	Reason  string       `json:"reason"`  // graded_out or fouled_out
	Holders []ExitHolder `json:"holders"` // most often first; empty when it never happened
}

// ExitHolder is a player who left early, with the games newest first.
type ExitHolder struct {
	// Place is shared by equal numbers of games, and the next one skips as many.
	Place    int      `json:"place"`
	PlayerID string   `json:"player_id"`
	Count    int      `json:"count"`
	GameIDs  []string `json:"game_ids"`
}

// LeftEarly counts the games that a player did not finish.
type LeftEarly struct {
	GradedOut int `json:"graded_out"`
	FouledOut int `json:"fouled_out"`
}

const (
	gradedOut = "graded_out"
	fouledOut = "fouled_out"
)

// LeftEarlyOf counts by reason.
func LeftEarlyOf(list []Appearance) (out LeftEarly) {
	for _, a := range list {
		switch reason := a.Member.LeftEarly; {
		case reason == nil:
		case *reason == gradedOut:
			out.GradedOut++
		case *reason == fouledOut:
			out.FouledOut++
		}
	}
	return out
}

// exitsOf needs the lines newest first. Among equals, the player with the most recent such game comes first.
func exitsOf(lines []GameLine) []Exits {
	out := []Exits{}
	for _, reason := range []string{gradedOut, fouledOut} {
		var left []GameLine
		for _, l := range lines {
			if l.LeftEarly != nil && *l.LeftEarly == reason {
				left = append(left, l)
			}
		}
		e := Exits{Reason: reason, Holders: []ExitHolder{}}
		for _, l := range left {
			i := slices.IndexFunc(e.Holders, func(h ExitHolder) bool { return h.PlayerID == l.PlayerID })
			if i < 0 {
				i = len(e.Holders)
				e.Holders = append(e.Holders, ExitHolder{PlayerID: l.PlayerID})
			}
			e.Holders[i].Count++
			e.Holders[i].GameIDs = append(e.Holders[i].GameIDs, l.GameID)
		}
		slices.SortStableFunc(e.Holders, func(a, b ExitHolder) int { return cmp.Compare(b.Count, a.Count) })
		for i := range e.Holders {
			e.Holders[i].Place = i + 1
			if i > 0 && e.Holders[i].Count == e.Holders[i-1].Count {
				e.Holders[i].Place = e.Holders[i-1].Place
			}
		}
		out = append(out, e)
	}
	return out
}
