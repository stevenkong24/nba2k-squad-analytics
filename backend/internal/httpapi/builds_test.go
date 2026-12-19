package httpapi

import (
	"strings"
	"testing"
)

func TestBuilds(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	player := func(name string) string {
		return c.do("POST", "/players", `{"display_name":"`+name+`","gamertag":"`+name+`"}`, 201)["id"].(string)
	}
	one, two := player("One"), player("Two")
	path := "/players/" + one + "/builds"
	body := func(nickname, rest string) string {
		return `{"edition":"nba2k27","nickname":"` + nickname + `","position":"SG"` + rest + `}`
	}

	first := c.do("POST", path, body(" Sniper ", `,"height_in":79,"overall":99`), 201)
	id := first["id"].(string)
	if first["nickname"] != "Sniper" || first["height_in"] != 79.0 || first["weight_lb"] != nil || first["player_id"] != one {
		t.Errorf("created %v", first)
	}
	if _, sent := first["wingspan_in"]; !sent {
		t.Error("an unknown value was left out instead of null")
	}
	c.do("POST", path, body("Slasher", ""), 201) // same position
	c.do("POST", "/players/"+two+"/builds", body("Sniper", ""), 201)
	if p := c.do("POST", path, body("SNIPER", ""), 409); p["type"] != "nickname_taken" || fields(p) != "nickname" {
		t.Errorf("got %v", p)
	}

	for in, want := range map[string]string{
		`{}`:                    "edition",
		`{"edition":"nba2k27"}`: "nickname,position",
		`{"edition":"nba2k27","nickname":" ","position":"G"}`:           "nickname,position",
		body("Huge", `,"height_in":790,"weight_lb":-1,"overall":70000`): "height_in,weight_lb,overall",
		body(strings.Repeat("x", 61), ""):                               "nickname",
	} {
		if got := fields(c.do("POST", path, in, 422)); got != want {
			t.Errorf("%s: want errors on %s, got %s", in, want, got)
		}
	}
	c.do("POST", path, body("Other", `,"player_id":"`+two+`"`), 400)

	edited := c.do("PATCH", "/builds/"+id, `{"nickname":"Marksman","height_in":null,"weight_lb":180}`, 200)
	if edited["nickname"] != "Marksman" || edited["height_in"] != nil || edited["weight_lb"] != 180.0 || edited["overall"] != 99.0 {
		t.Errorf("edited %v", edited)
	}
	if got := fields(c.do("PATCH", "/builds/"+id, `{"nickname":null,"position":null}`, 422)); got != "nickname,position" {
		t.Errorf("clearing required fields reported %s", got)
	}
	c.do("PATCH", "/builds/"+id, `{"nickname":"slasher"}`, 409)
	if n := c.count(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = 'updated'
		AND before->>'nickname' = 'Sniper' AND after->>'nickname' = 'Marksman'`, id); n != 1 {
		t.Errorf("the edit has %d audit entries with both values", n)
	}

	// Archiving must leave past games alone.
	squad := c.do("POST", "/squads", `{"name":"Squad"}`, 201)["id"]
	c.count(`WITH i AS (INSERT INTO ingestions (squad_id, edition, kind) VALUES ($1, 'nba2k27', 'game') RETURNING id),
		g AS (INSERT INTO games (squad_id, edition, ingestion_id, our_score, opponent_score, result)
			SELECT $1, 'nba2k27', id, 70, 60, 'win' FROM i RETURNING id),
		p AS (INSERT INTO game_participants (game_id, side, slot, player_id, build_id, position_played)
			SELECT id, 'ours', 1, $2, $3, 'SG' FROM g RETURNING id)
		SELECT count(*) FROM p`, squad, one, id)
	c.do("PATCH", "/builds/"+id, `{"archived":true}`, 200)
	if n := c.count("SELECT count(*) FROM game_participants WHERE build_id = $1 AND player_id = $2", id, one); n != 1 {
		t.Errorf("the archived build is in %d past games", n)
	}
	if got := c.do("GET", path, "", 200); got["total"] != 1.0 {
		t.Errorf("archived build is listed: %v", got)
	}
	if got := c.do("GET", path+"?include_archived=true", "", 200); got["total"] != 2.0 {
		t.Errorf("archived build cannot be found: %v", got)
	}
	if got := c.do("GET", "/builds/"+id, "", 200); got["archived_at"] == nil || got["player_id"] != one {
		t.Errorf("got %v", got)
	}
	c.do("POST", path, body("Marksman", ""), 201) // an archived nickname is free again
	if p := c.do("PATCH", "/builds/"+id, `{"archived":false}`, 409); p["type"] != "nickname_taken" {
		t.Errorf("restoring a duplicate: %v", p)
	}
	if got := c.do("PATCH", "/builds/"+id, `{"archived":false,"nickname":"Old"}`, 200); got["archived_at"] != nil {
		t.Errorf("restored %v", got)
	}

	const nobody = "00000000-0000-0000-0000-000000000000"
	c.do("GET", "/players/"+nobody+"/builds", "", 404)
	c.do("POST", "/players/"+nobody+"/builds", body("X", ""), 404)
	c.do("GET", "/builds/"+nobody, "", 404)
	c.do("PATCH", "/builds/"+nobody, `{}`, 404)
}

func TestBuildAttributes(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	defs := c.do("GET", "/editions/nba2k27/attributes", "", 200)["items"].([]any)
	if d := defs[0].(map[string]any); len(defs) != 21 || d["key"] != "close_shot" || d["label"] != "Close Shot" || d["min"] != 25.0 || d["max"] != 99.0 {
		t.Errorf("got %d definitions, first %v", len(defs), d)
	}
	c.do("GET", "/editions/nope/attributes", "", 404)

	player := c.do("POST", "/players", `{"display_name":"One","gamertag":"One"}`, 201)["id"].(string)
	path := "/players/" + player + "/builds"
	ratings := func(b map[string]any) map[string]any { return b["attributes"].(map[string]any) }

	b := c.do("POST", path, `{"edition":"nba2k27","nickname":"A","position":"C","attributes":{"steal":93,"block":null}}`, 201)
	id := b["id"].(string)
	if a := ratings(b); len(a) != 21 || a["steal"] != 93.0 || a["block"] != nil {
		t.Errorf("created with %v", a)
	}
	if n := c.count("SELECT count(*) FROM build_attributes WHERE build_id = $1", id); n != 1 {
		t.Errorf("want one stored rating, got %d", n)
	}

	p := c.do("PATCH", "/builds/"+id, `{"nickname":"B","attributes":{"steal":24,"block":100,"speed":80,"charm":50}}`, 422)
	if got := fields(p); got != "attributes.steal,attributes.block,attributes.charm" {
		t.Errorf("errors on %s", got)
	}
	if got := c.do("GET", "/builds/"+id, "", 200); got["nickname"] != "A" || ratings(got)["steal"] != 93.0 || ratings(got)["speed"] != nil {
		t.Errorf("a refused edit changed the build: %v", got)
	}

	if a := ratings(c.do("PATCH", "/builds/"+id, `{"overall":90}`, 200)); a["steal"] != 93.0 {
		t.Errorf("an edit without attributes lost them: %v", a)
	}
	if a := ratings(c.do("PATCH", "/builds/"+id, `{"attributes":{"speed":25}}`, 200)); a["steal"] != nil || a["speed"] != 25.0 {
		t.Errorf("replaced with %v", a)
	}

	// A new edition needs rows, not code.
	c.count("WITH e AS (INSERT INTO game_editions VALUES ('next', 'Next') RETURNING code) SELECT count(*) FROM e")
	c.count("WITH a AS (INSERT INTO attribute_definitions VALUES ('next', 'charm', 'Charm', 'style', 0, 50, 1) RETURNING key) SELECT count(*) FROM a")
	next := `{"edition":"next","nickname":"A","position":"C","attributes":{`
	if a := ratings(c.do("POST", path, next+`"charm":0}}`, 201)); len(a) != 1 || a["charm"] != 0.0 {
		t.Errorf("got %v", a)
	}
	if got := fields(c.do("POST", path, next+`"steal":90}}`, 422)); got != "attributes.steal" {
		t.Errorf("errors on %s", got)
	}
	if got := c.do("GET", path, "", 200)["items"].([]any); len(got) != 2 {
		t.Errorf("got %v", got)
	}
}
