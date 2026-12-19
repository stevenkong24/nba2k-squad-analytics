// Package matchups says who guarded whom: as recorded by a person, as assumed from equal positions, or not at all.
package matchups

import "github.com/jackc/pgx/v5/pgtype"

// Classification says where a matchup comes from. Only Confirmed and Unavailable are ever stored.
type Classification string

// The classifications, from docs/analytics.md.
const (
	Confirmed   Classification = "confirmed"
	Assumed     Classification = "assumed"
	Unavailable Classification = "unavailable"
)

// Opponent is one row of the other team.
type Opponent struct {
	ID       pgtype.UUID
	Position *string
}

// Record is what a person stored for one defender.
type Record struct {
	Unavailable bool
	Opponents   []pgtype.UUID
}

// Classify decides one defender's matchup. A stored record always wins; otherwise exactly one opponent at the same
// position is assumed to be the one they guarded.
func Classify(position *string, opponents []Opponent, stored *Record) (c Classification, guarded []pgtype.UUID, reason string) {
	if stored != nil {
		if stored.Unavailable {
			return Unavailable, nil, "marked_unknown"
		}
		return Confirmed, stored.Opponents, "recorded"
	}
	if position == nil {
		return Unavailable, nil, "position_missing"
	}
	for _, o := range opponents {
		if o.Position != nil && *o.Position == *position {
			guarded = append(guarded, o.ID)
		}
	}
	switch len(guarded) {
	case 0:
		return Unavailable, nil, "nobody_at_position"
	case 1:
		return Assumed, guarded, "same_position"
	}
	return Unavailable, nil, "several_at_position"
}
