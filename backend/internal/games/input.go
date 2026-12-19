// Package games owns verified games. Nothing else writes their tables.
package games

import (
	"iter"

	"github.com/jackc/pgx/v5/pgtype"
)

// The sides of a game.
const (
	Ours     = "ours"
	Opponent = "opponent"
)

// The results of a game.
const (
	Win  = "win"
	Loss = "loss"
)

var positions = []string{"PG", "SG", "SF", "PF", "C"}

// Input is everything a person can enter about a game. Nil means not recorded, which is never zero.
type Input struct {
	OurScore      *int32          `json:"our_score"`
	OpponentScore *int32          `json:"opponent_score"`
	Result        *string         `json:"result"`
	EndedEarly    bool            `json:"ended_early"` // somebody quit, so the score need not decide the result
	OpponentName  *string         `json:"opponent_name"`
	Quarters      Sides[[]*int32] `json:"quarters"`
	Participants  []Participant   `json:"participants"`
	TeamStats     Sides[StatLine] `json:"team_stats"` // the totals on the screen, with any AI player
}

// Sides holds one value for each team.
type Sides[T any] struct {
	Ours     T `json:"ours"`
	Opponent T `json:"opponent"`
}

// Participant is one row of a box score.
type Participant struct {
	Side           string      `json:"side"`
	Slot           int32       `json:"slot"` // the row on its side, from 1
	Gamertag       *string     `json:"gamertag"`
	IsAI           bool        `json:"is_ai"`
	PlayerID       pgtype.UUID `json:"player_id"`
	BuildID        pgtype.UUID `json:"build_id"`
	PositionPlayed *string     `json:"position_played"`
	Grade          *string     `json:"grade"`
	Stats          StatLine    `json:"stats"`
}

// StatLine is the numbers of one box-score row.
type StatLine struct {
	Pts *int32 `json:"pts"`
	Reb *int32 `json:"reb"`
	Ast *int32 `json:"ast"`
	Stl *int32 `json:"stl"`
	Blk *int32 `json:"blk"`
	Pf  *int32 `json:"pf"`
	Tov *int32 `json:"tov"`
	Fgm *int32 `json:"fgm"`
	Fga *int32 `json:"fga"`
	Tpm *int32 `json:"tpm"`
	Tpa *int32 `json:"tpa"`
	Ftm *int32 `json:"ftm"`
	Fta *int32 `json:"fta"`
}

// Each yields every number by its JSON name, in the order of the screen.
func (s *StatLine) Each() iter.Seq2[string, **int32] {
	return func(yield func(string, **int32) bool) {
		for _, f := range []struct {
			name  string
			value **int32
		}{
			{"pts", &s.Pts}, {"reb", &s.Reb}, {"ast", &s.Ast}, {"stl", &s.Stl}, {"blk", &s.Blk}, {"pf", &s.Pf}, {"tov", &s.Tov},
			{"fgm", &s.Fgm}, {"fga", &s.Fga}, {"tpm", &s.Tpm}, {"tpa", &s.Tpa}, {"ftm", &s.Ftm}, {"fta", &s.Fta},
		} {
			if !yield(f.name, f.value) {
				return
			}
		}
	}
}
