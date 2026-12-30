package games

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
)

// Import adds a verified game from another computer under its own IDs and returns what was stored. q must belong to a
// transaction, and the players, builds and ingestion must exist. It was checked when it was confirmed, so only the
// constraints of the database apply.
func Import(ctx context.Context, q *db.Queries, g Game) (Game, error) {
	if err := put(ctx, q, g); err != nil {
		return Game{}, err
	}
	out, err := Get(ctx, q, g.SquadID, g.ID)
	if err != nil {
		return Game{}, err
	}
	return out, audit.Record(ctx, q, audit.Entry{SquadID: g.SquadID, EntityType: "game", EntityID: g.ID, Action: "imported", After: out})
}

// Stored is a game with everything that was recorded about it, including its matchups.
type Stored struct {
	Game
	Assignments []Assignment `json:"assignments"`
}

// Assignment is one recorded matchup. Without an opponent, it is known to be unknown.
type Assignment struct {
	DefenderID pgtype.UUID `json:"defender_id"`
	OpponentID pgtype.UUID `json:"opponent_id"`
	Status     string      `json:"status"`
}

// All returns every game of every squad, for a copy of all data. The names of players and builds are left out.
func All(ctx context.Context, q *db.Queries) ([]Stored, error) {
	rows, err := q.ListAllGames(ctx)
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	list, err := complete(ctx, q, rows...)
	if err != nil {
		return nil, err
	}
	assignments, err := q.ListAllAssignments(ctx)
	if err != nil {
		return nil, fmt.Errorf("list assignments: %w", err)
	}
	of := map[pgtype.UUID][]Assignment{}
	for _, a := range assignments {
		of[a.GameID] = append(of[a.GameID], Assignment{a.DefenderParticipantID, a.OpponentParticipantID, a.Status})
	}
	out := make([]Stored, len(list))
	for i, g := range list {
		g.UploadIDs = nil
		for j := range g.Participants {
			g.Participants[j].PlayerName, g.Participants[j].BuildNickname = nil, nil
		}
		out[i] = Stored{g, of[g.ID]}
	}
	return out, nil
}

// Put makes the stored games equal to list, which comes from another computer and was checked there. Games that are not in
// list stay as they are. q must belong to a transaction, and the caller records why the games changed.
func Put(ctx context.Context, q *db.Queries, list []Stored) error {
	ids := make([]pgtype.UUID, len(list))
	for i, g := range list {
		ids[i] = g.ID
	}
	if err := q.ParkGames(ctx, ids); err != nil {
		return fmt.Errorf("park games: %w", err)
	}
	for _, g := range list {
		if err := q.DeleteAssignments(ctx, g.ID); err != nil {
			return fmt.Errorf("delete assignments: %w", err)
		}
		if err := q.DeleteAllParticipants(ctx, g.ID); err != nil {
			return fmt.Errorf("delete participants: %w", err)
		}
		if err := q.DeleteTeamStats(ctx, g.ID); err != nil {
			return fmt.Errorf("delete team statistics: %w", err)
		}
		if err := put(ctx, q, g.Game); err != nil {
			return fmt.Errorf("game %s: %w", g.ID, err)
		}
		for _, a := range g.Assignments {
			if err := q.InsertAssignment(ctx, db.InsertAssignmentParams{GameID: g.ID, DefenderParticipantID: a.DefenderID,
				OpponentParticipantID: a.OpponentID, Status: a.Status}); err != nil {
				return fmt.Errorf("insert assignment: %w", err)
			}
		}
	}
	return nil
}

// input is what a person entered about the game.
func (g Game) input() Input {
	in := g.Input
	in.Participants = nil // the list in Game replaces it
	for _, p := range g.Participants {
		in.Participants = append(in.Participants, p.Participant)
	}
	return in
}

// Fingerprint is equal for two records of the same game. It is nil when a value that it needs is missing.
func (g Game) Fingerprint() *string { return fingerprint(g.Edition, g.input()) }

func put(ctx context.Context, q *db.Queries, g Game) error {
	in := g.input()
	if in.OurScore == nil || in.OpponentScore == nil || in.Result == nil {
		return errors.New("save game: it has no score or result")
	}
	metadata, err := encodeMetadata(in)
	if err != nil {
		return err
	}
	if err := q.ImportGame(ctx, db.ImportGameParams{ID: g.ID, SquadID: g.SquadID, Edition: g.Edition, IngestionID: g.IngestionID,
		OurScore: *in.OurScore, OpponentScore: *in.OpponentScore, Result: *in.Result, EndedEarly: in.EndedEarly, OpponentName: in.OpponentName,
		Metadata: metadata, Fingerprint: fingerprint(g.Edition, in), Revision: g.Revision, PlayedAt: g.PlayedAt, VoidedAt: g.VoidedAt,
		CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt}); err != nil {
		return saveError(err)
	}
	for _, p := range g.Participants {
		if err := q.ImportParticipant(ctx, db.ImportParticipantParams{ID: p.ID, GameID: g.ID, Side: p.Side, Slot: p.Slot, Gamertag: p.Gamertag,
			IsAi: p.IsAI, PlayerID: p.PlayerID, BuildID: p.BuildID, PositionPlayed: p.PositionPlayed, LeftEarly: p.LeftEarly}); err != nil {
			return fmt.Errorf("import participant: %w", err)
		}
		if err := insertStats(ctx, q, p.ID, p.Participant); err != nil {
			return err
		}
	}
	if err := insertTeamStats(ctx, q, g.ID, in.TeamStats); err != nil {
		return err
	}
	return lineups.Sync(ctx, q, g.ID)
}
