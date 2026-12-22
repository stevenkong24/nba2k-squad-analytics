package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
)

func TestVerify(t *testing.T) {
	t.Parallel()
	pool, dir := dbtest.New(t), t.TempDir()
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	id := func(sql string, args ...any) (out pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	image := []byte("pixels")
	hash := sha256.Sum256(image)
	file := filepath.Join(dir, hex.EncodeToString(hash[:]))
	squad := id("INSERT INTO squads (name) VALUES ('A')")
	exec("INSERT INTO uploads (squad_id, sha256, mime_type, byte_size) VALUES ($1, $2, 'image/png', 6)", squad, filepath.Base(file))
	ingestion := id("INSERT INTO ingestions (squad_id, edition, kind, status) VALUES ($1, 'nba2k27', 'game', 'confirmed')", squad)
	game := id(`INSERT INTO games (squad_id, ingestion_id, edition, our_score, opponent_score, result, fingerprint)
		VALUES ($1, $2, 'nba2k27', 60, 50, 'win', 'x')`, squad, ingestion)
	var players []pgtype.UUID
	for i, position := range []string{"PG", "SG", "C"} {
		player := id("INSERT INTO players (display_name) VALUES ('P')")
		build := id("INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k27', 'Main', $2)", player, position)
		row := id(`INSERT INTO game_participants (game_id, side, slot, player_id, build_id, position_played)
			VALUES ($1, 'ours', $2, $3, $4, $5)`, game, i+1, player, build, position)
		exec("INSERT INTO player_game_stats (participant_id) VALUES ($1)", row)
		players = append(players, player)
	}
	if _, err := lineups.Rebuild(ctx, pool); err != nil {
		t.Fatal(err)
	}
	restoreFile := func() {
		if err := os.WriteFile(file, image, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	restoreFile()
	// One snapshot of every kind.
	service := reports.NewService(pool)
	player := players[0].String()
	order := reports.Order{Limit: 25}
	var lineup string
	if err := pool.QueryRow(ctx, "SELECT id::text FROM lineups WHERE size = 3").Scan(&lineup); err != nil {
		t.Fatal(err)
	}
	for i, err := range []error{
		second(service.Overview(ctx, squad, reports.Scope{})), second(service.Person(ctx, squad, "player", player, reports.Scope{})),
		second(service.Teammates(ctx, squad, "player", player, "build", reports.Scope{})), second(service.People(ctx, squad, "player", order, reports.Scope{})),
		second(service.People(ctx, squad, "build", order, reports.Scope{})), second(service.Lineup(ctx, squad, lineup, reports.Scope{})),
		second(service.Lineups(ctx, squad, reports.LineupSearch{Size: 2, Group: "build"}, order, reports.Scope{})),
		second(service.Matchups(ctx, squad, reports.MatchupSearch{ConfirmedOnly: true}, reports.Scope{})),
		second(service.Lines(ctx, squad, reports.Scope{})), second(service.Games(ctx, squad, "player", player, reports.Scope{})),
		second(service.Ratings(ctx, squad, reports.Scope{})), second(service.Quarters(ctx, squad, reports.Scope{})),
		second(service.Outcomes(ctx, squad, reports.Scope{})), second(service.Consistency(ctx, squad, reports.Scope{})),
		second(service.Careers(ctx, squad, reports.Scope{})),
		second(service.Balance(ctx, squad, reports.Scope{})),
		second(service.SessionOrder(ctx, squad, reports.Scope{})),
		second(service.Closeness(ctx, squad, reports.Scope{})),
		second(service.Sessions(ctx, squad, reports.Scope{})),
	} {
		if err != nil {
			t.Fatalf("report %d: %v", i, err)
		}
	}

	verified := func() (out string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT concat((SELECT string_agg(g::text, '') FROM games g), (SELECT string_agg(p::text, '' ORDER BY p.id) FROM game_participants p),
			(SELECT string_agg(u::text, '') FROM uploads u), (SELECT count(*) FROM audit_log), (SELECT data_revision FROM squads))`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := verified()
	check := func(repair bool) (string, error) {
		var out strings.Builder
		err := verify(ctx, pool, dir, repair, &out)
		return out.String(), err
	}
	if out, err := check(false); err != nil || !strings.Contains(out, "19 current snapshots checked, 0 problems") {
		t.Fatalf("a sound database: %v\n%s", err, out)
	}

	// In any order. Repairing a lineup gives it a new ID, so look it up each time.
	for name, damage := range map[string]func(){
		"game": func() { exec("DELETE FROM lineup_games WHERE lineup_id = (SELECT id FROM lineups WHERE size = 3)") },
		"lineup": func() {
			exec("UPDATE lineup_members SET position_played = 'PF' WHERE lineup_id = (SELECT id FROM lineups WHERE size = 3) AND player_id = $1", player)
		},
		"snapshot": func() {
			exec(`UPDATE analytics_snapshots SET payload = jsonb_set(payload, '{record,wins}', '9') WHERE subject_type = 'overview'`)
		},
		"screenshot": func() { _ = os.WriteFile(file, []byte("pixelz"), 0o600) },
	} {
		damage()
		for range 2 { // looking changes nothing
			out, err := check(false)
			if err == nil || !strings.Contains(out, "  "+name+" ") || strings.Contains(out, "repaired") {
				t.Errorf("%s: %v\n%s", name, err, out)
			}
		}
		out, err := check(true)
		if name == "screenshot" {
			if err == nil {
				t.Errorf("a changed screenshot was called repaired: %s", out)
			}
			restoreFile()
		} else if err != nil || !strings.Contains(out, "(repaired)") {
			t.Errorf("repairing the %s: %v\n%s", name, err, out)
		}
		if out, err := check(false); err != nil {
			t.Errorf("after the %s: %v\n%s", name, err, out)
		}
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if out, err := check(false); err == nil || !strings.Contains(out, "missing") {
		t.Errorf("a missing file: %v\n%s", err, out)
	}
	if verified() != before {
		t.Error("checking or repairing changed verified data")
	}
	if err := run(ctx, []string{"verify", "--fix"}); err == nil || !strings.HasPrefix(fmt.Sprint(err), "usage") {
		t.Errorf("an unknown option gave %v", err)
	}
}

func second(_ reports.Report, err error) error { return err }
