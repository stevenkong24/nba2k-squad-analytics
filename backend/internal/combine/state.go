// Package combine gives two computers the same data. It reads all source records, merges them with those of the other
// computer, writes the difference and moves encrypted files through a private Git repository.
package combine

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
)

// State is every source record of a database, sorted by key. Unfinished and discarded imports are left out, and so is what can
// be worked out again. Records that both computers know by content, not by ID, have no ID here.
type State struct {
	Schema      int64          `json:"schema"`
	Squads      []squads.Squad `json:"squads"`
	Players     []Player       `json:"players"`
	Gamertags   []Gamertag     `json:"gamertags"`
	Memberships []Membership   `json:"memberships"`
	Goals       []Goal         `json:"goals"`
	Screenshots []Screenshot   `json:"screenshots"`
	Imports     []Evidence     `json:"imports"`
	Builds      []builds.Build `json:"builds"`
	Games       []games.Stored `json:"games"`
	Audit       []AuditEntry   `json:"audit"`
}

// Player is a profile and which gamertag is current.
type Player struct {
	ID          pgtype.UUID `json:"id"`
	DisplayName string      `json:"display_name"`
	Bio         *string     `json:"bio"`
	Gamertag    string      `json:"gamertag"` // the current one, in lower case
	ArchivedAt  *time.Time  `json:"archived_at"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Gamertag is a name that a player has or had.
type Gamertag struct {
	PlayerID  pgtype.UUID `json:"player_id"`
	Gamertag  string      `json:"gamertag"`
	CreatedAt time.Time   `json:"created_at"`
}

// Membership is a player's time in a squad.
type Membership struct {
	SquadID  pgtype.UUID `json:"squad_id"`
	PlayerID pgtype.UUID `json:"player_id"`
	JoinedAt time.Time   `json:"joined_at"`
	LeftAt   *time.Time  `json:"left_at"`
}

// Goal is a squad's goal.
type Goal struct {
	SquadID pgtype.UUID `json:"squad_id"`
	squads.Goal
}

// Screenshot describes an original. Its file has the hash as its name.
type Screenshot struct {
	SquadID          pgtype.UUID `json:"squad_id"`
	SHA256           string      `json:"sha256"`
	MimeType         string      `json:"mime_type"`
	ByteSize         int64       `json:"byte_size"`
	OriginalFilename *string     `json:"original_filename"`
	CreatedAt        time.Time   `json:"created_at"`
}

// Evidence is a confirmed import: what a game or build was read from. Without screenshots, they are on the other computer.
type Evidence struct {
	ID          pgtype.UUID     `json:"id"`
	SquadID     pgtype.UUID     `json:"squad_id"`
	Edition     string          `json:"edition"`
	Kind        string          `json:"kind"`
	Draft       json.RawMessage `json:"draft"`
	Revision    int32           `json:"revision"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Screenshots []string        `json:"screenshots"` // hashes, in order
	Readings    []Reading       `json:"readings"`
}

// Reading is a finished extraction.
type Reading struct {
	ID            pgtype.UUID     `json:"id"`
	Attempt       int16           `json:"attempt"`
	Status        string          `json:"status"`
	Provider      *string         `json:"provider"`
	Model         *string         `json:"model"`
	PromptVersion *string         `json:"prompt_version"`
	RawResponse   json.RawMessage `json:"raw_response"`
	Payload       json.RawMessage `json:"payload"`
	Error         *string         `json:"error"`
	CreatedAt     time.Time       `json:"created_at"`
	FinishedAt    *time.Time      `json:"finished_at"`
}

// AuditEntry is one entry of the audit log.
type AuditEntry struct {
	ID         pgtype.UUID     `json:"id"`
	SquadID    pgtype.UUID     `json:"squad_id"`
	EntityType string          `json:"entity_type"`
	EntityID   pgtype.UUID     `json:"entity_id"`
	Action     string          `json:"action"`
	Before     json.RawMessage `json:"before"`
	After      json.RawMessage `json:"after"`
	Reason     *string         `json:"reason"`
	CreatedAt  time.Time       `json:"created_at"`
}

// read returns the state that the transaction sees.
func read(ctx context.Context, tx pgx.Tx) (State, error) {
	q := db.New(tx)
	var s State
	fail := func(what string, err error) (State, error) { return State{}, fmt.Errorf("read %s: %w", what, err) }
	if err := tx.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&s.Schema); err != nil {
		return fail("schema version", err)
	}
	squadRows, err := q.ListAllSquads(ctx)
	if err != nil {
		return fail("squads", err)
	}
	for _, r := range squadRows {
		s.Squads = append(s.Squads, squads.Squad{ID: r.ID, Name: r.Name, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt})
	}
	tags, err := q.ListAllGamertags(ctx)
	if err != nil {
		return fail("gamertags", err)
	}
	current := map[pgtype.UUID]string{}
	for _, r := range tags {
		if r.IsCurrent {
			current[r.PlayerID] = tagKey(r.Gamertag)
		}
		s.Gamertags = append(s.Gamertags, Gamertag{r.PlayerID, r.Gamertag, r.CreatedAt})
	}
	playerRows, err := q.ListAllPlayers(ctx)
	if err != nil {
		return fail("players", err)
	}
	for _, r := range playerRows {
		s.Players = append(s.Players, Player{r.ID, r.DisplayName, r.Bio, current[r.ID], r.ArchivedAt, r.CreatedAt, r.UpdatedAt})
	}
	memberRows, err := q.ListAllMemberships(ctx)
	if err != nil {
		return fail("memberships", err)
	}
	for _, r := range memberRows {
		s.Memberships = append(s.Memberships, Membership{r.SquadID, r.PlayerID, r.JoinedAt, r.LeftAt})
	}
	goalRows, err := q.ListAllGoals(ctx)
	if err != nil {
		return fail("goals", err)
	}
	for _, r := range goalRows {
		s.Goals = append(s.Goals, Goal{r.SquadID, squads.Goal{ID: r.ID, Metric: r.Metric, Direction: r.Direction, Target: r.Target,
			ArchivedAt: r.ArchivedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}})
	}
	if err := s.readImports(ctx, q); err != nil {
		return State{}, err
	}
	if s.Builds, err = builds.All(ctx, q); err != nil {
		return State{}, err
	}
	if s.Games, err = games.All(ctx, q); err != nil {
		return State{}, err
	}
	entries, err := q.ListAllAuditEntries(ctx)
	if err != nil {
		return fail("audit entries", err)
	}
	for _, r := range entries {
		s.Audit = append(s.Audit, AuditEntry{r.ID, r.SquadID, r.EntityType, r.EntityID, r.Action, r.Before, r.After, r.Reason, r.CreatedAt})
	}
	return tidy(s)
}

