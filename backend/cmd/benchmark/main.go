// Command benchmark fills a throwaway database with invented games and measures how long the slowest reads take.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/httpapi"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/scratchdb"
)

const (
	edition       = "nba2k27"
	members       = 5 // one more than plays, so lineups differ
	buildsOf      = 4
	currentLimit  = 300 * time.Millisecond
	computedLimit = 2 * time.Second
)

var positions = []string{"PG", "SG", "SF", "PF", "C"}

func main() {
	count := flag.Int("games", 5000, "games to invent")
	runs := flag.Int("runs", 20, "requests for each measurement")
	keep := flag.Bool("keep", false, "use the database of an earlier run if there is one, and leave it there")
	flag.Parse()
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := run(context.Background(), *count, *runs, *keep); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err) // log now writes to the silent slog
		os.Exit(1)
	}
}

func run(ctx context.Context, count, runs int, keep bool) (err error) {
	server := os.Getenv("TEST_DATABASE_URL")
	cfg, err := pgxpool.ParseConfig(server)
	if err != nil {
		return err
	}
	cfg.ConnConfig.Database = scratchdb.Benchmark
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	if !keep || pool.QueryRow(ctx, "SELECT FROM games LIMIT 1").Scan() != nil {
		if err := scratchdb.Recreate(ctx, server, scratchdb.Benchmark); err != nil {
			return err
		}
		pool.Reset() // its connections ended with the old database
		start := time.Now()
		if err := generate(ctx, pool, count); err != nil {
			return err
		}
		fmt.Printf("%d games invented in %.0f s\n", count, time.Since(start).Seconds())
	}
	if !keep {
		defer func() {
			if dropped := scratchdb.Drop(ctx, server, scratchdb.Benchmark); err == nil {
				err = dropped
			}
		}()
	}
	return measure(ctx, pool, runs)
}

// generate invents a squad and its games, which are stored in the same way as confirmed ones.
func generate(ctx context.Context, pool *pgxpool.Pool, count int) error {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // the same games every time
	var squad pgtype.UUID
	if err := pool.QueryRow(ctx, "INSERT INTO squads (name) VALUES ('Benchmark') RETURNING id").Scan(&squad); err != nil {
		return err
	}
	type person struct {
		id     pgtype.UUID
		builds []pgtype.UUID
	}
	people := make([]person, members)
	for i := range people {
		if err := pool.QueryRow(ctx, "INSERT INTO players (display_name) VALUES ($1) RETURNING id", fmt.Sprintf("Player %d", i+1)).Scan(&people[i].id); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, "INSERT INTO squad_memberships (squad_id, player_id) VALUES ($1, $2)", squad, people[i].id); err != nil {
			return err
		}
		for b := range buildsOf {
			var id pgtype.UUID
			if err := pool.QueryRow(ctx, "INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, $2, $3, $4) RETURNING id",
				people[i].id, edition, fmt.Sprintf("Build %d", b+1), positions[(i+b)%len(positions)]).Scan(&id); err != nil {
				return err
			}
			people[i].builds = append(people[i].builds, id)
		}
	}
	number := func(most int) *int16 { n := int16(random.IntN(most + 1)); return &n } //nolint:gosec // small
	line := func() games.StatLine {
		made, threes, free := number(9), number(3), number(4)
		*threes = min(*threes, *made)
		missed, missedLong := *number(8), *number(4)
		shots, long, frees := *made+missed, *threes+min(missed, missedLong), *free+*number(2)
		points := 2**made + *threes + *free
		return games.StatLine{Pts: &points, Reb: number(12), Ast: number(10), Stl: number(4), Blk: number(3), Pf: number(5), Tov: number(5),
			Fgm: made, Fga: &shots, Tpm: threes, Tpa: &long, Ftm: free, Fta: &frees}
	}
	for done := 0; done < count; {
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			for range min(100, count-done) {
				ours, theirs := int16(40+random.IntN(45)), int16(40+random.IntN(45)) //nolint:gosec // small
				if ours == theirs {
					ours++
				}
				in := games.Input{OurScore: &ours, OpponentScore: &theirs}
				result := games.Loss
				if ours > theirs {
					result = games.Win
				}
				in.Result = &result
				team, places := random.Perm(members)[:4], random.Perm(len(positions))
				if random.IntN(3) > 0 { // a usual lineup most of the time
					team, places = []int{0, 1, 2, 3}, []int{0, 1, 2, 3, 4}
				}
				for i := range positions {
					tag := fmt.Sprintf("Tag %d", i)
					p := games.Participant{Side: games.Ours, Slot: int16(i + 1), Gamertag: &tag, IsAI: i == 4, PositionPlayed: &positions[places[i]], Stats: line()} //nolint:gosec // small
					if i < 4 {
						who := people[team[i]]
						p.PlayerID, p.BuildID = who.id, who.builds[min(random.IntN(buildsOf), random.IntN(buildsOf))]
					}
					in.Participants = append(in.Participants, p)
				}
				for i := range positions {
					tag := fmt.Sprintf("Rival %d", random.IntN(10000))
					in.Participants = append(in.Participants, games.Participant{Side: games.Opponent, Slot: int16(i + 1), Gamertag: &tag, PositionPlayed: &positions[i], Stats: line()}) //nolint:gosec // small
				}
				var ingestion pgtype.UUID
				if err := tx.QueryRow(ctx, "INSERT INTO ingestions (squad_id, edition, kind, status) VALUES ($1, $2, 'game', 'confirmed') RETURNING id", squad, edition).Scan(&ingestion); err != nil {
					return err
				}
				if _, err := games.Create(ctx, db.New(tx), squad, ingestion, edition, in); err != nil {
					return err
				}
				done++
			}
			return nil
		}); err != nil {
			return err
		}
	}
	// The order of games is their time of entry, which is the same for a whole transaction.
	_, err := pool.Exec(ctx, `UPDATE games g SET created_at = now() - n * interval '2 hours'
		FROM (SELECT id, row_number() OVER (ORDER BY id DESC) AS n FROM games) x WHERE x.id = g.id`)
	if err == nil {
		_, err = pool.Exec(ctx, "VACUUM ANALYZE")
	}
	return err
}

