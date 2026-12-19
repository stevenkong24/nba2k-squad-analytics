package lineups

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Check compares the stored lineups and their games with what the games say, and describes each difference. With repair
// it deletes wrong lineups and works out every game again.
func Check(ctx context.Context, pool *pgxpool.Pool, repair bool) (problems []string, checked int, err error) {
	expected, actual := map[pgtype.UUID]map[string]bool{}, map[pgtype.UUID]map[string]bool{}
	signatures := map[pgtype.UUID]string{}
	var wrong []pgtype.UUID
	// One view of the data, so a game that is saved meanwhile is not a difference.
	err = pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := db.New(tx)
		sources, err := q.ListLineupSources(ctx)
		if err != nil {
			return fmt.Errorf("read teammates: %w", err)
		}
		teams := map[pgtype.UUID][]Member{}
		for _, r := range sources {
			teams[r.GameID] = append(teams[r.GameID], Member{r.PlayerID, r.BuildID, *r.PositionPlayed})
		}
		for game, team := range teams {
			expected[game] = map[string]bool{}
			for _, group := range Combinations(team) {
				expected[game][Signature(group)] = true
			}
		}
		rows, err := q.ListAllLineupMembers(ctx)
		if err != nil {
			return fmt.Errorf("list members: %w", err)
		}
		for len(rows) > 0 {
			first := rows[0]
			n := slices.IndexFunc(rows, func(r db.ListAllLineupMembersRow) bool { return r.ID != first.ID })
			if n < 0 {
				n = len(rows)
			}
			var members []Member
			for _, r := range rows[:n] {
				if r.PositionPlayed != nil {
					members = append(members, Member{r.PlayerID, r.BuildID, *r.PositionPlayed})
				}
			}
			signatures[first.ID] = first.Signature
			if Signature(members) != first.Signature || len(members) != int(first.Size) {
				problems = append(problems, fmt.Sprintf("lineup %s has members that do not fit its identity", first.ID))
				wrong = append(wrong, first.ID)
			}
			rows = rows[n:]
		}
		links, err := q.ListAllLineupLinks(ctx)
		if err != nil {
			return fmt.Errorf("list links: %w", err)
		}
		for _, l := range links {
			if actual[l.GameID] == nil {
				actual[l.GameID] = map[string]bool{}
			}
			signature := signatures[l.LineupID]
			if !l.SameSquad {
				signature = "of another squad"
			}
			actual[l.GameID][signature] = true
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	games := maps.Clone(expected)
	maps.Copy(games, actual)
	for game := range games {
		if !maps.Equal(expected[game], actual[game]) {
			problems = append(problems, fmt.Sprintf("game %s is linked to the wrong lineups", game))
		}
	}
	slices.Sort(problems)
	if !repair || len(problems) == 0 {
		return problems, len(expected), nil
	}
	for _, id := range wrong {
		if err := db.New(pool).DeleteLineup(ctx, id); err != nil {
			return nil, 0, fmt.Errorf("delete lineup: %w", err)
		}
	}
	_, err = Rebuild(ctx, pool)
	return problems, len(expected), err
}
