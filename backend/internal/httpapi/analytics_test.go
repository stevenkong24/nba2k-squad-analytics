package httpapi

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
)

// at walks decoded JSON, such as at(v, "items", 0, "record").
func at(v any, path ...any) any {
	for _, step := range path {
		switch step := step.(type) {
		case string:
			v = v.(map[string]any)[step]
		case int:
			v = v.([]any)[step]
		}
	}
	return v
}

func (c court) report(path string) any {
	c.t.Helper()
	return c.do("GET", "/squads/"+c.squad+"/analytics"+path, "", 200)["data"]
}

// won counts games and wins in a report.
func won(v any, path ...any) string {
	r := at(v, append(path, "record")...)
	return fmt.Sprint(at(r, "wins"), "/", at(r, "games"))
}

func TestAnalyticsFollowEveryChange(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	player, build := "/players/"+c.players[0], "/builds/"+c.builds[0]

	// Nothing yet is a valid answer.
	if o := c.report("/overview"); won(o) != "0/0" || at(o, "streak") != nil || len(at(o, "form").([]any)) != 0 ||
		at(o, "metrics", "margin", "unavailable_reason") != "no_games" {
		t.Errorf("empty overview %v", o)
	}
	if p := c.report(player); won(p) != "0/0" || at(p, "metrics", "points", "value") != nil {
		t.Errorf("a player without games %v", p)
	}

	in := c.input(60, 50)
	first := c.record(in)
	c.record(c.input(40, 50))
	if got := won(c.report(player)) + " " + won(c.report("/overview")); got != "1/2 1/2" {
		t.Errorf("after two games %s", got)
	}

	// The second read is a stored snapshot with the same content.
	whole := func(path string) map[string]any { return c.do("GET", "/squads/"+c.squad+"/analytics"+path, "", 200) }
	one, two := whole(player), whole(player)
	if one["computed_at"] != two["computed_at"] || !reflect.DeepEqual(one["data"], two["data"]) {
		t.Error("the snapshot was not used or differs")
	}
	c.exec("DELETE FROM analytics_snapshots")
	if three := whole(player); three["computed_at"] == one["computed_at"] || !reflect.DeepEqual(one["data"], three["data"]) {
		t.Error("a result without its snapshot differs")
	}
	c.exec("UPDATE analytics_snapshots SET formula_version = 0, payload = '{}'")
	if !reflect.DeepEqual(one["data"], whole(player)["data"]) {
		t.Error("a snapshot of an old formula was used")
	}
	c.exec("UPDATE analytics_snapshots SET data_revision = data_revision + 100, payload = '{}'")
	if !reflect.DeepEqual(one["data"], whole(player)["data"]) {
		t.Error("a snapshot of other data was used")
	}

	// Another build for one game moves it.
	other := c.build(c.players[0], "Second", "C")
	if err := in.Participants[0].BuildID.Scan(other); err != nil {
		t.Fatal(err)
	}
	c.do("PUT", c.path+"/"+first, c.correction(1, "Wrong build", in), 200)
	p := c.report(player)
	if got := won(c.report(build)) + " " + won(c.report("/builds/"+other)) + " " + won(p); got != "0/1 1/1 1/2" || len(at(p, "builds").([]any)) != 2 {
		t.Errorf("after the correction %s", got)
	}
	if n := at(c.report("/builds/"+other), "positions", 0, "out_of_position_games"); n != 1.0 {
		t.Errorf("%v games out of position", n)
	}
	c.do("PUT", "/builds/"+other, "", 404) // builds change through PATCH
	c.exec("UPDATE builds SET position = 'PG' WHERE id = $1", other)
	if n := at(c.report("/builds/"+other), "positions", 0, "out_of_position_games"); n != 0.0 {
		t.Errorf("a corrected build position left %v games out of position", n)
	}
	c.exec("UPDATE builds SET archived_at = now() WHERE id = $1", other)
	if got := won(c.report("/builds/" + other)); got != "1/1" {
		t.Errorf("an archived build has %s", got)
	}

	c.do("POST", c.path+"/"+first+"/void", `{"reason":"x"}`, 200)
	if got := won(c.report("/overview")); got != "0/1" {
		t.Errorf("after voiding %s", got)
	}
	c.do("POST", c.path+"/"+first+"/restore", `{"reason":"x"}`, 200)
	if got := won(c.report("/overview")); got != "1/2" {
		t.Errorf("after restoring %s", got)
	}

	// Renaming shows at once, without new statistics.
	c.do("PATCH", "/players/"+c.players[0], `{"display_name":"Renamed"}`, 200)
	if got := at(any(whole(player)), "names", "players", c.players[0]); got != "Renamed" {
		t.Errorf("the name is %v", got)
	}
	squad := c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	c.do("GET", "/squads/"+squad+"/analytics"+player, "", 404)
	c.do("GET", "/squads/"+squad+"/analytics"+build, "", 404)
	if got := at(any(c.do("GET", "/squads/"+squad+"/analytics/overview", "", 200)), "data", "record", "games"); got != 0.0 {
		t.Errorf("another squad counts %v games", got)
	}
	for _, path := range []string{"/players", "/builds", "/lineups", "/combinations?by=build", "/matchups"} {
		if items, ok := at(any(c.do("GET", "/squads/"+squad+"/analytics"+path, "", 200)), "data", "items").([]any); !ok || len(items) != 0 {
			t.Errorf("%s of an empty squad is not an empty list", path)
		}
	}
	if got := won(c.report(player + "?edition=nba2k26")); got != "0/0" {
		t.Errorf("another edition has %s", got)
	}
}

