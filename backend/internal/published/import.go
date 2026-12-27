package published

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
)

// Summary counts what was imported.
type Summary struct {
	Squads, Players, Builds, Games, Voided, Goals int
}

// ErrNotEmpty means that the database already holds data.
var ErrNotEmpty = errors.New("nothing was imported: the database already has data")

// Import loads the squads, players, builds and games of a copy into an empty database, under their own IDs. Each record is
// read back and compared with the copy, and any difference cancels everything.
func Import(ctx context.Context, pool *pgxpool.Pool, b *Bundle) (Summary, error) {
	var out Summary
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if has, err := q.HasData(ctx); err != nil {
			return fmt.Errorf("look for data: %w", err)
		} else if has {
			return ErrNotEmpty
		}
		return (&importer{b: b, q: q, sum: &out, squadOf: map[pgtype.UUID]pgtype.UUID{}}).run(ctx)
	})
	if err != nil {
		return Summary{}, err
	}
	return out, nil
}

type importer struct {
	b       *Bundle
	q       *db.Queries
	sum     *Summary
	squadOf map[pgtype.UUID]pgtype.UUID // a squad of each player
}

func (m *importer) run(ctx context.Context) error {
	people, raw, err := list[players.Player](m.b, "/players?include_archived=true")
	if err != nil {
		return err
	}
	for i, p := range people {
		stored, err := players.Import(ctx, m.q, p)
		if err := same("player "+p.DisplayName, raw[i], stored, err); err != nil {
			return err
		}
	}
	m.sum.Players = len(people)

	all, _, err := list[squads.Squad](m.b, "/squads")
	if err != nil {
		return err
	}
	for _, s := range all {
		if err := m.squad(ctx, s); err != nil {
			return err
		}
	}
	m.sum.Squads = len(all)

	for _, p := range people {
		if err := m.builds(ctx, p); err != nil {
			return err
		}
	}
	for _, s := range all {
		if err := m.games(ctx, s.ID); err != nil {
			return err
		}
	}
	return nil
}

func (m *importer) squad(ctx context.Context, s squads.Squad) error {
	home := "/squads/" + s.ID.String()
	members, _, err := list[squads.Member](m.b, home+"/members")
	if err != nil {
		return err
	}
	for _, p := range members {
		if _, ok := m.squadOf[p.PlayerID]; !ok {
			m.squadOf[p.PlayerID] = s.ID
		}
	}
	report, ok := m.b.Reports[home+"/analytics/goals"]
	if !ok {
		return errors.New("the copy has no goals")
	}
	var found struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(report.Data, &found); err != nil {
		return fmt.Errorf("read goals: %w", err)
	}
	goals := []squads.ImportedGoal{}
	for _, item := range found.Items {
		var kind struct {
			Automatic bool `json:"automatic"`
		}
		if err := json.Unmarshal(item, &kind); err != nil {
			return fmt.Errorf("read goals: %w", err)
		}
		if kind.Automatic {
			continue // worked out from the games, and without an ID
		}
		var g squads.ImportedGoal
		if err := json.Unmarshal(item, &g); err != nil {
			return fmt.Errorf("read goals: %w", err)
		}
		goals = append(goals, g)
	}
	m.sum.Goals += len(goals)
	return squads.Import(ctx, m.q, squads.Imported{Squad: s, Members: members, Goals: goals})
}

func (m *importer) builds(ctx context.Context, p players.Player) error {
	all, raw, err := list[builds.Build](m.b, "/players/"+p.ID.String()+"/builds?include_archived=true")
	if err != nil {
		return err
	}
	for i, b := range all {
		if b.IngestionID.Valid {
			squad, ok := m.squadOf[p.ID]
			if !ok {
				return fmt.Errorf("build %s: its player is in no squad, so its import cannot be placed", b.Nickname)
			}
			if err := m.ingestion(ctx, b.IngestionID, squad, b.Edition, "build", b.CreatedAt); err != nil {
				return err
			}
		}
		stored, err := builds.Import(ctx, m.q, b)
		if err := same("build "+b.Nickname, raw[i], stored, err); err != nil {
			return err
		}
	}
	m.sum.Builds += len(all)
	return nil
}

func (m *importer) games(ctx context.Context, squad pgtype.UUID) error {
	home := "/squads/" + squad.String() + "/games"
	all, raw, err := list[games.Game](m.b, home)
	if err != nil {
		return err
	}
	for i, g := range all {
		name := "game " + g.ID.String()
		if g.SquadID != squad {
			return fmt.Errorf("%s is listed under another squad", name)
		}
		if err := m.ingestion(ctx, g.IngestionID, squad, g.Edition, "game", g.CreatedAt); err != nil {
			return err
		}
		stored, err := games.Import(ctx, m.q, g)
		if err := same(name, raw[i], stored, err, "upload_ids"); err != nil {
			return err
		}
		assignments, was, err := answer[matchups.Assignments](m.b, home+"/"+g.ID.String()+"/assignments")
		if err != nil {
			return err
		}
		now, err := matchups.Import(ctx, m.q, squad, g.ID, assignments)
		// The arrows are part of the screenshot's reading, which is not published.
		if err := same("matchups of "+name, was, now, err, "marked_opponent_id"); err != nil {
			return err
		}
		if g.VoidedAt != nil {
			m.sum.Voided++
		}
	}
	m.sum.Games += len(all)
	return nil
}

func (m *importer) ingestion(ctx context.Context, id, squad pgtype.UUID, edition, kind string, at time.Time) error {
	if err := m.q.ImportIngestion(ctx, db.ImportIngestionParams{ID: id, SquadID: squad, Edition: edition, Kind: kind, CreatedAt: at}); err != nil {
		return fmt.Errorf("import ingestion: %w", err)
	}
	return nil
}

// same says what differs between a published record and the stored one. Fields named in except are not compared.
func same(name string, published json.RawMessage, stored any, err error, except ...string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	text, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	var was, is any
	if err := errors.Join(json.Unmarshal(published, &was), json.Unmarshal(text, &is)); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if path := difference(was, is, "", except); path != "" {
		return fmt.Errorf("nothing was imported: %s would differ from the copy in %s", name, path)
	}
	return nil
}

// difference returns the path of the first value that is not the same, or nothing.
func difference(was, is any, path string, except []string) string {
	switch a := was.(type) {
	case map[string]any:
		b, ok := is.(map[string]any)
		if !ok {
			return path
		}
		for key := range b {
			if _, ok := a[key]; !ok {
				a[key] = nil // a field that is newer than the copy must be empty
			}
		}
	fields:
		for key := range a {
			for _, e := range except {
				if key == e {
					continue fields
				}
			}
			if d := difference(a[key], b[key], path+"."+key, except); d != "" {
				return d
			}
		}
		return ""
	case []any:
		b, ok := is.([]any)
		if !ok || len(a) != len(b) {
			return path
		}
		for i := range a {
			if d := difference(a[i], b[i], fmt.Sprintf("%s[%d]", path, i), except); d != "" {
				return d
			}
		}
		return ""
	case string:
		if b, ok := is.(string); ok {
			before, err1 := time.Parse(time.RFC3339Nano, a)
			after, err2 := time.Parse(time.RFC3339Nano, b)
			if a == b || err1 == nil && err2 == nil && before.Equal(after) {
				return ""
			}
		}
		return path
	}
	if !reflect.DeepEqual(was, is) {
		return path
	}
	return ""
}
