package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/discord"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/ingestion"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

// client calls the API on its own database.
type client struct {
	t       *testing.T
	pool    *pgxpool.Pool
	uploads *uploads.Store
	handler http.Handler
	api     func(*httptest.ResponseRecorder, string, string, string)
}

func newClient(t *testing.T) client {
	t.Helper()
	pool := dbtest.New(t)
	store := uploads.NewStore(pool, t.TempDir())
	stats := reports.NewService(pool)
	recaps, err := discord.NewService(stats, "")
	if err != nil {
		t.Fatal(err)
	}
	api := New(Services{Ping: pool.Ping, Players: players.NewService(pool), Squads: squads.NewService(pool), Builds: builds.NewService(pool), Uploads: store,
		Ingestions: ingestion.NewService(pool, store), Games: games.NewService(pool), Matchups: matchups.NewService(pool), Reports: stats, Discord: recaps})
	return client{t, pool, store, api, func(rec *httptest.ResponseRecorder, method, path, body string) {
		api.ServeHTTP(rec, httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body)))
	}}
}

// do sends a request, requires the status and returns the decoded body.
func (c client) do(method, path, body string, status int) map[string]any {
	c.t.Helper()
	rec := httptest.NewRecorder()
	c.api(rec, method, path, body)
	if rec.Code != status {
		c.t.Fatalf("%s %s %s: want %d, got %d %s", method, path, body, status, rec.Code, rec.Body)
	}
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			c.t.Fatalf("%v: %s", err, rec.Body)
		}
	}
	return out
}

func (c client) count(sql string, args ...any) (n int) {
	c.t.Helper()
	if err := c.pool.QueryRow(c.t.Context(), sql, args...).Scan(&n); err != nil {
		c.t.Fatal(err)
	}
	return n
}

// fields lists the field names in a problem response.
func fields(p map[string]any) string {
	var names []string
	for _, e := range p["errors"].([]any) {
		names = append(names, e.(map[string]any)["field"].(string))
	}
	return strings.Join(names, ",")
}

func TestPlayers(t *testing.T) {
	t.Parallel()
	c := newClient(t)

	created := c.do("POST", "/players", `{"display_name":" One ","bio":"Guard","gamertag":" Tag_One "}`, 201)
	id := created["id"].(string)
	tag := created["gamertags"].([]any)[0].(map[string]any)
	if created["display_name"] != "One" || tag["gamertag"] != "Tag_One" || tag["is_current"] != true {
		t.Errorf("created %v", created)
	}

	if got := fields(c.do("POST", "/players", `{"display_name":"No Tag"}`, 422)); got != "gamertag" {
		t.Errorf("missing gamertag reported as %q", got)
	}
	if got := fields(c.do("POST", "/players", `{"display_name":" ","gamertag":"ai player"}`, 422)); got != "display_name,gamertag" {
		t.Errorf("blank name and AI label reported as %q", got)
	}

	taken := c.do("POST", "/players", `{"display_name":"Thief","gamertag":"TAG_ONE"}`, 409)
	if taken["type"] != "gamertag_taken" || fields(taken) != "gamertag" {
		t.Errorf("got %v", taken)
	}
	if n := c.count("SELECT count(*) FROM players"); n != 1 {
		t.Errorf("a failed gamertag left %d players", n)
	}

	edited := c.do("PATCH", "/players/"+id, `{"display_name":"Uno","bio":""}`, 200)
	if edited["display_name"] != "Uno" || edited["bio"] != nil {
		t.Errorf("edited %v", edited)
	}
	c.do("PATCH", "/players/"+id, `{"display_name":""}`, 422)

	c.do("PATCH", "/players/"+id, `{"archived":true}`, 200)
	if got := c.do("GET", "/players", "", 200); got["total"] != 0.0 || len(got["items"].([]any)) != 0 {
		t.Errorf("archived player is listed: %v", got)
	}
	if got := c.do("GET", "/players?include_archived=true", "", 200); got["total"] != 1.0 {
		t.Errorf("archived player cannot be found: %v", got)
	}
	if got := c.do("PATCH", "/players/"+id, `{"archived":false}`, 200); got["archived_at"] != nil || got["display_name"] != "Uno" {
		t.Errorf("restored %v", got)
	}

	c.do("DELETE", "/players/"+id, "", 404)
	c.do("GET", "/players/not-an-id", "", 404)
	c.do("GET", "/players/00000000-0000-0000-0000-000000000000", "", 404)
	c.do("GET", "/players?include_archived=maybe", "", 422)
	if n := c.count("SELECT count(*) FROM audit_log WHERE entity_type = 'player' AND entity_id = $1", id); n != 4 {
		t.Errorf("want 4 audit entries, got %d", n)
	}
}

func TestGamertagHistory(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	register := func(name, tag string) string {
		return c.do("POST", "/players", `{"display_name":"`+name+`","gamertag":"`+tag+`"}`, 201)["id"].(string)
	}
	one, two := register("One", "First"), register("Two", "Other")
	set := func(id, tag string, status int) map[string]any {
		t.Helper()
		return c.do("POST", "/players/"+id+"/gamertags", `{"gamertag":"`+tag+`"}`, status)
	}
	tags := func(p map[string]any) string {
		var out []string
		for _, g := range p["gamertags"].([]any) {
			g := g.(map[string]any)
			mark := ""
			if g["is_current"].(bool) {
				mark = "*"
			}
			out = append(out, g["gamertag"].(string)+mark)
		}
		return strings.Join(out, " ")
	}

	for _, step := range []struct{ tag, want string }{
		{" Second ", "Second* First"},
		{"FIRST", "FIRST* Second"},
		{"FIRST", "FIRST* Second"},
	} {
		if got := tags(set(one, step.tag, 200)); got != step.want {
			t.Errorf("after %q: got %s, want %s", step.tag, got, step.want)
		}
	}

	for _, tag := range []string{"first", "SECOND"} { // held now, held formerly
		if p := set(two, tag, 409); p["type"] != "gamertag_taken" {
			t.Errorf("%s: got %v", tag, p)
		}
	}
	if got := tags(c.do("GET", "/players/"+two, "", 200)); got != "Other*" {
		t.Errorf("a refused rename changed the player: %s", got)
	}
	for _, tag := range []string{"first", "second"} {
		if n := c.count("SELECT count(*) FROM player_gamertags WHERE gamertag_key = $1 AND player_id = $2", tag, one); n != 1 {
			t.Errorf("%s does not resolve to the player", tag)
		}
	}
	set(one, "", 422)
	set("00000000-0000-0000-0000-000000000000", "Fine", 404)

	// Two players ask for the same new gamertag at once.
	codes := make(chan int, 2)
	for _, id := range []string{one, two} {
		go func() {
			rec := httptest.NewRecorder()
			c.api(rec, "POST", "/players/"+id+"/gamertags", `{"gamertag":"Contested"}`)
			codes <- rec.Code
		}()
	}
	if a, b := <-codes, <-codes; a+b != 200+409 {
		t.Errorf("simultaneous requests got %d and %d", a, b)
	}
	if n := c.count("SELECT count(*) FROM player_gamertags WHERE gamertag_key = 'contested'"); n != 1 {
		t.Errorf("contested gamertag stored %d times", n)
	}
}
