package reports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

// Report is a result with the version of the data it was computed from.
type Report struct {
	DataRevision int64           `json:"data_revision"`
	ComputedAt   time.Time       `json:"computed_at"`
	Names        Names           `json:"names"`
	Data         json.RawMessage `json:"data"`
}

// Service computes reports.
type Service struct {
	pool  *pgxpool.Pool
	fresh bool // neither read nor write snapshots
}

// NewService returns a report service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Scope limits a report to one edition, to games played from From until before To, or both. A dated scope leaves out
// games whose time is unknown.
type Scope struct {
	Edition  *string
	From, To *time.Time
}

func (s Scope) keeps(g *analytics.Game) bool {
	if s.From == nil && s.To == nil {
		return true
	}
	return g.PlayedAt != nil && (s.From == nil || !g.PlayedAt.Before(*s.From)) && (s.To == nil || g.PlayedAt.Before(*s.To))
}

// request names a result. Key must contain everything that changes it, except its scope: scoped requests are not kept.
type request struct {
	kind, key string
	scope     Scope
	once      bool // never kept, because there are too many variants
	compute   func(context.Context, *source) (any, error)
}

func (s *Service) run(ctx context.Context, squadID pgtype.UUID, r request) (Report, error) {
	var out Report
	var games int
	keep := false
	// One view of the data: a change during the calculation belongs to a later revision.
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := db.New(tx)
		squad, err := q.GetSquad(ctx, squadID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.New(fault.NotFound, "No such squad")
		} else if err != nil {
			return fmt.Errorf("read squad: %w", err)
		}
		out.DataRevision = squad.DataRevision
		if out.Names, err = loadNames(ctx, q, squadID, r.scope.Edition); err != nil {
			return err
		}
		keep = r.scope == (Scope{}) && !r.once && !s.fresh
		if keep {
			old, err := q.GetSnapshot(ctx, db.GetSnapshotParams{SquadID: squadID, SubjectType: r.kind, SubjectKey: r.key,
				DataRevision: squad.DataRevision, FormulaVersion: analytics.FormulaVersion})
			if err == nil {
				out.Data, out.ComputedAt, keep = old.Payload, old.ComputedAt, false
				return nil
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("read snapshot: %w", err)
			}
		}
		src := &source{names: out.Names, q: q, squadID: squadID}
		if src.games, err = loadGames(ctx, q, squadID, r.scope.Edition); err != nil {
			return err
		}
		src.games = slices.DeleteFunc(src.games, func(g *analytics.Game) bool { return !r.scope.keeps(g) })
		src.winRate, games = analytics.SquadWinRate(src.games), len(src.games)
		result, err := r.compute(ctx, src)
		if err != nil {
			return err
		}
		out.ComputedAt = time.Now()
		if out.Data, err = json.Marshal(result); err != nil {
			return fmt.Errorf("encode report: %w", err)
		}
		return nil
	})
	if err != nil || !keep {
		return out, err
	}
	err = db.New(s.pool).SaveSnapshot(ctx, db.SaveSnapshotParams{SquadID: squadID, SubjectType: r.kind, SubjectKey: r.key,
		FormulaVersion: analytics.FormulaVersion, DataRevision: out.DataRevision, Games: int32(games), Payload: out.Data, ComputedAt: out.ComputedAt}) //nolint:gosec // far below the limit
	if err != nil {
		return out, fmt.Errorf("save snapshot: %w", err)
	}
	return out, nil
}

func missing(what string) error { return fault.New(fault.NotFound, "No such "+what) }

func invalid(field, code, message string) error {
	return fault.Invalid(fault.Field{Field: field, Code: code, Message: message})
}