// A change that commits during a calculation must not be hidden by the older result.
func TestSnapshotOfAnOlderRevisionIsNotUsed(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	c.record(c.input(60, 50))
	old := c.do("GET", "/squads/"+c.squad+"/analytics/overview", "", 200)
	c.record(c.input(61, 50))
	if got := won(c.report("/overview")); got != "2/2" {
		t.Fatal(got)
	}
	// The slower, older calculation saves last.
	data, _ := json.Marshal(old["data"])
	c.exec(`INSERT INTO analytics_snapshots (squad_id, subject_type, subject_key, formula_version, data_revision, games, payload)
		VALUES ($1, 'overview', '', $2, $3, 1, $4)
		ON CONFLICT (squad_id, subject_type, subject_key) DO UPDATE SET payload = excluded.payload, data_revision = excluded.data_revision
		WHERE analytics_snapshots.data_revision <= excluded.data_revision`, c.squad, analytics.FormulaVersion, int64(old["data_revision"].(float64)), data)
	if got := won(c.report("/overview")); got != "2/2" {
		t.Errorf("the older result replaced the newer one: %s", got)
	}
}

func TestTeamTotalsLeaveOutTheAIPlayer(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	in := c.input(60, 50)
	total, four := int16(30), int16(4)
	in.TeamStats.Ours = games.StatLine{Reb: &total, Ast: &total}
	in.Participants[4].Stats.Reb = &four // the AI player; its assists were not read
	c.record(in)
	o := c.report("/overview")
	if at(o, "metrics", "rebounds", "value") != 26.0 || at(o, "metrics", "assists", "value") != nil || at(o, "metrics", "points_scored", "value") != 60.0 {
		t.Errorf("metrics %v", at(o, "metrics"))
	}
	if n := len(at(o, "conflict_game_ids").([]any)); n != 0 {
		t.Errorf("%d conflicts", n)
	}
	in = c.input(61, 50)
	in.TeamStats.Ours.Pts = &total // the rows add up to 10
	id := c.record(in)
	if got := at(c.report("/overview"), "conflict_game_ids", 0); got != id {
		t.Errorf("the conflict is %v", got)
	}
}

