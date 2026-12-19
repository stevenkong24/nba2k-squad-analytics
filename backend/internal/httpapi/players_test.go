package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
)

// client calls the API on its own database.
type client struct {
	t    *testing.T
	pool *pgxpool.Pool
	api  func(*httptest.ResponseRecorder, string, string, string)
}

func newClient(t *testing.T) client {
	t.Helper()
	pool := dbtest.New(t)
	api := New(Services{Ping: pool.Ping, Players: players.NewService(pool)})
	return client{t, pool, func(rec *httptest.ResponseRecorder, method, path, body string) {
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

	created := c.do("POST", "/players", `{"display_name":" One ","bio":"Guard","platform":"xbox","gamertag":" Tag_One "}`, 201)
	id := created["id"].(string)
	tag := created["gamertags"].([]any)[0].(map[string]any)
	if created["display_name"] != "One" || tag["gamertag"] != "Tag_One" || tag["is_current"] != true {
		t.Errorf("created %v", created)
	}

	if got := fields(c.do("POST", "/players", `{"display_name":"No Tag"}`, 422)); got != "platform,gamertag" {
		t.Errorf("missing gamertag reported as %q", got)
	}
	if got := fields(c.do("POST", "/players", `{"display_name":" ","platform":"xbox","gamertag":"ai player"}`, 422)); got != "display_name,gamertag" {
		t.Errorf("blank name and AI label reported as %q", got)
	}

	taken := c.do("POST", "/players", `{"display_name":"Thief","platform":"xbox","gamertag":"TAG_ONE"}`, 409)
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
