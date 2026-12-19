// Package players owns player profiles and the gamertags that identify them.
package players

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const (
	maxNameLength     = 60
	maxBioLength      = 500
	maxGamertagLength = 40
)

var platforms = []string{"playstation", "xbox", "switch", "pc"}

// Player is a tracked person. Gamertags include former ones.
type Player struct {
	ID          pgtype.UUID `json:"id"`
	DisplayName string      `json:"display_name"`
	Bio         *string     `json:"bio"`
	ArchivedAt  *time.Time  `json:"archived_at"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Gamertags   []Gamertag  `json:"gamertags"`
}

// Gamertag is a platform account name that a player uses now or used before.
type Gamertag struct {
	Platform  string    `json:"platform"`
	Gamertag  string    `json:"gamertag"`
	IsCurrent bool      `json:"is_current"`
	CreatedAt time.Time `json:"created_at"`
}

// NewPlayer is what registering a player needs. A player without a gamertag could never be matched to a game.
type NewPlayer struct {
	DisplayName string  `json:"display_name"`
	Bio         *string `json:"bio"`
	NewGamertag
}

// NewGamertag names an account on a platform.
type NewGamertag struct {
	Platform string `json:"platform"`
	Gamertag string `json:"gamertag"`
}

// Changes holds the fields to update. Nil leaves a field alone; an empty bio removes it.
type Changes struct {
	DisplayName *string `json:"display_name"`
	Bio         *string `json:"bio"`
	Archived    *bool   `json:"archived"`
}

// Service manages players.
type Service struct{ pool *pgxpool.Pool }

// NewService returns a player service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool} }

// Create registers a player together with a first gamertag.
func (s *Service) Create(ctx context.Context, in NewPlayer) (Player, error) {
	in.DisplayName, in.Gamertag = strings.TrimSpace(in.DisplayName), strings.TrimSpace(in.Gamertag)
	in.Bio = cleanBio(in.Bio)
	bad := append(checkProfile(in.DisplayName, in.Bio), checkGamertag(in.NewGamertag)...)
	if bad != nil {
		return Player{}, fault.Invalid(bad...)
	}
	return s.change(ctx, "created", func(q *db.Queries) (before *Player, id pgtype.UUID, err error) {
		row, err := q.InsertPlayer(ctx, db.InsertPlayerParams{DisplayName: in.DisplayName, Bio: in.Bio})
		if err != nil {
			return nil, id, fmt.Errorf("insert player: %w", err)
		}
		return nil, row.ID, insertGamertag(ctx, q, row.ID, in.NewGamertag)
	})
}

// Get returns one player, archived or not.
func (s *Service) Get(ctx context.Context, id pgtype.UUID) (Player, error) {
	return load(ctx, db.New(s.pool), id)
}

// List returns one page of players by name, and how many there are in total.
func (s *Service) List(ctx context.Context, includeArchived bool, limit, offset int32) ([]Player, int64, error) {
	q := db.New(s.pool)
	total, err := q.CountPlayers(ctx, includeArchived)
	if err != nil {
		return nil, 0, fmt.Errorf("count players: %w", err)
	}
	rows, err := q.ListPlayers(ctx, db.ListPlayersParams{IncludeArchived: includeArchived, RowLimit: limit, RowOffset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list players: %w", err)
	}
	out, err := withGamertags(ctx, q, rows...)
	return out, total, err
}

// Update edits a profile, or archives or restores it.
func (s *Service) Update(ctx context.Context, id pgtype.UUID, in Changes) (Player, error) {
	return s.change(ctx, "updated", func(q *db.Queries) (*Player, pgtype.UUID, error) {
		before, err := lock(ctx, q, id)
		if err != nil {
			return nil, id, err
		}
		set := db.UpdatePlayerParams{ID: id, DisplayName: before.DisplayName, Bio: before.Bio, ArchivedAt: before.ArchivedAt}
		if in.DisplayName != nil {
			set.DisplayName = strings.TrimSpace(*in.DisplayName)
		}
		if in.Bio != nil {
			set.Bio = cleanBio(in.Bio)
		}
		if in.Archived != nil && *in.Archived != (before.ArchivedAt != nil) {
			set.ArchivedAt = nil
			if *in.Archived {
				now := time.Now()
				set.ArchivedAt = &now
			}
		}
		if bad := checkProfile(set.DisplayName, set.Bio); bad != nil {
			return nil, id, fault.Invalid(bad...)
		}
		if _, err := q.UpdatePlayer(ctx, set); err != nil {
			return nil, id, fmt.Errorf("update player: %w", err)
		}
		return &before, id, nil
	})
}

// SetGamertag makes tag the player's current gamertag on its platform. The previous one is kept, so old screenshots still
// match, and a player can go back to a former one.
func (s *Service) SetGamertag(ctx context.Context, id pgtype.UUID, tag NewGamertag) (Player, error) {
	tag.Gamertag = strings.TrimSpace(tag.Gamertag)
	if bad := checkGamertag(tag); bad != nil {
		return Player{}, fault.Invalid(bad...)
	}
	return s.change(ctx, "gamertag_set", func(q *db.Queries) (*Player, pgtype.UUID, error) {
		before, err := lock(ctx, q, id)
		if err != nil {
			return nil, id, err
		}
		if err := q.RetireCurrentGamertag(ctx, db.RetireCurrentGamertagParams{PlayerID: id, Platform: tag.Platform}); err != nil {
			return nil, id, fmt.Errorf("retire gamertag: %w", err)
		}
		revived, err := q.ReviveGamertag(ctx, db.ReviveGamertagParams{Gamertag: tag.Gamertag, PlayerID: id, Platform: tag.Platform})
		if err != nil {
			return nil, id, fmt.Errorf("revive gamertag: %w", err)
		}
		if revived == 0 {
			err = insertGamertag(ctx, q, id, tag)
		}
		return &before, id, err
	})
}

// change runs fn and its audit entry in one transaction and returns the resulting player.
func (s *Service) change(ctx context.Context, action string, fn func(*db.Queries) (before *Player, id pgtype.UUID, err error)) (Player, error) {
	var after Player
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		before, id, err := fn(q)
		if err != nil {
			return err
		}
		if after, err = load(ctx, q, id); err != nil {
			return err
		}
		entry := audit.Entry{EntityType: "player", EntityID: id, Action: action, After: after}
		if before != nil {
			entry.Before = before
		}
		return audit.Record(ctx, q, entry)
	})
	return after, err
}

func load(ctx context.Context, q *db.Queries, id pgtype.UUID) (Player, error) {
	row, err := q.GetPlayer(ctx, id)
	return one(ctx, q, row, err)
}

func lock(ctx context.Context, q *db.Queries, id pgtype.UUID) (Player, error) {
	row, err := q.LockPlayer(ctx, id)
	return one(ctx, q, row, err)
}

func one(ctx context.Context, q *db.Queries, row db.Player, err error) (Player, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, fault.New(fault.NotFound, "No such player")
	} else if err != nil {
		return Player{}, fmt.Errorf("read player: %w", err)
	}
	out, err := withGamertags(ctx, q, row)
	if err != nil {
		return Player{}, err
	}
	return out[0], nil
}

func withGamertags(ctx context.Context, q *db.Queries, rows ...db.Player) ([]Player, error) {
	ids := make([]pgtype.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	tags, err := q.ListGamertags(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list gamertags: %w", err)
	}
	byPlayer := map[pgtype.UUID][]Gamertag{}
	for _, t := range tags {
		byPlayer[t.PlayerID] = append(byPlayer[t.PlayerID], Gamertag{t.Platform, t.Gamertag, t.IsCurrent, t.CreatedAt})
	}
	out := make([]Player, len(rows))
	for i, r := range rows {
		out[i] = Player{r.ID, r.DisplayName, r.Bio, r.ArchivedAt, r.CreatedAt, r.UpdatedAt, byPlayer[r.ID]}
	}
	return out, nil
}

func insertGamertag(ctx context.Context, q *db.Queries, id pgtype.UUID, tag NewGamertag) error {
	err := q.InsertGamertag(ctx, db.InsertGamertagParams{PlayerID: id, Platform: tag.Platform, Gamertag: tag.Gamertag})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "player_gamertags_unique_tag" {
		return errTaken()
	} else if err != nil {
		return fmt.Errorf("insert gamertag: %w", err)
	}
	return nil
}

func errTaken() error {
	const message = "Another player has or had this gamertag on this platform"
	return &fault.Error{Kind: fault.GamertagTaken, Message: message,
		Fields: []fault.Field{{Field: "gamertag", Code: "taken", Message: message}}}
}

func cleanBio(bio *string) *string {
	if bio == nil || strings.TrimSpace(*bio) == "" {
		return nil
	}
	clean := strings.TrimSpace(*bio)
	return &clean
}

func checkProfile(name string, bio *string) (bad []fault.Field) {
	bad = checkText(bad, "display_name", name, maxNameLength)
	if bio != nil {
		bad = checkText(bad, "bio", *bio, maxBioLength)
	}
	return bad
}

func checkGamertag(tag NewGamertag) (bad []fault.Field) {
	if !slices.Contains(platforms, tag.Platform) {
		bad = append(bad, fault.Field{Field: "platform", Code: "unknown_platform", Message: "Must be one of: " + strings.Join(platforms, ", ")})
	}
	if strings.EqualFold(tag.Gamertag, "AI Player") {
		return append(bad, fault.Field{Field: "gamertag", Code: "reserved", Message: "The game uses this label for computer-controlled players"})
	}
	return checkText(bad, "gamertag", tag.Gamertag, maxGamertagLength)
}

func checkText(bad []fault.Field, field, value string, longest int) []fault.Field {
	switch {
	case value == "":
		return append(bad, fault.Field{Field: field, Code: "required", Message: "Required"})
	case utf8.RuneCountInString(value) > longest:
		return append(bad, fault.Field{Field: field, Code: "too_long", Message: fmt.Sprintf("At most %d characters", longest)})
	case strings.ContainsRune(value, 0): // PostgreSQL text cannot hold it
		return append(bad, fault.Field{Field: field, Code: "invalid_character", Message: "Contains an invalid character"})
	}
	return bad
}
