package httpapi

import "testing"

func TestGoals(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	in := c.input(60, 50)
	c.record(in)
	c.record(c.input(40, 50))
	goals := "/squads/" + c.squad + "/goals"

	if got := at(c.report("/goals"), "items").([]any); len(got) != 0 {
		t.Errorf("goals before any was set: %v", got)
	}
	if got := c.report("/goals"); at(got, "needed") != 5.0 || at(got, "wins") != 1.0 || at(got, "losses") != 1.0 {
		t.Errorf("what automatic goals wait for: %v", got)
	}
	goal := c.do("POST", goals, `{"metric":"points_scored","direction":"at_least","target":60}`, 201)["id"].(string)
	got := c.report("/goals")
	if at(got, "items", 0, "met", "value") != 0.5 || at(got, "items", 0, "when_met", "wins") != 1.0 || at(got, "items", 0, "when_missed", "wins") != 0.0 ||
		at(got, "items", 0, "last", 0, "met") != false || at(got, "items", 0, "last", 1, "value") != 60.0 {
		t.Errorf("report %v", got)
	}

	for body, field := range map[string]string{
		`{"metric":"points_scored","direction":"at_least"}`:               "target",
		`{"metric":"win_rate","direction":"at_least","target":1}`:         "metric",
		`{"metric":"steals","direction":"exactly","target":1}`:            "direction",
		`{"metric":"fg_pct","direction":"at_least","target":45}`:          "target",
		`{"metric":"steals","direction":"at_least","target":-1}`:          "target",
		`{"metric":"rebound_margin","direction":"at_least","target":301}`: "target",
	} {
		if p := c.do("POST", goals, body, 422); at(any(p), "errors", 0, "field") != field {
			t.Errorf("%s: got %v", body, p)
		}
	}
	const same = `{"metric":"points_scored","direction":"at_least","target":60}`
	c.do("POST", goals, same, 409)

	// A change counts at once, although no game changed.
	c.do("PATCH", goals+"/"+goal, `{"target":30}`, 200)
	if got := c.report("/goals"); at(got, "items", 0, "met", "value") != 1.0 || at(got, "items", 0, "metric") != "points_scored" {
		t.Errorf("after the change %v", got)
	}
	c.do("PATCH", goals+"/"+goal, `{"metric":"fg_pct"}`, 422) // the target no longer fits
	c.do("PATCH", goals+"/"+goal, `{"archived":true}`, 200)
	if got := at(c.report("/goals"), "items").([]any); len(got) != 0 {
		t.Errorf("an archived goal is shown: %v", got)
	}
	c.do("POST", goals, `{"metric":"points_scored","direction":"at_least","target":30}`, 201)
	c.do("PATCH", goals+"/"+goal, `{"archived":false}`, 409) // the same goal was set again
	if n := c.count("SELECT count(*) FROM audit_log WHERE entity_type = 'goal' AND squad_id = $1", c.squad); n != 4 {
		t.Errorf("want 4 audit entries, got %d", n)
	}
}

func TestAutomaticGoalIsReplacedByAnOwnOne(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	for i := range int16(5) { // the same score twice would be a repeated game
		c.record(c.input(60+i, 50))
		c.record(c.input(40+i, 50))
	}
	c.exec("DELETE FROM game_team_stats")
	c.exec(`INSERT INTO game_team_stats (game_id, side, tov) SELECT id, 'ours', CASE result WHEN 'win' THEN 5 ELSE 12 END FROM games`)
	c.exec("UPDATE player_game_stats SET tov = NULL")
	c.exec("UPDATE player_game_stats s SET tov = 0 FROM game_participants p WHERE p.id = s.participant_id AND p.is_ai")
	got := c.report("/goals")
	if len(at(got, "items").([]any)) != 1 || at(got, "items", 0, "automatic") != true || at(got, "items", 0, "metric") != "turnovers" ||
		at(got, "items", 0, "target") != 5.0 || at(got, "items", 0, "when_met", "wins") != 5.0 {
		t.Fatalf("automatic goal %v", got)
	}
	c.do("POST", "/squads/"+c.squad+"/goals", `{"metric":"turnovers","direction":"at_most","target":9}`, 201)
	if got := c.report("/goals"); len(at(got, "items").([]any)) != 1 || at(got, "items", 0, "automatic") != false {
		t.Errorf("own goal %v", got)
	}
}