func (s *State) readImports(ctx context.Context, q *db.Queries) error {
	rows, err := q.ListConfirmedIngestions(ctx)
	if err != nil {
		return fmt.Errorf("read imports: %w", err)
	}
	files, err := q.ListConfirmedScreenshots(ctx)
	if err != nil {
		return fmt.Errorf("read screenshots: %w", err)
	}
	readings, err := q.ListConfirmedExtractions(ctx)
	if err != nil {
		return fmt.Errorf("read extractions: %w", err)
	}
	at := map[pgtype.UUID]int{}
	for i, r := range rows {
		at[r.ID] = i
		s.Imports = append(s.Imports, Evidence{ID: r.ID, SquadID: r.SquadID, Edition: r.Edition, Kind: r.Kind, Draft: r.Draft,
			Revision: r.Revision, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt})
	}
	for _, r := range files {
		e := &s.Imports[at[r.IngestionID]]
		e.Screenshots = append(e.Screenshots, r.Sha256)
		s.Screenshots = append(s.Screenshots, Screenshot{r.SquadID, r.Sha256, r.MimeType, r.ByteSize, r.OriginalFilename, r.CreatedAt})
	}
	for _, r := range readings {
		e := &s.Imports[at[r.IngestionID]]
		e.Readings = append(e.Readings, Reading{r.ID, r.Attempt, r.Status, r.Provider, r.Model, r.PromptVersion, r.RawResponse, r.Payload,
			r.Error, r.CreatedAt, r.FinishedAt})
	}
	return nil
}

// tidy sorts every list, drops repeated screenshots and writes values as a file would, so that equal data is equal text.
func tidy(s State) (State, error) {
	s.Squads = sorted(s.Squads, squadKey)
	s.Players = sorted(s.Players, playerKey)
	s.Gamertags = sorted(s.Gamertags, gamertagKey)
	s.Memberships = sorted(s.Memberships, membershipKey)
	s.Goals = sorted(s.Goals, goalKey)
	s.Screenshots = sorted(s.Screenshots, screenshotKey)
	s.Imports = sorted(s.Imports, importKey)
	s.Builds = sorted(s.Builds, buildKey)
	s.Games = sorted(s.Games, gameKey)
	s.Audit = sorted(s.Audit, auditKey)
	b, err := json.Marshal(s)
	if err != nil {
		return State{}, fmt.Errorf("encode data: %w", err)
	}
	var out State
	if err := json.Unmarshal(b, &out); err != nil {
		return State{}, fmt.Errorf("decode data: %w", err)
	}
	return out, nil
}

func squadKey(s squads.Squad) string    { return s.ID.String() }
func playerKey(p Player) string         { return p.ID.String() }
func gamertagKey(g Gamertag) string     { return tagKey(g.Gamertag) }
func tagKey(tag string) string          { return strings.ToLower(tag) }
func goalKey(g Goal) string             { return g.ID.String() }
func screenshotKey(s Screenshot) string { return s.SquadID.String() + "/" + s.SHA256 }
func importKey(e Evidence) string       { return e.ID.String() }
func buildKey(b builds.Build) string    { return b.ID.String() }
func gameKey(g games.Stored) string     { return g.ID.String() }
func auditKey(e AuditEntry) string      { return e.ID.String() }
func membershipKey(m Membership) string {
	return m.SquadID.String() + "/" + m.PlayerID.String() + "/" + m.JoinedAt.UTC().Format("2006-01-02T15:04:05.000000Z")
}

// pack turns a state into the content of the file data.
func pack(s State) ([]byte, error) {
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if err := json.NewEncoder(w).Encode(s); err != nil {
		return nil, fmt.Errorf("encode data: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("compress data: %w", err)
	}
	return out.Bytes(), nil
}

func unpack(file []byte) (State, error) {
	var s State
	r, err := gzip.NewReader(bytes.NewReader(file))
	if err != nil {
		return s, fmt.Errorf("unpack data: %w", err)
	}
	text, err := io.ReadAll(r)
	if err != nil {
		return s, fmt.Errorf("unpack data: %w", err)
	}
	if err := json.Unmarshal(text, &s); err != nil {
		return s, fmt.Errorf("decode data: %w", err)
	}
	return s, nil
}
