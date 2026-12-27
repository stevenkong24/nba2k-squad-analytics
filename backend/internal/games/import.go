package games

import (
	"context"
	"errors"
	"fmt"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
)

// Import adds a verified game from another computer under its own IDs and returns what was stored. q must belong to a
// transaction, and the players, builds and ingestion must exist. It was checked when it was confirmed, so only the
// constraints of the database apply.
func Import(ctx context.Context, q *db.Queries, g Game) (Game, error) {
	in := g.Input
	in.Participants = nil // the list in Game replaces it
	for _, p := range g.Participants {
		in.Participants = append(in.Participants, p.Participant)
	}
	if in.OurScore == nil || in.OpponentScore == nil || in.Result == nil {
		return Game{}, errors.New("import game: it has no score or result")
	}
	metadata, err := encodeMetadata(in)
	if err != nil {
		return Game{}, err
	}
	if err := q.ImportGame(ctx, db.ImportGameParams{ID: g.ID, SquadID: g.SquadID, Edition: g.Edition, IngestionID: g.IngestionID,
		OurScore: *in.OurScore, OpponentScore: *in.OpponentScore, Result: *in.Result, EndedEarly: in.EndedEarly, OpponentName: in.OpponentName,
		Metadata: metadata, Fingerprint: fingerprint(g.Edition, in), Revision: g.Revision, PlayedAt: g.PlayedAt, VoidedAt: g.VoidedAt,
		CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt}); err != nil {
		return Game{}, saveError(err)
	}
	for _, p := range g.Participants {
		if err := q.ImportParticipant(ctx, db.ImportParticipantParams{ID: p.ID, GameID: g.ID, Side: p.Side, Slot: p.Slot, Gamertag: p.Gamertag,
			IsAi: p.IsAI, PlayerID: p.PlayerID, BuildID: p.BuildID, PositionPlayed: p.PositionPlayed}); err != nil {
			return Game{}, fmt.Errorf("import participant: %w", err)
		}
		if err := insertStats(ctx, q, p.ID, p.Participant); err != nil {
			return Game{}, err
		}
	}
	if err := insertTeamStats(ctx, q, g.ID, in.TeamStats); err != nil {
		return Game{}, err
	}
	if err := lineups.Sync(ctx, q, g.ID); err != nil {
		return Game{}, err
	}
	out, err := Get(ctx, q, g.SquadID, g.ID)
	if err != nil {
		return Game{}, err
	}
	return out, audit.Record(ctx, q, audit.Entry{SquadID: g.SquadID, EntityType: "game", EntityID: g.ID, Action: "imported", After: out})
}
