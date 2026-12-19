package matchups

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

// Defender is the matchup of one registered teammate in one game.
type Defender struct {
	ParticipantID  pgtype.UUID    `json:"participant_id"`
	Classification Classification `json:"classification"`
	Reason         string         `json:"reason"`
	OpponentIDs    []pgtype.UUID  `json:"opponent_ids"`
	// MarkedOpponentID is whom the arrows on the screenshot point at. It is a hint and never counts by itself.
	MarkedOpponentID pgtype.UUID `json:"marked_opponent_id"`
}

// Assignments are the matchups of one game. GameRevision says which version of its rows they belong to.
type Assignments struct {
	GameRevision int32      `json:"game_revision"`
	Defenders    []Defender `json:"defenders"`
}

// Entry records one defender's matchup.
type Entry struct {
	ParticipantID pgtype.UUID   `json:"participant_id"`
	Status        string        `json:"status"`
	OpponentIDs   []pgtype.UUID `json:"opponent_ids"`
}

// Update replaces every record of a game. A defender without an entry goes back to what can be assumed.
type Update struct {
	GameRevision *int32  `json:"game_revision"`
	Entries      []Entry `json:"entries"`
}

// Service reads and records defensive assignments.
type Service struct{ pool *pgxpool.Pool }

// NewService returns an assignment service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool} }

// Get returns every registered teammate's matchup in a game.
func (s *Service) Get(ctx context.Context, squadID, gameID pgtype.UUID) (Assignments, error) {
	q := db.New(s.pool)
	game, err := q.GetGame(ctx, db.GetGameParams{SquadID: squadID, ID: gameID})
	return load(ctx, q, game, err)
}

// Replace records the matchups of a game that counts.
func (s *Service) Replace(ctx context.Context, squadID, gameID pgtype.UUID, in Update) (Assignments, error) {
	var out Assignments
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		game, err := q.LockGame(ctx, db.LockGameParams{SquadID: squadID, ID: gameID})
		before, err := load(ctx, q, game, err)
		if err != nil {
			return err
		}
		if game.VoidedAt != nil {
			return fault.New(fault.InvalidState, "Restore this game before recording matchups")
		}
		if in.GameRevision == nil {
			return fault.Invalid(fault.Field{Field: "game_revision", Code: "required", Message: "Required"})
		}
		if *in.GameRevision != game.Revision {
			return fault.New(fault.RevisionConflict, "This game was corrected since you opened it. Reload it first")
		}
		rows, err := q.ListGameRows(ctx, gameID)
		if err != nil {
			return fmt.Errorf("list participants: %w", err)
		}
		if bad := check(in.Entries, rows); bad != nil {
			return fault.Invalid(bad...)
		}
		if err := q.DeleteAssignments(ctx, gameID); err != nil {
			return fmt.Errorf("delete assignments: %w", err)
		}
		for _, e := range in.Entries {
			opponents := e.OpponentIDs
			if e.Status == string(Unavailable) {
				opponents = []pgtype.UUID{{}} // one row that names nobody
			}
			for _, o := range opponents {
				if err := q.InsertAssignment(ctx, db.InsertAssignmentParams{GameID: gameID, DefenderParticipantID: e.ParticipantID,
					OpponentParticipantID: o, Status: e.Status}); err != nil {
					return fmt.Errorf("insert assignment: %w", err)
				}
			}
		}
		if out, err = load(ctx, q, game, nil); err != nil {
			return err
		}
		return audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "game_assignments", EntityID: gameID, Action: "replaced",
			Before: before, After: out})
	})
	return out, err
}

