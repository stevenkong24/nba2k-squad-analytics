// Package lineups gives every group of teammates one stable identity and links it to the games it played.
package lineups

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Lineups have from 2 to 4 members.
const (
	minSize = 2
	maxSize = 4
)

// Member is one registered teammate in a game.
type Member struct {
	PlayerID, BuildID pgtype.UUID
	Position          string
}

func (m Member) key() string {
	return m.PlayerID.String() + ":" + m.BuildID.String() + ":" + m.Position
}

// Signature identifies a lineup by every member's player, build and position played. The order of members is irrelevant.
func Signature(members []Member) string {
	keys := make([]string, len(members))
	for i, m := range members {
		keys[i] = m.key()
	}
	slices.Sort(keys)
	return strings.Join(keys, "|")
}

// Combinations returns every group of 2, 3 and 4 members.
func Combinations(members []Member) [][]Member {
	var out [][]Member
	for mask := range 1 << len(members) {
		var group []Member
		for i, m := range members {
			if mask&(1<<i) != 0 {
				group = append(group, m)
			}
		}
		if len(group) >= minSize && len(group) <= maxSize {
			out = append(out, group)
		}
	}
	return out
}

// Sync makes the lineup links of a game fit its participants. A voided game has none. Call it in the transaction that
// changes the game.
func Sync(ctx context.Context, q *db.Queries, gameID pgtype.UUID) error {
	rows, err := q.GetLineupSource(ctx, gameID)
	if err != nil {
		return fmt.Errorf("read teammates: %w", err)
	}
	if err := q.ClearLineupGame(ctx, gameID); err != nil {
		return fmt.Errorf("clear lineups: %w", err)
	}
	members := make([]Member, len(rows))
	for i, r := range rows {
		members[i] = Member{r.PlayerID, r.BuildID, *r.PositionPlayed} // required for a registered teammate
	}
	groups := map[string][]Member{}
	for _, group := range Combinations(members) {
		groups[Signature(group)] = group
	}
	if len(groups) == 0 {
		return nil
	}
	var all db.InsertLineupsParams
	var each db.InsertLineupMembersParams
	all.SquadID, each.SquadID = rows[0].SquadID, rows[0].SquadID
	for signature := range groups {
		all.Signatures = append(all.Signatures, signature)
	}
	slices.Sort(all.Signatures) // one order everywhere, so two games saved at once cannot block each other
	for _, signature := range all.Signatures {
		all.Sizes = append(all.Sizes, int16(len(groups[signature]))) //nolint:gosec // at most 4
		for _, m := range groups[signature] {
			each.Signatures, each.PlayerIds = append(each.Signatures, signature), append(each.PlayerIds, m.PlayerID)
			each.BuildIds, each.Positions = append(each.BuildIds, m.BuildID), append(each.Positions, m.Position)
		}
	}
	if err := q.InsertLineups(ctx, all); err != nil {
		return fmt.Errorf("insert lineups: %w", err)
	}
	if err := q.InsertLineupMembers(ctx, each); err != nil {
		return fmt.Errorf("insert lineup members: %w", err)
	}
	if err := q.LinkLineupGame(ctx, db.LinkLineupGameParams{SquadID: all.SquadID, GameID: gameID, Signatures: all.Signatures}); err != nil {
		return fmt.Errorf("link lineups: %w", err)
	}
	return nil
}

// Rebuild works out the lineups of every game again and returns how many games there are.
func Rebuild(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	ids, err := db.New(pool).ListGameIDs(ctx)
	if err != nil {
		return 0, fmt.Errorf("list games: %w", err)
	}
	for i, id := range ids {
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return Sync(ctx, db.New(tx), id) }); err != nil {
			return i, fmt.Errorf("game %s: %w", id, err)
		}
	}
	return len(ids), nil
}
