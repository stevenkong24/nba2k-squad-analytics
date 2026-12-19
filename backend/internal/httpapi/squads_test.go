package httpapi

import (
	"strings"
	"testing"
)

func TestSquads(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	squad := func(name string) string {
		return c.do("POST", "/squads", `{"name":"`+name+`"}`, 201)["id"].(string)
	}
	a, b := squad(" A "), squad("B")
	player := c.do("POST", "/players", `{"display_name":"One","platform":"pc","gamertag":"One"}`, 201)["id"].(string)
	join := `{"player_id":"` + player + `"}`

	if got := c.do("PATCH", "/squads/"+a, `{"name":"Alpha"}`, 200); got["name"] != "Alpha" {
		t.Errorf("renamed %v", got)
	}
	if got := c.do("GET", "/squads/"+b, "", 200); got["name"] != "B" {
		t.Errorf("got %v", got)
	}
	if got := c.do("GET", "/squads?limit=1&offset=1", "", 200); got["total"] != 2.0 || got["items"].([]any)[0].(map[string]any)["name"] != "B" {
		t.Errorf("second page %v", got)
	}
	c.do("POST", "/squads", `{"name":"  "}`, 422)
	c.do("POST", "/squads", `{"name":"`+strings.Repeat("x", 61)+`"}`, 422)

	c.do("POST", "/squads/"+a+"/members", join, 201)
	c.do("POST", "/squads/"+b+"/members", join, 201)
	if p := c.do("POST", "/squads/"+a+"/members", join, 409); p["type"] != "invalid_state" {
		t.Errorf("got %v", p)
	}
	c.do("DELETE", "/squads/"+a+"/members/"+player, "", 204)
	c.do("DELETE", "/squads/"+a+"/members/"+player, "", 404)
	if got := c.do("GET", "/squads/"+a+"/members", "", 200); got["total"] != 0.0 {
		t.Errorf("former member is listed: %v", got)
	}
	if got := c.do("GET", "/squads/"+b+"/members", "", 200); got["total"] != 1.0 {
		t.Errorf("leaving one squad affected another: %v", got)
	}
	c.do("POST", "/squads/"+a+"/members", join, 201)
	if n := c.count("SELECT count(*) FROM squad_memberships WHERE squad_id = $1", a); n != 2 {
		t.Errorf("want the former and the new membership, got %d rows", n)
	}

	const nobody = "00000000-0000-0000-0000-000000000000"
	c.do("POST", "/squads/"+a+"/members", `{"player_id":"`+nobody+`"}`, 422)
	c.do("POST", "/squads/"+a+"/members", `{}`, 422)
	c.do("POST", "/squads/"+a+"/members", `{"player_id":"junk"}`, 400)
	c.do("POST", "/squads/"+nobody+"/members", join, 404)
	c.do("GET", "/squads/"+nobody+"/members", "", 404)
	// Two creations, one rename, three joins and one departure.
	if n := c.count("SELECT count(*) FROM audit_log WHERE squad_id IS NOT NULL"); n != 7 {
		t.Errorf("want 7 audit entries, got %d", n)
	}
}