func TestRankingsAndComparisons(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	for i := range 6 {
		in := c.input(int16(60+i), 50)
		if i > 3 { // P3 plays only four games
			in.Participants[3].PlayerID, in.Participants[3].BuildID = pgtype.UUID{}, pgtype.UUID{}
		}
		c.record(in)
	}
	list := c.report("/players?metric=points")
	var got []string
	for _, e := range at(list, "items").([]any) {
		for i, id := range c.players {
			if at(e, "id") == id {
				got = append(got, fmt.Sprint("P", i, ":", at(e, "rank")))
			}
		}
	}
	if strings.Join(got, " ") != "P2:1 P1:2 P0:3 P3:<nil>" { // each scores as many points as its number
		t.Errorf("ranking %v", got)
	}
	if n := at(c.report("/builds?min_games=5"), "total"); n != 3.0 {
		t.Errorf("%v builds with five games", n)
	}
	if n := len(at(c.report("/players?limit=2&offset=3"), "items").([]any)); n != 1 {
		t.Errorf("%d on the last page", n)
	}
	analyticsPath := "/squads/" + c.squad + "/analytics"
	for query, field := range map[string]string{
		"/players?metric=margin": "metric", "/players?min_games=-1": "min_games", "/lineups?size=5": "size", "/lineups?group=build": "group",
		"/combinations": "by", "/compare?type=squad&ids=1,2": "type", "/compare?type=player&ids=" + c.players[0]: "ids",
		"/compare?type=player&ids=" + c.players[0] + "," + c.builds[0]:  "ids",
		"/compare?type=player&ids=" + c.players[0] + "," + c.players[0]: "ids",
		"/trends?subject=squad&metric=usage_proxy":                      "metric", "/trends?subject=x": "subject",
		"/trends?subject=squad&metric=margin&bucket=week&tz=Nowhere": "tz", "/trends?subject=squad&bucket=day": "bucket",
		"/matchups?classification=assumed": "classification", "/matchups?by=x": "by",
	} {
		if got := fields(c.do("GET", analyticsPath+query, "", 422)); got != field {
			t.Errorf("%s: %s", query, got)
		}
	}
	both := c.report("/compare?type=player&ids=" + c.players[3] + "," + c.players[0])
	if at(both, "items", 0, "id") != c.players[3] || won(both, "items", 1) != "6/6" {
		t.Errorf("compared %v", both)
	}
	points := at(c.report("/trends?subject=player&metric=points&id="+c.players[2]), "points").([]any)
	if len(points) != 6 || at(points, 5, "rolling", "sample_size") != 6.0 || at(points, 0, "metric", "value") != 2.0 {
		t.Errorf("trend %v", points)
	}
	if got := at(c.report("/trends?subject=squad&metric=margin&bucket=week&tz=Europe/Amsterdam"), "points", 0, "metric", "value"); got != 12.5 {
		t.Errorf("weekly margin %v", got)
	}
	log := at(c.report("/builds/"+c.builds[3]+"/games"), "items").([]any)
	if len(log) != 4 || at(log, 0, "scored") != 63.0 || at(log, 0, "line", "pts") != 3.0 || at(log, 0, "line", "reb") != nil ||
		at(log, 0, "game_score") != nil {
		t.Errorf("game log, newest first, with only points recorded: %v", log)
	}
	mates := c.report("/players/" + c.players[0] + "/teammates")
	if at(mates, "relation") != "association" || len(at(mates, "items").([]any)) != 3 {
		t.Errorf("teammates %v", mates)
	}
	// The games record only points so far, which is not enough for a rating.
	if r := at(c.report("/ratings"), "items", 0); at(r, "rank") != nil || at(r, "rating", "overall") != nil {
		t.Errorf("rated without a box score: %v", r)
	}
	c.exec("UPDATE player_game_stats SET fgm = 0, fga = 0, tpm = 0, tpa = 0, ftm = 0, fta = 0, reb = 0, ast = 0, stl = 0, blk = 0, tov = 0, pf = 0")
	ratings, places := at(c.report("/ratings"), "items").([]any), 0
	for _, r := range ratings {
		if at(r, "rank") != nil {
			places++
		} else if at(r, "id") != c.builds[3] || at(r, "position_rank") != nil {
			t.Errorf("not ranked: %v", r)
		}
	}
	if len(ratings) != 4 || places != 3 {
		t.Errorf("%d of %d builds are ranked", places, len(ratings))
	}
	if n := len(at(c.report("/builds/"+c.builds[0]), "compatibility").([]any)); n != 3 {
		t.Errorf("%d compatible builds", n)
	}
}

