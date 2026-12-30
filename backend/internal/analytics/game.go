package analytics

import "time"

// Game is one verified game as the formulas see it.
type Game struct {
	ID               string
	AddedAt          time.Time
	PlayedAt         *time.Time // nil when the screenshot's name had no time
	Won              bool
	EndedEarly       bool
	Scored, Conceded int
	Ours             Line // squad totals, without AI teammates
	Opponent         Line
	Periods          []Period // quarters, then any overtime
	Members          []Member // registered teammates
	// OpponentPositions has five entries when all of them are known, and is shorter otherwise.
	OpponentPositions []string
	Guest             bool // an unregistered person played for us, so the totals include someone no lineup names
	Conflict          bool // the totals row on the screen and the rows above it disagree
}

// When is when the game was played, or added when that is unknown. Games are in this order.
func (g *Game) When() time.Time {
	if g.PlayedAt != nil {
		return *g.PlayedAt
	}
	return g.AddedAt
}

// Member is one registered teammate in a game.
type Member struct {
	PlayerID, BuildID string
	Position          string // played
	BuildPosition     string
	LeftEarly         *string // graded_out or fouled_out
	Line              Line
	Guarded           Guarded
}

// Guarded says whom a teammate guarded.
type Guarded struct {
	Classification string // confirmed, assumed or unavailable
	Opponents      []Rival
	Open           bool // nobody recorded it and it cannot be assumed, so a person could still add it
}

// Rival is an opponent whom a teammate guarded. Position is empty when it was not recorded.
type Rival struct {
	Position string
	Line     Line
}

// Appearance is one member in one game.
type Appearance struct {
	Game   *Game
	Member *Member
}

const teamSize = 5

// TeamLine returns a team's totals: the row on the screen, or the sum of five complete rows where that row is empty.
// conflict is true when both are known and differ.
func TeamLine(total Line, rows []Line) (out Line, conflict bool) {
	out = total
	values := out.counts()
	for i := range values {
		sum, complete := 0, len(rows) == teamSize
		for _, r := range rows {
			if v := *r.counts()[i]; v != nil {
				sum += *v
			} else {
				complete = false
			}
		}
		switch {
		case !complete:
		case *values[i] == nil:
			*values[i] = &sum
		case **values[i] != sum:
			conflict = true
		}
	}
	return out, conflict
}

// Appearances returns the games of the members that match, in the order of games.
func Appearances(games []*Game, match func(Member) bool) []Appearance {
	var out []Appearance
	for _, g := range games {
		for i := range g.Members {
			if match(g.Members[i]) {
				out = append(out, Appearance{g, &g.Members[i]})
			}
		}
	}
	return out
}

func gamesOf(list []Appearance) []*Game {
	out := make([]*Game, len(list))
	for i, a := range list {
		out[i] = a.Game
	}
	return out
}