// measure asks for each page's data, first after a change and then again with the stored result.
func measure(ctx context.Context, pool *pgxpool.Pool, runs int) error {
	api := httpapi.New(httpapi.Services{Games: games.NewService(pool), Reports: reports.NewService(pool)})
	var squad, player, build, lineup, choice string
	if err := pool.QueryRow(ctx, `SELECT s.id::text, m.player_id::text, m.build_id::text, m.lineup_id::text,
			(SELECT json_agg(json_build_object('player_id', player_id)) FROM (SELECT player_id FROM squad_memberships ORDER BY player_id LIMIT 4) x)::text
		FROM squads s, (SELECT lineup_id FROM lineup_games JOIN lineups l ON l.id = lineup_id WHERE size = 4 GROUP BY 1 ORDER BY count(*) DESC LIMIT 1) most
			JOIN lineup_members m USING (lineup_id) LIMIT 1`).Scan(&squad, &player, &build, &lineup, &choice); err != nil {
		return err
	}
	slow := 0
	fmt.Printf("%-34s %12s %12s   (95th percentile of %d)\n", "", "after change", "unchanged", runs)
	for _, c := range []struct {
		name, method, path, body string
		computed                 bool // never stored, so the first target always applies
	}{
		{"Games, first page", "GET", "/games?limit=25", "", false},
		{"Games, last page", "GET", "/games?limit=25&offset=4900", "", false},
		{"Games of one build and position", "GET", "/games?build_id=" + build + "&position=PG", "", false},
		{"Overview", "GET", "/analytics/overview", "", false},
		{"Players", "GET", "/analytics/players", "", false},
		{"One player", "GET", "/analytics/players/" + player, "", false},
		{"Trend of one player", "GET", "/analytics/trends?subject=player&metric=points&id=" + player, "", true},
		{"Lineups of four", "GET", "/analytics/lineups?size=4&limit=25", "", false},
		{"Lineups of two", "GET", "/analytics/lineups?size=2&limit=25", "", false},
		{"Lineups with one player", "GET", "/analytics/lineups?size=4&limit=25&player_id=" + player, "", true},
		{"One lineup", "GET", "/analytics/lineups/" + lineup, "", false},
		{"Matchups", "GET", "/analytics/matchups", "", false},
		{"Optimiser, every possibility", "POST", "/optimiser/recommend", `{"members":` + choice + `}`, true},
	} {
		ask := func() (time.Duration, error) {
			request := httptest.NewRequestWithContext(ctx, c.method, "/api/v1/squads/"+squad+c.path, strings.NewReader(c.body))
			answer := httptest.NewRecorder()
			start := time.Now()
			api.ServeHTTP(answer, request)
			took := time.Since(start)
			if answer.Code != http.StatusOK {
				return 0, fmt.Errorf("%s: %d %s", c.name, answer.Code, answer.Body)
			}
			return took, nil
		}
		var after, again []time.Duration
		for range runs {
			if _, err := pool.Exec(ctx, "UPDATE squads SET data_revision = data_revision + 1"); err != nil {
				return err
			}
			for _, list := range []*[]time.Duration{&after, &again} {
				took, err := ask()
				if err != nil {
					return err
				}
				*list = append(*list, took)
			}
		}
		x, y := p95(after), p95(again)
		mark := ""
		if c.computed {
			mark = "  never stored"
		}
		if x > computedLimit || !c.computed && y > currentLimit {
			mark += "  too slow"
			slow++
		}
		fmt.Printf("%-34s %9d ms %9d ms%s\n", c.name, x.Milliseconds(), y.Milliseconds(), mark)
	}
	if slow > 0 {
		return fmt.Errorf("%d reads miss the target of %v after a change or %v unchanged", slow, computedLimit, currentLimit)
	}
	return nil
}

func p95(all []time.Duration) time.Duration {
	slices.Sort(all)
	return all[(len(all)*95+99)/100-1]
}
