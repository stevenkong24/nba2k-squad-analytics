// Package squads owns squads and who belongs to them.
package squads

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const maxNameLength = 60

// Squad is a group of players whose games are analysed together.
type Squad struct {
	ID        pgtype.UUID `json:"id"`
	Name      string      `json:"name"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// Member is a player's active membership of a squad.
type Member struct {
	PlayerID    pgtype.UUID `json:"player_id"`
	DisplayName string      `json:"display_name"`
	JoinedAt    time.Time   `json:"joined_at"`
}

// Service manages squads.
type Service struct{ pool *pgxpool.Pool }

// NewService returns a squad service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool} }

// Create adds a squad.
func (s *Service) Create(ctx context.Context, name string) (Squad, error) {
	name, err := cleanName(name)
	if err != nil {
		return Squad{}, err
	}
	var out Squad
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		row, err := q.InsertSquad(ctx, name)
		if err != nil {
			return fmt.Errorf("insert squad: %w", err)
		}
		out = fromRow(row)
		return audit.Record(ctx, q, audit.Entry{SquadID: row.ID, EntityType: "squad", EntityID: row.ID, Action: "created", After: out})
	})
	return out, err
}

// Get returns one squad.
func (s *Service) Get(ctx context.Context, id pgtype.UUID) (Squad, error) {
	row, err := db.New(s.pool).GetSquad(ctx, id)
	return found(row, err)
}

// List returns one page of squads by name, and how many there are in total.
func (s *Service) List(ctx context.Context, limit, offset int32) ([]Squad, int64, error) {
	q := db.New(s.pool)
	total, err := q.CountSquads(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count squads: %w", err)
	}
	rows, err := q.ListSquads(ctx, db.ListSquadsParams{RowLimit: limit, RowOffset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list squads: %w", err)
	}
	out := make([]Squad, len(rows))
	for i, r := range rows {
		out[i] = fromRow(r)
	}
	return out, total, nil
}

// Rename changes a squad's name.
func (s *Service) Rename(ctx context.Context, id pgtype.UUID, name string) (Squad, error) {
	name, err := cleanName(name)
	if err != nil {
		return Squad{}, err
	}
	var out Squad
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		row, err := q.LockSquad(ctx, id)
		before, err := found(row, err)
		if err != nil {
			return err
		}
		if row, err = q.RenameSquad(ctx, db.RenameSquadParams{ID: id, Name: name}); err != nil {
			return fmt.Errorf("rename squad: %w", err)
		}
		out = fromRow(row)
		return audit.Record(ctx, q, audit.Entry{SquadID: id, EntityType: "squad", EntityID: id, Action: "renamed", Before: before, After: out})
	})
	return out, err
}

// Members returns one page of active members by name, and how many there are in total.
func (s *Service) Members(ctx context.Context, squadID pgtype.UUID, limit, offset int32) ([]Member, int64, error) {
	if _, err := s.Get(ctx, squadID); err != nil {
		return nil, 0, err
	}
	q := db.New(s.pool)
	total, err := q.CountMembers(ctx, squadID)
	if err != nil {
		return nil, 0, fmt.Errorf("count members: %w", err)
	}
	rows, err := q.ListMembers(ctx, db.ListMembersParams{SquadID: squadID, RowLimit: limit, RowOffset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list members: %w", err)
	}
	out := make([]Member, len(rows))
	for i, r := range rows {
		out[i] = Member(r)
	}
	return out, total, nil
}

// AddMember lets a player join, or rejoin, a squad.
func (s *Service) AddMember(ctx context.Context, squadID, playerID pgtype.UUID) (Member, error) {
	if !playerID.Valid {
		return Member{}, fault.Invalid(fault.Field{Field: "player_id", Code: "required", Message: "Required"})
	}
	var out Member
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		row, err := q.GetSquad(ctx, squadID)
		if _, err := found(row, err); err != nil {
			return err
		}
		player, err := q.GetPlayer(ctx, playerID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.Invalid(fault.Field{Field: "player_id", Code: "unknown_player", Message: "No such player"})
		} else if err != nil {
			return fmt.Errorf("read player: %w", err)
		}
		m, err := q.InsertMembership(ctx, db.InsertMembershipParams{SquadID: squadID, PlayerID: playerID})
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "squad_memberships_one_active" {
			return fault.New(fault.InvalidState, "This player is already in the squad")
		} else if err != nil {
			return fmt.Errorf("insert membership: %w", err)
		}
		out = Member{m.PlayerID, player.DisplayName, m.JoinedAt}
		return audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "membership", EntityID: m.ID, Action: "joined", After: out})
	})
	return out, err
}

// EndMembership removes a player from the squad's current members and keeps the history.
func (s *Service) EndMembership(ctx context.Context, squadID, playerID pgtype.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.EndMembership(ctx, db.EndMembershipParams{SquadID: squadID, PlayerID: playerID})
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.New(fault.NotFound, "This player is not in the squad")
		} else if err != nil {
			return fmt.Errorf("end membership: %w", err)
		}
		return audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "membership", EntityID: m.ID, Action: "left",
			Before: map[string]any{"player_id": m.PlayerID, "left_at": nil}, After: map[string]any{"player_id": m.PlayerID, "left_at": m.LeftAt}})
	})
}

func fromRow(r db.Squad) Squad { return Squad{r.ID, r.Name, r.CreatedAt, r.UpdatedAt} }

func found(row db.Squad, err error) (Squad, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return Squad{}, fault.New(fault.NotFound, "No such squad")
	} else if err != nil {
		return Squad{}, fmt.Errorf("read squad: %w", err)
	}
	return fromRow(row), nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if bad := fault.CheckText(nil, "name", name, maxNameLength); bad != nil {
		return "", fault.Invalid(bad...)
	}
	return name, nil
}