func TestLineupReports(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	for i := range 5 {
		c.record(c.input(int16(60+i), 50))
	}
	in := c.input(40, 50)
	pg, sg := "PG", "SG" // P0 and P1 change places
	in.Participants[0].PositionPlayed, in.Participants[1].PositionPlayed = &sg, &pg
	swapped := c.record(in)

	four := c.report("/lineups")
	if at(four, "total") != 2.0 || at(four, "items", 0, "rank") != 1.0 || at(four, "items", 1, "rank") != nil || won(four, "items", 1) != "0/1" {
		t.Errorf("four-player lineups %v", four)
	}
	if got := c.report("/lineups?size=2&group=players"); at(got, "total") != 6.0 || won(got, "items", 0) != "5/6" {
		t.Errorf("pairs by player %v", got)
	}
	if got := at(c.report("/lineups?size=2"), "total"); got != 11.0 { // one pair did not change
		t.Errorf("%v pairs", got)
	}
	if got := c.report("/combinations?by=position&size=4"); at(got, "total") != 1.0 || won(got, "items", 0) != "5/6" {
		t.Errorf("positions %v", got)
	}
	if got := c.report("/combinations?by=build&size=3"); at(got, "total") != 4.0 {
		t.Errorf("builds %v", got)
	}
	for query, want := range map[string]float64{
		"player_id=" + c.players[0] + "&position=SG":                         1,
		"player_id=" + c.players[0] + "&build_id=" + c.builds[1]:             0, // both must fit one member
		"player_id=" + c.players[0] + "&build_id=" + c.builds[0] + "&size=3": 6,
		"min_games=5": 1,
	} {
		if got := at(c.report("/lineups?"+query), "total"); got != want {
			t.Errorf("%s: %v", query, got)
		}
	}

	id := at(four, "items", 1, "id").(string)
	detail := c.report("/lineups/" + id)
	if at(detail, "games", 0, "game_id") != swapped || len(at(detail, "member_summaries").([]any)) != 4 || at(detail, "members", 0, "player_id") != c.players[1] {
		t.Errorf("detail %v", detail)
	}
	trio := at(c.report("/lineups?size=3&player_id="+c.players[2]+"&min_games=5"), "items", 0, "id").(string)
	if company := at(c.report("/lineups/"+trio), "company").([]any); len(company) != 1 || len(at(company, 0, "player_ids").([]any)) != 1 {
		t.Errorf("company %v", company)
	}
	first := at(four, "items", 0, "id").(string)
	if got := c.report("/compare?type=lineup&ids=" + id + "," + first); won(got, "items", 1) != "5/5" {
		t.Errorf("compared %v", got)
	}
	if got := len(at(c.report("/trends?subject=lineup&metric=margin&id="+first), "points").([]any)); got != 5 {
		t.Errorf("%d points", got)
	}
	c.do("POST", c.path+"/"+swapped+"/void", `{"reason":"x"}`, 200)
	c.do("GET", "/squads/"+c.squad+"/analytics/lineups/"+id, "", 404)
	other := c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	c.do("GET", "/squads/"+other+"/analytics/lineups/"+first, "", 404)
}

