package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// second is another squad that shares the first player, with that player's build, and has three more players.
func (c court) second() court {
	c.t.Helper()
	b := court{client: c.client, players: []string{c.players[0]}, builds: []string{c.builds[0]}}
	b.squad = c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	b.path = "/squads/" + b.squad + "/games"
	for i, position := range []string{"SG", "SF", "PF"} {
		player := c.do("POST", "/players", fmt.Sprintf(`{"display_name":"Q%d","gamertag":"Other_%d"}`, i, i), 201)["id"].(string)
		b.players, b.builds = append(b.players, player), append(b.builds, c.build(player, "Other", position))
	}
	for _, player := range b.players {
		c.do("POST", "/squads/"+b.squad+"/members", `{"player_id":"`+player+`"}`, 201)
	}
	return b
}

func (c court) one(sql string, args ...any) (out string) {
	c.t.Helper()
	if err := c.pool.QueryRow(c.t.Context(), sql, args...).Scan(&out); err != nil {
		c.t.Fatal(err)
	}
	return out
}

// reportPaths are the reports that a squad can ask for, with every kind of answer.
func (c court) reportPaths() []string {
	lineup := c.one("SELECT id::text FROM lineups WHERE squad_id = $1 AND size = 4 ORDER BY id LIMIT 1", c.squad)
	player, build := c.players[0], c.builds[0]
	return []string{
		"/overview", "/players", "/builds", "/players/" + player, "/builds/" + build, "/players/" + player + "/teammates",
		"/builds/" + build + "/teammates", "/compare?type=player&ids=" + c.players[0] + "," + c.players[1],
		"/trends?subject=player&id=" + player + "&metric=points", "/lineups", "/lineups?size=2&group=players",
		"/combinations?size=2&by=build", "/lineups/" + lineup, "/matchups", "/goals", "/quarters", "/outcomes", "/consistency", "/awards", "/careers", "/balance", "/session_order", "/closeness", "/sessions", "/wrapped",
	}
}

