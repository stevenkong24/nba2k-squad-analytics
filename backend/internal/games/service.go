package games

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
)

const maxReasonLength = 500

// Filter narrows a list of games. Player, build and position must all fit the same row on our side.
type Filter struct {
	Edition, Result, Position *string
	PlayerID, BuildID         pgtype.UUID
	IncludeVoided             bool
}

// Correction replaces everything a person can enter about a recorded game.
type Correction struct {
	Revision             *int32   `json:"revision"`
	Reason               string   `json:"reason"`
	AcknowledgedWarnings []string `json:"acknowledged_warnings"`
	Game                 Input    `json:"game"`
}

// Reason explains a change that has no other input.
type Reason struct {
	Reason string `json:"reason"`
}

// Event is one entry in the history of a game.
type Event struct {
	Action    string    `json:"action"`
	Reason    *string   `json:"reason"`
	Changes   []Change  `json:"changes"`
	CreatedAt time.Time `json:"created_at"`
}

// Service reads and corrects verified games.
type Service struct{ pool *pgxpool.Pool }

// NewService returns a game service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool} }

// Get returns a squad's game, voided or not.
func (s *Service) Get(ctx context.Context, squadID, id pgtype.UUID) (Game, error) {
	return Get(ctx, db.New(s.pool), squadID, id)
}

// List returns one page of a squad's games, newest first, and how many there are.
func (s *Service) List(ctx context.Context, squadID pgtype.UUID, f Filter, limit, offset int32) ([]Game, int64, error) {
	var bad []fault.Field
	if f.Result != nil && *f.Result != Win && *f.Result != Loss {
		bad = append(bad, fault.Field{Field: "result", Code: "unknown_result", Message: "Must be win or loss"})
	}
	if f.Position != nil && !slices.Contains(positions, *f.Position) {
		bad = append(bad, fault.Field{Field: "position", Code: "unknown_position", Message: "Must be one of: " + strings.Join(positions, ", ")})
	}
	if bad != nil {
		return nil, 0, fault.Invalid(bad...)
	}
	q := db.New(s.pool)
	if _, err := q.GetSquad(ctx, squadID); errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, fault.New(fault.NotFound, "No such squad")
	} else if err != nil {
		return nil, 0, fmt.Errorf("read squad: %w", err)
	}
	total, err := q.CountGames(ctx, db.CountGamesParams{SquadID: squadID, IncludeVoided: f.IncludeVoided, Edition: f.Edition,
		Result: f.Result, PlayerID: f.PlayerID, BuildID: f.BuildID, PositionPlayed: f.Position})
	if err != nil {
		return nil, 0, fmt.Errorf("count games: %w", err)
	}
	rows, err := q.ListGames(ctx, db.ListGamesParams{SquadID: squadID, IncludeVoided: f.IncludeVoided, Edition: f.Edition,
		Result: f.Result, PlayerID: f.PlayerID, BuildID: f.BuildID, PositionPlayed: f.Position, RowLimit: limit, RowOffset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list games: %w", err)
	}
	out, err := complete(ctx, q, rows...)
	return out, total, err
}

// Correct changes a recorded game under the same rules as confirming one. Its ID and the rows that stay keep their IDs.
func (s *Service) Correct(ctx context.Context, squadID, id pgtype.UUID, in Correction) (Game, error) {
	return s.change(ctx, squadID, id, "corrected", in.Reason, func(q *db.Queries, before Game) error {
		if in.Revision == nil {
			return fault.Invalid(fault.Field{Field: "revision", Code: "required", Message: "Required"})
		}
		if *in.Revision != before.Revision {
			return fault.New(fault.RevisionConflict, "Somebody changed this game since you opened it. Reload it first")
		}
		if before.VoidedAt != nil {
			return fault.New(fault.InvalidState, "Restore this game before correcting it")
		}
		findings, duplicates, err := Check(ctx, q, squadID, before.Edition, in.Game, id)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(duplicates, func(d Duplicate) bool { return d.Exact }) {
			return errDuplicate
		}
		kept, removed := map[string]pgtype.UUID{}, []pgtype.UUID{}
		for _, p := range before.Participants {
			stays := slices.ContainsFunc(in.Game.Participants, func(n Participant) bool { return n.Side == p.Side && n.Slot == p.Slot })
			if stays {
				kept[fmt.Sprint(p.Side, p.Slot)] = p.ID
			} else {
				removed = append(removed, p.ID)
			}
		}
		lost, err := q.CountAssignmentsOf(ctx, removed)
		if err != nil {
			return fmt.Errorf("count assignments: %w", err)
		}
		if lost > 0 {
			findings = append(findings, fault.Warn("participants", "removes_assignments", fmt.Sprintf("Defensive assignments this also removes: %d", lost)))
		}
		if err := fault.Refuse(findings, in.AcknowledgedWarnings); err != nil {
			return err
		}
		return replace(ctx, q, before, in.Game, kept, removed)
	})
}

