package analytics

import "time"

const (
	formGames   = 10
	recentGames = 5
)

// Result is one game in a list.
type Result struct {
	GameID     string     `json:"game_id"`
	AddedAt    time.Time  `json:"added_at"`
	PlayedAt   *time.Time `json:"played_at"`
	Won        bool       `json:"won"`
	Scored     int        `json:"scored"`
	Conceded   int        `json:"conceded"`
	Margin     int        `json:"margin"`
	EndedEarly bool       `json:"ended_early"`
}

// Streak is how many of the latest games in a row had the same result.
type Streak struct {
	Won   bool `json:"won"`
	Games int  `json:"games"`
}

// Overview describes the whole squad.
type Overview struct {
	Summary
	// RecentChange is the last five games minus all games before them. It leaves out a metric that has fewer than 5 games on either side.
	RecentChange    map[string]float64 `json:"recent_change"`
	Form            []Result           `json:"form"`   // the latest ten games, newest first
	Streak          *Streak            `json:"streak"` // null without games
	GuestGames      int                `json:"guest_games"`
	EndedEarlyGames int                `json:"ended_early_games"`
	ConflictGameIDs []string           `json:"conflict_game_ids"` // the totals row and the players' rows disagree
}

// NewOverview summarises a squad's games, which are oldest first.
func NewOverview(games []*Game) Overview {
	out := Overview{Summary: TeamSummary(games, SquadWinRate(games)), Form: []Result{}, ConflictGameIDs: []string{}}
	out.GuestGames, out.EndedEarlyGames = notes(games)
	split := max(0, len(games)-recentGames)
	out.RecentChange = difference(TeamSummary(games[split:], 0.5).Metrics, TeamSummary(games[:split], 0.5).Metrics)
	results := ResultsOf(games)
	out.Form = results[:min(formGames, len(results))]
	for i, r := range results {
		if i == 0 {
			out.Streak = &Streak{Won: r.Won}
		}
		if r.Won != out.Streak.Won {
			break
		}
		out.Streak.Games++
	}
	for _, g := range games {
		if g.Conflict {
			out.ConflictGameIDs = append(out.ConflictGameIDs, g.ID)
		}
	}
	return out
}

// ResultsOf lists games newest first.
func ResultsOf(games []*Game) []Result {
	out := make([]Result, len(games))
	for i, g := range games {
		out[len(games)-1-i] = resultOf(g)
	}
	return out
}

func resultOf(g *Game) Result {
	return Result{g.ID, g.AddedAt, g.PlayedAt, g.Won, g.Scored, g.Conceded, g.Scored - g.Conceded, g.EndedEarly}
}
