package squads

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

// Goal is what a squad wants a team metric to be in each game.
type Goal struct {
	ID         pgtype.UUID `json:"id"`
	Metric     string      `json:"metric"`
	Direction  string      `json:"direction"`
	Target     float64     `json:"target"`
	ArchivedAt *time.Time  `json:"archived_at"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// GoalChanges holds the fields of a goal to set. Nil leaves a field alone.
type GoalChanges struct {
	Metric    *string  `json:"metric"`
	Direction *string  `json:"direction"`
	Target    *float64 `json:"target"`
	Archived  *bool    `json:"archived"`
}

func (in GoalChanges) apply(g *Goal) error {
	var bad []fault.Field
	if in.Metric != nil {
		g.Metric = *in.Metric
	}
	if in.Direction != nil {
		g.Direction = *in.Direction
	}
	if in.Target != nil {
		g.Target = *in.Target
	}
	if in.Archived != nil && *in.Archived != (g.ArchivedAt != nil) {
		g.ArchivedAt = nil
		if *in.Archived {
			now := time.Now()
			g.ArchivedAt = &now
		}
	}
	if !analytics.GoalMetric(g.Metric) {
		bad = append(bad, fault.Field{Field: "metric", Code: "unknown_metric", Message: "Choose a metric"})
	}
	if g.Direction != analytics.AtMost && g.Direction != analytics.AtLeast {
		bad = append(bad, fault.Field{Field: "direction", Code: "unknown_direction", Message: "Choose at most or at least"})
	}
	if low, high := analytics.GoalRange(g.Metric); g.Target < low || g.Target > high {
		message := fmt.Sprintf("Must be from %v to %v", low, high)
		if high == 1 {
			message = "Must be from 0% to 100%"
		}
		bad = append(bad, fault.Field{Field: "target", Code: "out_of_range", Message: message})
	}
	if bad != nil {
		return fault.Invalid(bad...)
	}
	return nil
}

// AddGoal sets a new goal.
func (s *Service) AddGoal(ctx context.Context, squadID pgtype.UUID, in GoalChanges) (Goal, error) {
	if in.Target == nil {
		return Goal{}, fault.Invalid(fault.Field{Field: "target", Code: "required", Message: "Required"})
	}
	in.Archived = nil
	var out Goal
	if err := in.apply(&out); err != nil {
		return Goal{}, err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		squad, err := q.GetSquad(ctx, squadID)
		if _, err := found(squad, err); err != nil {
			return err
		}
		row, err := q.InsertGoal(ctx, db.InsertGoalParams{SquadID: squadID, Metric: out.Metric, Direction: out.Direction, Target: out.Target})
		if err != nil {
			return goalError(err)
		}
		out = goalOf(row)
		return audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "goal", EntityID: row.ID, Action: "created", After: out})
	})
	return out, err
}

// UpdateGoal changes, archives or restores a goal.
func (s *Service) UpdateGoal(ctx context.Context, squadID, id pgtype.UUID, in GoalChanges) (Goal, error) {
	var out Goal
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		row, err := q.LockGoal(ctx, db.LockGoalParams{ID: id, SquadID: squadID})
		if errors.Is(err, pgx.ErrNoRows) {
			return fault.New(fault.NotFound, "No such goal")
		} else if err != nil {
			return fmt.Errorf("read goal: %w", err)
		}
		before := goalOf(row)
		set := before
		if err := in.apply(&set); err != nil {
			return err
		}
		row, err = q.UpdateGoal(ctx, db.UpdateGoalParams{ID: id, SquadID: squadID, Metric: set.Metric, Direction: set.Direction,
			Target: set.Target, ArchivedAt: set.ArchivedAt})
		if err != nil {
			return goalError(err)
		}
		out = goalOf(row)
		return audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "goal", EntityID: id, Action: "updated", Before: before, After: out})
	})
	return out, err
}

func goalOf(r db.SquadGoal) Goal {
	return Goal{r.ID, r.Metric, r.Direction, r.Target, r.ArchivedAt, r.CreatedAt, r.UpdatedAt}
}

func goalError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "squad_goals_active" {
		return fault.New(fault.InvalidState, "The squad already has this goal")
	}
	return fmt.Errorf("save goal: %w", err)
}