func TestMatchupReport(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	game := c.path + "/" + c.record(c.input(60, 50))
	rows := c.do("GET", game, "", 200)["participants"].([]any)
	c.do("PUT", game+"/assignments", fmt.Sprintf(`{"game_revision":1,"entries":[{"participant_id":%q,"status":"confirmed","opponent_ids":[%q]}]}`,
		at(rows, 0, "id"), at(rows, 9, "id")), 200)
	m := c.report("/matchups")
	if at(m, "coverage", "confirmed") != 1.0 || at(m, "coverage", "assumed") != 3.0 || len(at(m, "items").([]any)) != 4 || at(m, "note") == "" {
		t.Errorf("matchups %v", m)
	}
	mine := c.report("/matchups?player_id=" + c.players[0])
	if at(mine, "items", 0, "metrics", "matchup_plus_minus", "value") != -4.0 || at(mine, "items", 0, "metrics", "opponent_points", "value") != 4.0 {
		t.Errorf("P0 against the centre %v", mine)
	}
	cells := at(c.report("/matchups?by=position&classification=confirmed"), "items").([]any)
	if len(cells) != 1 || at(cells, 0, "position") != "PG" || at(cells, 0, "opponent_position") != "C" {
		t.Errorf("cells %v", cells)
	}
	if got := at(c.report("/players/"+c.players[0]), "matchups", "confirmed"); got != 1.0 {
		t.Errorf("the player has %v confirmed matchups", got)
	}
	if got := len(at(c.report("/trends?subject=defender&metric=opponent_points&id="+c.players[1]), "points").([]any)); got != 1 {
		t.Errorf("%d points", got)
	}
}

