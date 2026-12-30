package published

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
)

func ptr[T any](v T) *T { return &v }

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// publish makes data through the services, as the app does, and returns what a published copy would hold.
func publish(t *testing.T, pool *pgxpool.Pool) (*Bundle, pgtype.UUID) {
	t.Helper()
	ctx, q := t.Context(), db.New(pool)
	squadService, gameService, matchupService := squads.NewService(pool), games.NewService(pool), matchups.NewService(pool)
	playerService, buildService := players.NewService(pool), builds.NewService(pool)
	squad := must[squads.Squad](t)(squadService.Create(ctx, "Ünit"))
	must[squads.Goal](t)(squadService.AddGoal(ctx, squad.ID, squads.GoalChanges{Metric: ptr("turnovers"), Direction: ptr("at_most"), Target: ptr(9.0)}))
	ingestion := func(kind string) (id pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(ctx, `INSERT INTO ingestions (squad_id, edition, kind, status) VALUES ($1, 'nba2k27', $2, 'confirmed') RETURNING id`,
			squad.ID, kind).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	var people []players.Player
	var own []builds.Build
	for i, position := range []string{"PG", "SG", "C"} {
		p := must[players.Player](t)(playerService.Create(ctx, players.NewPlayer{DisplayName: "P" + position, NewGamertag: players.NewGamertag{Gamertag: "Tag_" + position}}))
		must[squads.Member](t)(squadService.AddMember(ctx, squad.ID, p.ID))
		var in builds.NewBuild
		if err := json.Unmarshal([]byte(`{"edition": "nba2k27", "nickname": "Main", "position": "`+position+`", "overall": 90, "attributes": {"steal": 80}}`), &in); err != nil {
			t.Fatal(err)
		}
		var from pgtype.UUID
		if i == 0 {
			from = ingestion("build")
		}
		own = append(own, must[builds.Build](t)(builds.CreateFrom(ctx, q, p.ID, in, from)))
		people = append(people, p)
	}
	must[builds.Build](t)(buildService.Update(ctx, own[2].ID, builds.Changes{Archived: ptr(true)}))

	input := func(ours, theirs int16) games.Input {
		in := games.Input{OurScore: &ours, OpponentScore: &theirs, Result: ptr("win"),
			Quarters: games.Sides[[]*int16]{Ours: []*int16{ptr(int16(20)), nil}}}
		for i, position := range []string{"PG", "SG", "C"} {
			in.Participants = append(in.Participants,
				games.Participant{Side: "ours", Slot: int16(i + 1), Gamertag: ptr("Tag_" + position), PlayerID: people[i].ID, BuildID: own[i].ID,
					PositionPlayed: ptr(position), LeftEarly: ptr(games.GradedOut), Grade: ptr("A-"), Stats: games.StatLine{Pts: ptr(int16(10 + i)), Reb: ptr(int16(0))}},
				games.Participant{Side: "opponent", Slot: int16(i + 1), Gamertag: ptr("Them_" + position), PositionPlayed: ptr(position),
					Stats: games.StatLine{Pts: ptr(int16(5))}})
		}
		in.TeamStats.Ours = games.StatLine{Pts: &ours}
		return in
	}
	record := func(in games.Input) (g games.Game) {
		t.Helper()
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) {
			g, err = games.Create(ctx, db.New(tx), squad.ID, ingestion("game"), "nba2k27", in)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return g
	}
	voided := record(input(60, 50))
	must[games.Game](t)(gameService.Void(ctx, squad.ID, voided.ID, games.Reason{Reason: "Twice"}))
	game := record(input(60, 50)) // the same fingerprint as the voided one
	game = must[games.Game](t)(gameService.Correct(ctx, squad.ID, game.ID, games.Correction{Revision: &game.Revision, Reason: "Typo", Game: input(61, 50),
		AcknowledgedWarnings: []string{"participants:not_five_ours", "participants:not_five_opponent"}}))
	if _, err := pool.Exec(ctx, "UPDATE games SET played_at = '2026-12-20T05:36:01Z' WHERE id = $1", game.ID); err != nil {
		t.Fatal(err)
	}
	at := map[string]pgtype.UUID{}
	for _, p := range game.Participants {
		at[p.Side+*p.PositionPlayed] = p.ID
	}
	must[matchups.Assignments](t)(matchupService.Replace(ctx, squad.ID, game.ID, matchups.Update{GameRevision: &game.Revision, Entries: []matchups.Entry{
		{ParticipantID: at["oursPG"], Status: "confirmed", OpponentIDs: []pgtype.UUID{at["opponentSG"], at["opponentC"]}},
		{ParticipantID: at["oursSG"], Status: "unavailable"},
	}}))

	b := &Bundle{Answers: map[string]json.RawMessage{}}
	keep := func(path string, v any) { b.Answers[path] = must[[]byte](t)(json.Marshal(v)) }
	page := func(path string, n int, v any) { keep(path, map[string]any{"items": v, "total": n}) }
	home := "/squads/" + squad.ID.String()
	page("/squads", 1, []squads.Squad{squad})
	members, n, err := squadService.Members(ctx, squad.ID, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	page(home+"/members", int(n), members)
	page("/players?include_archived=true", 3, people)
	for _, p := range people {
		list, n, err := buildService.List(ctx, p.ID, true, 100, 0)
		if err != nil {
			t.Fatal(err)
		}
		page("/players/"+p.ID.String()+"/builds?include_archived=true", int(n), list)
	}
	all, n, err := gameService.List(ctx, squad.ID, games.Filter{IncludeVoided: true}, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	page(home+"/games", int(n), all)
	for _, g := range all {
		keep(home+"/games/"+g.ID.String()+"/assignments", must[matchups.Assignments](t)(matchupService.Get(ctx, squad.ID, g.ID)))
	}
	goals := must[[]db.SquadGoal](t)(q.ListActiveGoals(ctx, squad.ID))
	data := must[[]byte](t)(json.Marshal(map[string]any{"items": []analytics.GoalResult{
		{Goal: analytics.Goal{ID: goals[0].ID.String(), Metric: "turnovers", Direction: "at_most", Target: 9}},
		{Goal: analytics.Goal{Metric: "assists", Direction: "at_least", Target: 20}, Automatic: true},
	}}))
	if err := json.Unmarshal([]byte(`{"`+home+`/analytics/goals": {"data": `+string(data)+`}}`), &b.Reports); err != nil {
		t.Fatal(err)
	}
	return b, squad.ID
}

// rows returns the source tables as text, without the IDs and times that the copy does not hold.
func rows(ctx context.Context, t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var out strings.Builder
	for _, sql := range []string{
		"SELECT to_jsonb(x) FROM squads x", "SELECT to_jsonb(x) FROM players x ORDER BY id", "SELECT to_jsonb(x) FROM builds x ORDER BY id",
		"SELECT to_jsonb(x) FROM build_attributes x ORDER BY build_id, key", "SELECT to_jsonb(x) FROM games x ORDER BY id",
		"SELECT to_jsonb(x) FROM game_participants x ORDER BY id", "SELECT to_jsonb(x) FROM player_game_stats x ORDER BY participant_id",
		"SELECT to_jsonb(x) FROM game_team_stats x ORDER BY game_id, side", "SELECT to_jsonb(x) - 'id' FROM player_gamertags x ORDER BY gamertag",
		"SELECT to_jsonb(x) - 'id' FROM squad_memberships x ORDER BY player_id", "SELECT to_jsonb(x) - 'created_at' - 'updated_at' FROM squad_goals x",
		"SELECT to_jsonb(x) - 'id' - 'created_at' FROM defensive_assignments x ORDER BY defender_participant_id, opponent_participant_id",
		"SELECT to_jsonb(x) - 'created_at' - 'updated_at' FROM ingestions x ORDER BY id",
	} {
		found, err := pool.Query(ctx, strings.Replace(sql, "to_jsonb(x)", "to_jsonb(x) - 'data_revision'", 1))
		if err != nil {
			t.Fatal(err)
		}
		lines, err := pgx.CollectRows(found, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		out.WriteString(sql + "\n" + strings.Join(lines, "\n") + "\n")
	}
	return out.String()
}

func TestImport(t *testing.T) {
	t.Parallel()
	ctx, first, second := t.Context(), dbtest.New(t), dbtest.New(t)
	b, squad := publish(t, first)

	// A value that the import would lose, and an answer that is missing, stop everything.
	home := "/squads/" + squad.String() + "/games"
	spoiled := maps.Clone(b.Answers)
	spoiled[home] = json.RawMessage(strings.Replace(string(spoiled[home]), `"ended_early"`, `"overtime":true,"ended_early"`, 1))
	if _, err := Import(ctx, second, &Bundle{Answers: spoiled, Reports: b.Reports}); err == nil || !strings.Contains(err.Error(), "overtime") {
		t.Errorf("a lost value: %v", err)
	}
	delete(spoiled, home)
	if _, err := Import(ctx, second, &Bundle{Answers: spoiled, Reports: b.Reports}); err == nil {
		t.Error("a copy without games was imported")
	}
	if has, err := db.New(second).HasData(ctx); err != nil || has {
		t.Fatalf("a failed import left data: %v, %v", has, err)
	}

	sum, err := Import(ctx, second, b)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Summary{Squads: 1, Players: 3, Builds: 3, Games: 2, Voided: 1, Goals: 1}); sum != want {
		t.Errorf("got %+v, want %+v", sum, want)
	}
	before, after := strings.Split(rows(ctx, t, first), "\n"), strings.Split(rows(ctx, t, second), "\n")
	for i := range min(len(before), len(after)) {
		if before[i] != after[i] {
			t.Errorf("row %d\n was %s\n is  %s", i, before[i], after[i])
		}
	}
	if len(before) != len(after) {
		t.Errorf("%d rows became %d", len(before), len(after))
	}
	if problems, _, err := lineups.Check(ctx, second, false); err != nil || len(problems) > 0 {
		t.Errorf("lineups: %v, %v", problems, err)
	}
	if _, err := Import(ctx, second, b); !errors.Is(err, ErrNotEmpty) {
		t.Errorf("a second import: %v", err)
	}
}