// TestSquadIsolation asks for everything of one squad through another. A new endpoint fails it until it has a case.
func TestSquadIsolation(t *testing.T) {
	t.Parallel()
	a := newCourt(t)
	b := a.second()
	a.record(a.input(60, 50))
	game := b.record(b.input(70, 50))
	ingestion := a.one("SELECT ingestion_id::text FROM games WHERE id = $1", game)
	upload := a.one("SELECT upload_id::text FROM ingestion_uploads WHERE ingestion_id = $1", ingestion)
	lineup := a.one("SELECT id::text FROM lineups WHERE squad_id = $1 AND size = 4", b.squad)
	player, build := b.players[1], b.builds[1]
	goal := b.do("POST", "/squads/"+b.squad+"/goals", `{"metric":"turnovers","direction":"at_most","target":9}`, 201)["id"].(string)

	members := func(c court, build, position string) string {
		var out []string
		for i := range c.players {
			out = append(out, fmt.Sprintf(`{"player_id":%q,%s,%s}`, c.players[i], fmt.Sprintf(build, c.builds[i]), fmt.Sprintf(position, []string{"PG", "SG", "SF", "PF"}[i])))
		}
		return `{"members":[` + strings.Join(out, ",") + `]}`
	}
	evaluate, recommend := `"build_id":%q`, `"build_ids":[%q]`
	position, positions := `"position":%q`, `"positions":[%q]`
	void := `{"reason":"x"}`

	// A path names a resource of squad B. Without one, the answer may only hold data of squad A.
	cases := map[string]struct {
		path, body string
		status     int
	}{
		"GET /squads/{squad_id}":                        {"", "", 200},
		"PATCH /squads/{squad_id}":                      {"", `{"name":"One"}`, 200},
		"GET /squads/{squad_id}/members":                {"/members", "", 200},
		"POST /squads/{squad_id}/members":               {"/members", `{"player_id":"` + a.players[0] + `"}`, 409}, // players are shared on purpose
		"DELETE /squads/{squad_id}/members/{player_id}": {"/members/" + player, "", 404},
		"POST /squads/{squad_id}/goals":                 {"/goals", `{"metric":"steals","direction":"at_least","target":5}`, 201},
		"PATCH /squads/{squad_id}/goals/{id}":           {"/goals/" + goal, `{"archived":true}`, 404},
		"GET /squads/{squad_id}/uploads/{id}/image":     {"/uploads/" + upload + "/image", "", 404},

		"GET /squads/{squad_id}/ingestions":                   {"/ingestions", "", 200},
		"POST /squads/{squad_id}/ingestions":                  {"/ingestions", "", 0}, // only creates
		"GET /squads/{squad_id}/ingestions/{id}":              {"/ingestions/" + ingestion, "", 404},
		"PUT /squads/{squad_id}/ingestions/{id}/draft":        {"/ingestions/" + ingestion + "/draft", `{"revision":0,"draft":{}}`, 404},
		"POST /squads/{squad_id}/ingestions/{id}/confirm":     {"/ingestions/" + ingestion + "/confirm", `{"revision":0}`, 404},
		"POST /squads/{squad_id}/ingestions/{id}/extractions": {"/ingestions/" + ingestion + "/extractions", `{}`, 404},
		"POST /squads/{squad_id}/ingestions/{id}/discard":     {"/ingestions/" + ingestion + "/discard", "", 404},

		"GET /squads/{squad_id}/games":                  {"/games", "", 200},
		"GET /squads/{squad_id}/games/{id}":             {"/games/" + game, "", 404},
		"PUT /squads/{squad_id}/games/{id}":             {"/games/" + game, a.correction(1, "x", a.input(1, 2)), 404},
		"POST /squads/{squad_id}/games/{id}/void":       {"/games/" + game + "/void", void, 404},
		"POST /squads/{squad_id}/games/{id}/restore":    {"/games/" + game + "/restore", void, 404},
		"GET /squads/{squad_id}/games/{id}/history":     {"/games/" + game + "/history", "", 404},
		"GET /squads/{squad_id}/games/{id}/assignments": {"/games/" + game + "/assignments", "", 404},
		"PUT /squads/{squad_id}/games/{id}/assignments": {"/games/" + game + "/assignments", `{"game_revision":1,"entries":[]}`, 404},

		"GET /squads/{squad_id}/analytics/overview":               {"/analytics/overview", "", 200},
		"GET /squads/{squad_id}/analytics/players":                {"/analytics/players", "", 200},
		"GET /squads/{squad_id}/analytics/builds":                 {"/analytics/builds", "", 200},
		"GET /squads/{squad_id}/analytics/players/{id}":           {"/analytics/players/" + player, "", 404},
		"GET /squads/{squad_id}/analytics/builds/{id}":            {"/analytics/builds/" + build, "", 404},
		"GET /squads/{squad_id}/analytics/players/{id}/games":     {"/analytics/players/" + player + "/games", "", 404},
		"GET /squads/{squad_id}/analytics/builds/{id}/games":      {"/analytics/builds/" + build + "/games", "", 404},
		"GET /squads/{squad_id}/analytics/players/{id}/teammates": {"/analytics/players/" + player + "/teammates", "", 404},
		"GET /squads/{squad_id}/analytics/builds/{id}/teammates":  {"/analytics/builds/" + build + "/teammates", "", 404},
		"GET /squads/{squad_id}/analytics/lines":                  {"/analytics/lines", "", 200},
		"GET /squads/{squad_id}/analytics/sessions":               {"/analytics/sessions", "", 200},
		"GET /squads/{squad_id}/analytics/sessions/{id}":          {"/analytics/sessions/" + game, "", 404},
		"GET /squads/{squad_id}/analytics/sessions/{id}/recap":    {"/analytics/sessions/" + game + "/recap", "", 404},
		"POST /squads/{squad_id}/analytics/sessions/{id}/recap":   {"/analytics/sessions/" + game + "/recap", `{"text":"x"}`, 404},
		"GET /squads/{squad_id}/analytics/wrapped":                {"/analytics/wrapped", "", 200},
		"GET /squads/{squad_id}/analytics/closeness":              {"/analytics/closeness", "", 200},
		"GET /squads/{squad_id}/analytics/session_order":          {"/analytics/session_order", "", 200},
		"GET /squads/{squad_id}/analytics/balance":                {"/analytics/balance", "", 200},
		"GET /squads/{squad_id}/analytics/careers":                {"/analytics/careers", "", 200},
		"GET /squads/{squad_id}/analytics/awards":                 {"/analytics/awards", "", 200},
		"GET /squads/{squad_id}/analytics/consistency":            {"/analytics/consistency", "", 200},
		"GET /squads/{squad_id}/analytics/outcomes":               {"/analytics/outcomes", "", 200},
		"GET /squads/{squad_id}/analytics/goals":                  {"/analytics/goals", "", 200},
		"GET /squads/{squad_id}/analytics/quarters":               {"/analytics/quarters", "", 200},
		"GET /squads/{squad_id}/analytics/games/{id}/story":       {"/analytics/games/" + game + "/story", "", 404},
		"GET /squads/{squad_id}/analytics/ratings":                {"/analytics/ratings", "", 200},
		"GET /squads/{squad_id}/analytics/compare":                {"/analytics/compare?type=player&ids=" + a.players[0] + "," + player, "", 422},
		"GET /squads/{squad_id}/analytics/trends":                 {"/analytics/trends?subject=player&metric=points&id=" + player, "", 404},
		"GET /squads/{squad_id}/analytics/lineups":                {"/analytics/lineups?size=2", "", 200},
		"GET /squads/{squad_id}/analytics/combinations":           {"/analytics/combinations?size=2&by=build", "", 200},
		"GET /squads/{squad_id}/analytics/lineups/{id}":           {"/analytics/lineups/" + lineup, "", 404},
		"GET /squads/{squad_id}/analytics/matchups":               {"/analytics/matchups", "", 200},
		// Like compare, these take players as input, so a stranger is a wrong field and not a missing resource.
		"POST /squads/{squad_id}/optimiser/evaluate":  {"/optimiser/evaluate", members(b, evaluate, position), 422},
		"POST /squads/{squad_id}/optimiser/recommend": {"/optimiser/recommend", members(b, recommend, positions), 422},
	}

	private := append([]string{b.squad, game, ingestion, upload, lineup, goal}, append(b.players[1:], b.builds[1:]...)...)
	before := a.one("SELECT concat(g.*::text, s.*::text, i.*::text) FROM games g JOIN squads s ON s.id = g.squad_id JOIN ingestions i ON i.id = g.ingestion_id WHERE g.id = $1", game)
	const nobody = "/squads/0199c3a1-5c1e-7b7e-8e55-0f0000000000"
	for _, pattern := range newRoutes(Services{}).patterns {
		pattern = strings.Replace(pattern, "/api/v1", "", 1)
		if !strings.Contains(pattern, "{squad_id}") {
			continue
		}
		test, ok := cases[pattern]
		if !ok {
			t.Errorf("%s has no isolation test", pattern)
			continue
		}
		delete(cases, pattern)
		if test.status == 0 {
			continue
		}
		method, _, _ := strings.Cut(pattern, " ")
		body := test.body
		if strings.HasSuffix(pattern, "/evaluate") {
			body = members(a, evaluate, position)
		} else if strings.HasSuffix(pattern, "/recommend") {
			body = members(a, recommend, positions)
		}
		for _, ask := range []struct {
			path, body string
			status     int
		}{{"/squads/" + a.squad + test.path, test.body, test.status}, {nobody + test.path, body, 404}} {
			rec := httptest.NewRecorder()
			a.api(rec, method, ask.path, ask.body)
			if rec.Code != ask.status {
				t.Errorf("%s %s: want %d, got %d %s", method, ask.path, ask.status, rec.Code, rec.Body)
			}
			for _, id := range private {
				if rec.Code < 300 && strings.Contains(rec.Body.String(), id) {
					t.Errorf("%s shows %s of the other squad", pattern, id)
				}
			}
		}
	}
	for pattern := range cases {
		t.Errorf("%s is tested but does not exist", pattern)
	}
	if after := a.one("SELECT concat(g.*::text, s.*::text, i.*::text) FROM games g JOIN squads s ON s.id = g.squad_id JOIN ingestions i ON i.id = g.ingestion_id WHERE g.id = $1", game); after != before {
		t.Errorf("the other squad changed from %s to %s", before, after)
	}
}