func check(entries []Entry, rows []db.GameParticipant) (bad []fault.Field) {
	side := map[pgtype.UUID]string{}
	for _, r := range rows {
		if r.Side == "opponent" || r.PlayerID.Valid {
			side[r.ID] = r.Side
		}
	}
	defenders := map[pgtype.UUID]bool{}
	for i, e := range entries {
		add := func(field, code, message string) {
			bad = append(bad, fault.Field{Field: fmt.Sprintf("entries[%d].%s", i, field), Code: code, Message: message})
		}
		if side[e.ParticipantID] != "ours" {
			add("participant_id", "unknown_defender", "Not one of your players in this game")
		}
		if defenders[e.ParticipantID] {
			add("participant_id", "repeated", "Each defender can have one entry")
		}
		defenders[e.ParticipantID] = true
		switch e.Status {
		case string(Confirmed):
			if len(e.OpponentIDs) == 0 {
				add("opponent_ids", "required", "Choose whom this player guarded")
			}
		case string(Unavailable):
			if len(e.OpponentIDs) > 0 {
				add("opponent_ids", "not_allowed", "An unknown matchup names nobody")
			}
		default:
			add("status", "unknown_status", "Must be confirmed or unavailable")
		}
		seen := map[pgtype.UUID]bool{}
		for _, o := range e.OpponentIDs {
			if side[o] != "opponent" || seen[o] {
				add("opponent_ids", "unknown_opponent", "Must be different opponents of this game")
				break
			}
			seen[o] = true
		}
	}
	return bad
}

func load(ctx context.Context, q *db.Queries, game db.Game, err error) (Assignments, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return Assignments{}, fault.New(fault.NotFound, "No such game")
	} else if err != nil {
		return Assignments{}, fmt.Errorf("read game: %w", err)
	}
	rows, err := q.ListGameRows(ctx, game.ID)
	if err != nil {
		return Assignments{}, fmt.Errorf("list participants: %w", err)
	}
	stored, err := q.ListAssignments(ctx, game.ID)
	if err != nil {
		return Assignments{}, fmt.Errorf("list assignments: %w", err)
	}
	marked, err := markedRows(ctx, q, game.ID)
	if err != nil {
		return Assignments{}, err
	}
	records := Records(stored)
	var opponents []Opponent
	slots := map[int16]pgtype.UUID{}
	for _, r := range rows {
		if r.Side == "opponent" {
			opponents, slots[r.Slot] = append(opponents, Opponent{r.ID, r.PositionPlayed}), r.ID
		}
	}
	out := Assignments{GameRevision: game.Revision, Defenders: []Defender{}}
	for _, r := range rows {
		if r.Side != "ours" || !r.PlayerID.Valid {
			continue
		}
		d := Defender{ParticipantID: r.ID, MarkedOpponentID: slots[marked[r.Slot]]}
		d.Classification, d.OpponentIDs, d.Reason = Classify(r.PositionPlayed, opponents, records[r.ID])
		if d.OpponentIDs == nil {
			d.OpponentIDs = []pgtype.UUID{}
		}
		out.Defenders = append(out.Defenders, d)
	}
	return out, nil
}

// Records groups stored rows by defender.
func Records(rows []db.DefensiveAssignment) map[pgtype.UUID]*Record {
	out := map[pgtype.UUID]*Record{}
	for _, a := range rows {
		r := out[a.DefenderParticipantID]
		if r == nil {
			r = &Record{}
			out[a.DefenderParticipantID] = r
		}
		if a.OpponentParticipantID.Valid {
			r.Opponents = append(r.Opponents, a.OpponentParticipantID)
		} else {
			r.Unavailable = true
		}
	}
	return out
}

// markedRows returns the pairs of rows that the arrows on the screenshot joined.
func markedRows(ctx context.Context, q *db.Queries, gameID pgtype.UUID) (map[int16]int16, error) {
	raw, err := q.GetReadMatchups(ctx, gameID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // entered by hand
	} else if err != nil {
		return nil, fmt.Errorf("read arrows: %w", err)
	}
	var pairs []struct{ Ours, Opponent int16 }
	if err := json.Unmarshal(raw, &pairs); err != nil {
		return nil, fmt.Errorf("read arrows: %w", err)
	}
	out := map[int16]int16{}
	for _, p := range pairs {
		out[p.Ours] = p.Opponent
	}
	return out, nil
}