func TestOptimiser(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	for i := range 5 {
		in := c.input(int16(60+i), 50)
		if i == 0 {
			in.Participants[9].PositionPlayed = nil // an opponent
		}
		c.record(in)
	}
	path := "/squads/" + c.squad + "/optimiser/"
	positions := []string{"PG", "SG", "SF", "PF"}
	type object = map[string]any
	body := func(change func(object, []object)) string {
		members := make([]object, 4)
		for i := range members {
			members[i] = object{"player_id": c.players[i], "build_id": c.builds[i], "position": positions[i]}
		}
		in := object{"members": members}
		change(in, members)
		out, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	played := c.do("GET", "/squads/"+c.squad+"/games?limit=1", "", 200)["items"].([]any)[0]
	for i := range positions {
		positions[i] = at(played, "participants", i, "position_played").(string)
	}

	same := body(func(object, []object) {})
	one := c.do("POST", path+"evaluate", same, 200)
	e := at(any(one), "data", "evaluation")
	if at(e, "evidence") != "historical" || at(e, "games") != 5.0 || at(e, "projection") != nil || one["data_revision"] == nil {
		t.Errorf("evaluated as %v", e)
	}
	open := body(func(in object, m []object) {
		for _, one := range m {
			delete(one, "build_id")
			delete(one, "position")
		}
	})
	r := c.do("POST", path+"recommend", open, 200)["data"]
	if at(r, "candidates") != 120.0 || at(r, "historical_total") != 1.0 || at(r, "insufficient_total") != 119.0 ||
		!reflect.DeepEqual(at(r, "historical", 0), e) {
		t.Errorf("recommended %v", r)
	}

	two := at(c.do("POST", path+"evaluate", body(func(in object, _ []object) { in["opponent_positions"] = []string{"C"} }), 200)["data"], "evaluation")
	if at(two, "evidence") != "insufficient_evidence" || at(two, "games") != 4.0 {
		t.Errorf("against a centre %v", two)
	}
	none := c.do("POST", path+"recommend", body(func(in object, m []object) {
		in["opponent_positions"] = []string{"C", "C"}
		for _, one := range m {
			delete(one, "build_id")
			delete(one, "position")
		}
	}), 200)["data"]
	if at(none, "reason") == nil || at(none, "opponents", "unknown_games") != 1.0 || at(none, "games") != 0.0 {
		t.Errorf("no evidence gave %v", none)
	}

	stranger := c.do("POST", "/players", `{"display_name":"X","gamertag":"X"}`, 201)["id"].(string)
	old := c.build(c.players[0], "Old", "PG")
	c.exec("UPDATE builds SET archived_at = now() WHERE id = $1", old)
	for name, tc := range map[string]struct {
		change func(object, []object)
		want   string
	}{
		"stranger":       {func(_ object, m []object) { m[1]["player_id"] = stranger }, "members[1].player_id,members[1].build_id"},
		"twice":          {func(_ object, m []object) { m[1] = m[0] }, "members[1].player_id,members[1].position"},
		"other's build":  {func(_ object, m []object) { m[0]["build_id"] = c.builds[1] }, "members[0].build_id"},
		"archived":       {func(_ object, m []object) { m[0]["build_id"] = old }, "members[0].build_id"},
		"same position":  {func(_ object, m []object) { m[1]["position"] = m[0]["position"] }, "members[1].position"},
		"no position":    {func(_ object, m []object) { m[1]["position"] = "X" }, "members[1].position"},
		"three":          {func(in object, m []object) { in["members"] = m[:3] }, "members"},
		"preset":         {func(in object, _ []object) { in["preset"] = "luck" }, "preset"},
		"zero weights":   {func(in object, _ []object) { in["weights"] = object{"margin": 0} }, "weights"},
		"unknown weight": {func(in object, _ []object) { in["weights"] = object{"luck": 3} }, "weights.luck"},
		"opponents":      {func(in object, _ []object) { in["opponent_positions"] = []string{"X"} }, "opponent_positions[0]"},
	} {
		if got := fields(c.do("POST", path+"evaluate", body(tc.change), 422)); got != tc.want {
			t.Errorf("%s: %s", name, got)
		}
	}
	centres := body(func(_ object, m []object) {
		for _, one := range m {
			delete(one, "build_id")
			delete(one, "position")
			one["positions"] = []string{"C"}
		}
	})
	if got := fields(c.do("POST", path+"recommend", centres, 422)); got != "members" {
		t.Errorf("four centres: %s", got)
	}
	setup := c.do("GET", "/optimiser/setup", "", 200)
	if len(at(any(setup), "components").([]any)) != 9 || at(any(setup), "presets", "balanced", "margin") == nil {
		t.Errorf("setup %v", setup)
	}
}

func TestReportsOfADateRange(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	ids := make([]string, 4)
	for i := range ids {
		ids[i] = c.record(c.input(int16(60+i), 50))
	}
	// Three days in December, and one game whose screenshot had no time.
	for i, day := range []string{"2026-12-01T05:00:00Z", "2026-12-08T05:00:00Z", "2026-12-15T05:00:00Z"} {
		c.exec("UPDATE games SET played_at = $1 WHERE id = $2", day, ids[i])
	}
	games := func(query string) any {
		return at(c.report("/overview?"+query), "record", "games")
	}
	for query, want := range map[string]float64{
		"":                               4, // no range keeps the undated game
		"from=2026-12-08T00:00:00-05:00": 2, // 05:00 UTC on the 8th is midnight in New York; from is included
		"from=2026-12-08T00:00:01-05:00": 1,
		"to=2026-12-08T05:00:00Z":        1, // to is not included
		"from=2026-12-01T00:00:00Z&to=2026-12-31T00:00:00Z":               3,
		"from=2026-12-02T00:00:00%2B01:00&to=2026-12-09T00:00:00%2B01:00": 1,
	} {
		if got := games(query); got != want {
			t.Errorf("%q: %v games, want %v", query, got, want)
		}
	}
	if n := len(at(c.report("/lines?from=2026-12-07T00:00:00Z"), "items").([]any)); n != 8 { // four players in two games
		t.Errorf("lines in range: %d", n)
	}
	if n := len(at(c.report("/builds/"+c.builds[0]+"/games?from=2026-12-07T00:00:00Z"), "items").([]any)); n != 2 {
		t.Errorf("game log in range: %d", n)
	}
	path := "/squads/" + c.squad + "/analytics/overview?"
	for query, field := range map[string]string{
		"from=yesterday": "from", "to=2026-12-01": "to", "from=2026-12-02T00:00:00Z&to=2026-12-01T00:00:00Z": "to",
	} {
		if got := fields(c.do("GET", path+query, "", 422)); got != field {
			t.Errorf("%s: %s", query, got)
		}
	}
	// A range is computed on request, never stored as the squad's snapshot.
	if n := c.one("SELECT count(*)::text FROM analytics_snapshots WHERE squad_id = $1 AND subject_type = 'overview'", c.squad); n != "1" {
		t.Errorf("%s overview snapshots", n)
	}
}

func TestQuartersReport(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	periods := func(points ...int16) []*int16 {
		out := make([]*int16, len(points))
		for i := range points {
			out[i] = &points[i]
		}
		return out
	}
	in := c.input(60, 50) // trailed at half-time
	in.Quarters = games.Sides[[]*int16]{Ours: periods(10, 10, 20, 20), Opponent: periods(15, 15, 10, 10)}
	id := c.record(in)
	c.record(c.input(40, 50)) // without quarters
	got := c.report("/quarters")
	if at(got, "games") != 1.0 || at(got, "not_recorded_games") != 1.0 || at(got, "quarters", 0, "margin", "value") != -5.0 ||
		at(got, "checkpoints", 0, "trailing", "wins") != 1.0 || at(got, "checkpoints", 0, "comebacks", 0, "game_id") != id {
		t.Errorf("quarters %v", got)
	}
	if o := c.report("/outcomes"); won(o, "won") != "1/1" || won(o, "lost") != "0/1" || len(at(o, "difference").(map[string]any)) != 0 {
		t.Errorf("outcomes %v", o)
	}
	if s := c.report("/games/" + id + "/story"); at(s, "sentences", 0) != "Trailed 20–30 at half-time." {
		t.Errorf("story %v", s)
	}
	c.do("POST", "/squads/"+c.squad+"/games/"+id+"/void", `{"reason":"x"}`, 200)
	c.do("GET", "/squads/"+c.squad+"/analytics/games/"+id+"/story", "", 404)
	if got := c.report("/quarters"); at(got, "games") != 0.0 || at(got, "quarters", 0, "margin", "value") != nil {
		t.Errorf("without the voided game %v", got)
	}
}

func TestConsistencyReport(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	for i := range int16(5) {
		in := c.input(60+i, 50)
		*in.Participants[0].Stats.Pts = 10 * i
		c.record(in)
	}
	items := at(c.report("/consistency"), "items").([]any)
	if len(items) != 4 {
		t.Fatalf("%d players", len(items))
	}
	for _, item := range items {
		if at(item, "player_id") != c.players[0] {
			continue
		}
		if p := at(item, "points"); at(p, "median") != 20.0 || at(p, "lower_quartile") != 10.0 || at(p, "big_games") != 2.0 || at(p, "reliability") != "low" {
			t.Errorf("points %v", p)
		}
		if g := at(item, "game_score"); at(g, "sample_size") != 0.0 || at(g, "median") != nil { // the rest of the line is not recorded
			t.Errorf("game score %v", g)
		}
	}
}

func TestSessionReports(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	ids := []string{c.record(c.input(60, 50)), c.record(c.input(61, 50)), c.record(c.input(40, 50)), c.record(c.input(62, 50))}
	for i, when := range []string{"2026-12-01T23:00:00Z", "2026-12-02T01:00:00Z", "2026-12-08T01:00:00Z"} {
		c.exec("UPDATE games SET played_at = $1 WHERE id = $2", when, ids[i])
	}
	list := c.report("/sessions")
	if len(at(list, "items").([]any)) != 2 || at(list, "items", 1, "games") != 2.0 || at(list, "items", 1, "id") != ids[0] || at(list, "undated_games") != 1.0 {
		t.Errorf("sessions %v", list)
	}
	if one := c.report("/sessions/" + ids[1]); at(one, "id") != ids[0] || len(at(one, "players").([]any)) != 4 || at(one, "lineups", 0, "games") != 2.0 ||
		len(at(one, "lineups", 0, "members").([]any)) != 4 {
		t.Errorf("session %v", one)
	}
	if got := c.report("/awards?tz=America/New_York"); len(at(got, "items").([]any)) != 1 || at(got, "items", 0, "month") != "2026-12" || at(got, "items", 0, "games") != 3.0 ||
		len(at(got, "items", 0, "awards").([]any)) != 0 { // three games are too few
		t.Errorf("awards %v", got)
	}
	if got := fields(c.do("GET", "/squads/"+c.squad+"/analytics/awards?tz=Nowhere", "", 422)); got != "tz" {
		t.Errorf("a wrong zone: %s", got)
	}
	// A voided game leaves its session, which is now known by the next one.
	c.do("POST", "/squads/"+c.squad+"/games/"+ids[0]+"/void", `{"reason":"x"}`, 200)
	c.do("GET", "/squads/"+c.squad+"/analytics/sessions/"+ids[0], "", 404)
	c.do("GET", "/squads/"+c.squad+"/analytics/sessions/"+ids[3], "", 404) // undated
	if one := c.report("/sessions/" + ids[1]); at(one, "id") != ids[1] || at(one, "games") != 1.0 {
		t.Errorf("after voiding %v", one)
	}
}

func TestWrappedReport(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	for i, day := range []string{"2026-12-01", "2027-01-15"} { // the second is played after the season
		c.exec("UPDATE games SET played_at = $1::timestamptz WHERE id = $2", day+"T16:00:00Z", c.record(c.input([]int16{60, 61}[i], 50)))
	}
	c.record(c.input(62, 50))
	got := c.report("/wrapped")
	if at(got, "end") != "2027-01-15T16:00:00Z" || at(got, "undated_games") != 1.0 || at(got, "squad", "games") != 1.0 || at(got, "squad", "biggest_win", 0, "scored") != 60.0 ||
		len(at(got, "players").([]any)) != 4 || at(got, "players", 0, "games") != 1.0 || at(got, "players", 0, "title") != nil {
		t.Errorf("wrapped %v", got)
	}
}

func TestSituationReports(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	c.record(c.input(55, 50))
	c.record(c.input(50, 56))
	if got := c.report("/closeness"); won(got, "team", "close") != "1/1" || won(got, "team", "other") != "0/1" || len(at(got, "players").([]any)) != 4 ||
		at(got, "players", 0, "close", "metrics", "points", "sample_size") != 1.0 {
		t.Errorf("closeness %v", got)
	}
	c.exec("UPDATE games SET played_at = '2026-12-01T05:00:00Z' WHERE our_score = 55")
	if got := c.report("/session_order"); len(at(got, "items").([]any)) != 1 || won(got, "items", 0, "team") != "1/1" || at(got, "undated_games") != 1.0 ||
		len(at(got, "items", 0, "players").([]any)) != 4 {
		t.Errorf("session order %v", got)
	}
	for _, item := range at(c.report("/careers"), "items").([]any) {
		if at(item, "player_id") == c.players[3] && (at(item, "totals", 0, "total") != 6.0 || at(item, "totals", 0, "remaining") != 244.0 || at(item, "totals", 1, "total") != nil) {
			t.Errorf("career %v", item)
		}
	}
	if got := c.report("/balance"); won(got, "top_heavy") != "1/2" || at(got, "left_out_games") != 0.0 { // 0, 1, 2 and 3 points
		t.Errorf("balance %v", got)
	}
}