// answers returns every report as text, to compare them before and after something that must not matter.
func (c court) answers(filter string, whole bool) map[string]any {
	c.t.Helper()
	out := map[string]any{}
	for _, path := range c.reportPaths() {
		full := path
		if filter != "" {
			full += map[bool]string{true: "&", false: "?"}[strings.Contains(path, "?")] + filter
		}
		got := c.do("GET", "/squads/"+c.squad+"/analytics"+full, "", 200)
		if !whole {
			delete(got, "data_revision")
		}
		if !whole || strings.HasPrefix(path, "/compare") || strings.HasPrefix(path, "/trends") || path == "/awards" || path == "/goals" { // these have no snapshot
			delete(got, "computed_at")
		}
		delete(got, "names") // other builds may exist
		out[path] = got
	}
	return out
}

func same(t *testing.T, what string, before, after map[string]any) {
	t.Helper()
	for path := range before {
		if !reflect.DeepEqual(before[path], after[path]) {
			x, _ := json.Marshal(before[path])
			y, _ := json.Marshal(after[path])
			t.Errorf("%s changed %s from\n%s to\n%s", what, path, x, y)
		}
	}
}

func TestAnotherSquadsGamesChangeNothing(t *testing.T) {
	t.Parallel()
	a := newCourt(t)
	b := a.second()
	a.record(a.input(60, 50))
	a.record(a.input(40, 50))
	a.answers("", true)
	before := a.answers("", true) // served from snapshots, so even the time of computing must stay
	snapshots := a.one("SELECT string_agg(s::text, '' ORDER BY s::text) FROM analytics_snapshots s")
	b.record(b.input(70, 50))
	same(t, "a game of another squad", before, a.answers("", true))
	if got := a.one("SELECT string_agg(s::text, '' ORDER BY s::text) FROM analytics_snapshots s"); got != snapshots {
		t.Error("the snapshots changed")
	}
	shared := "/players/" + a.players[0]
	if x, y := won(a.report(shared)), won(b.report(shared)); x != "1/2" || y != "1/1" {
		t.Errorf("the shared player has %s and %s", x, y)
	}
}