func replace(ctx context.Context, q *db.Queries, before Game, in Input, kept map[string]pgtype.UUID, removed []pgtype.UUID) error {
	id := before.ID
	metadata, err := encodeMetadata(in)
	if err != nil {
		return err
	}
	if err := q.UpdateGame(ctx, db.UpdateGameParams{ID: id, OurScore: *in.OurScore, OpponentScore: *in.OpponentScore, Result: *in.Result,
		EndedEarly: in.EndedEarly, OpponentName: in.OpponentName, Metadata: metadata, Fingerprint: fingerprint(before.Edition, in)}); err != nil {
		return saveError(err)
	}
	if err := q.DeleteAssignmentsOf(ctx, removed); err != nil {
		return fmt.Errorf("delete assignments: %w", err)
	}
	if err := q.DeleteParticipants(ctx, removed); err != nil {
		return fmt.Errorf("delete participants: %w", err)
	}
	// Two rows can swap players, and a player can be in a game only once at any moment.
	if err := q.ClearPlayers(ctx, id); err != nil {
		return fmt.Errorf("clear players: %w", err)
	}
	for _, p := range in.Participants {
		row, ok := kept[fmt.Sprint(p.Side, p.Slot)]
		if !ok {
			if err := insertParticipant(ctx, q, id, p); err != nil {
				return err
			}
			continue
		}
		if err := q.UpdateParticipant(ctx, db.UpdateParticipantParams{ID: row, Gamertag: p.Gamertag, IsAi: p.IsAI, PlayerID: p.PlayerID,
			BuildID: p.BuildID, PositionPlayed: p.PositionPlayed, LeftEarly: p.LeftEarly}); err != nil {
			return fmt.Errorf("update participant: %w", err)
		}
		if err := q.DeletePlayerStats(ctx, row); err != nil {
			return fmt.Errorf("delete statistics: %w", err)
		}
		if err := insertStats(ctx, q, row, p); err != nil {
			return err
		}
	}
	if err := q.DeleteTeamStats(ctx, id); err != nil {
		return fmt.Errorf("delete team statistics: %w", err)
	}
	return insertTeamStats(ctx, q, id, in.TeamStats)
}

// Void leaves a game out of every statistic and keeps it as evidence.
func (s *Service) Void(ctx context.Context, squadID, id pgtype.UUID, in Reason) (Game, error) {
	return s.setVoided(ctx, squadID, id, in, true, "voided", "This game is already voided")
}

// Restore counts a voided game again, unless the same game was recorded in the meantime.
func (s *Service) Restore(ctx context.Context, squadID, id pgtype.UUID, in Reason) (Game, error) {
	return s.setVoided(ctx, squadID, id, in, false, "restored", "This game is not voided")
}

func (s *Service) setVoided(ctx context.Context, squadID, id pgtype.UUID, in Reason, voided bool, action, already string) (Game, error) {
	return s.change(ctx, squadID, id, action, in.Reason, func(q *db.Queries, before Game) error {
		if (before.VoidedAt != nil) == voided {
			return fault.New(fault.InvalidState, already)
		}
		if err := q.SetVoided(ctx, db.SetVoidedParams{ID: id, Voided: voided}); err != nil {
			return saveError(err)
		}
		return nil
	})
}

// change locks a game, runs fn and writes the audit entry, all in one transaction.
func (s *Service) change(ctx context.Context, squadID, id pgtype.UUID, action, reason string, fn func(q *db.Queries, before Game) error) (Game, error) {
	reason = strings.TrimSpace(reason)
	if bad := fault.CheckText(nil, "reason", reason, maxReasonLength); bad != nil {
		return Game{}, fault.Invalid(bad...)
	}
	var after Game
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		row, err := q.LockGame(ctx, db.LockGameParams{SquadID: squadID, ID: id})
		before, err := one(ctx, q, row, err)
		if err != nil {
			return err
		}
		if err := fn(q, before); err != nil {
			return err
		}
		if err := lineups.Sync(ctx, q, id); err != nil {
			return err
		}
		if after, err = Get(ctx, q, squadID, id); err != nil {
			return err
		}
		return audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "game", EntityID: id, Action: action,
			Before: before, After: after, Reason: &reason})
	})
	return after, err
}

// History lists what happened to a game, oldest first.
func (s *Service) History(ctx context.Context, squadID, id pgtype.UUID) ([]Event, error) {
	q := db.New(s.pool)
	if _, err := q.GetGame(ctx, db.GetGameParams{SquadID: squadID, ID: id}); errors.Is(err, pgx.ErrNoRows) {
		return nil, fault.New(fault.NotFound, "No such game")
	} else if err != nil {
		return nil, fmt.Errorf("read game: %w", err)
	}
	entries, err := q.ListAuditEntries(ctx, db.ListAuditEntriesParams{EntityType: "game", EntityID: id})
	if err != nil {
		return nil, fmt.Errorf("list audit entries: %w", err)
	}
	out := make([]Event, len(entries))
	for i, e := range entries {
		out[i] = Event{e.Action, e.Reason, []Change{}, e.CreatedAt}
		if e.Before == nil || e.After == nil {
			continue
		}
		var before, after Game
		if err := errors.Join(json.Unmarshal(e.Before, &before), json.Unmarshal(e.After, &after)); err != nil {
			return nil, fmt.Errorf("read audit entry: %w", err)
		}
		out[i].Changes = Diff(Readable(before), Readable(after))
	}
	return out, nil
}