func TestEditionsDoNotMix(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	c.exec("INSERT INTO game_editions (code, name) VALUES ('nba2k28', 'NBA 2K28')")
	c.record(c.input(60, 50))
	c.record(c.input(40, 50))
	const first, next = "edition=nba2k27", "edition=nba2k28"
	before := c.answers(first, false)
	in := c.input(90, 50)
	for i, position := range []string{"PG", "SG", "SF", "PF"} {
		build := c.one("INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k28', 'Next', $2) RETURNING id::text", c.players[i], position)
		if err := in.Participants[i].BuildID.Scan(build); err != nil {
			t.Fatal(err)
		}
	}
	c.recordIn("nba2k28", in)
	same(t, "a game of another edition", before, c.answers(first, false))
	for filter, want := range map[string]string{"": "2/3", "?" + first: "1/2", "?" + next: "1/1"} {
		if got := won(c.report("/overview" + filter)); got != want {
			t.Errorf("overview%s: want %s, got %s", filter, want, got)
		}
		if got := won(c.report("/players/" + c.players[0] + filter)); got != want {
			t.Errorf("player%s: want %s, got %s", filter, want, got)
		}
	}
	for filter, want := range map[string]int{first: 2, next: 1} {
		if got := len(c.do("GET", c.path+"?"+filter, "", 200)["items"].([]any)); got != want {
			t.Errorf("games %s: want %d, got %d", filter, want, got)
		}
	}
}
