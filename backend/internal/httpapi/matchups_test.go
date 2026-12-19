package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
)

// links lists how many lineups of each size a game has.
func (c court) links(game string) string {
	c.t.Helper()
	return fmt.Sprint(c.count("SELECT count(*) FROM lineup_games g JOIN lineups l ON l.id = g.lineup_id WHERE game_id = $1 AND size = 2", game),
		c.count("SELECT count(*) FROM lineup_games g JOIN lineups l ON l.id = g.lineup_id WHERE game_id = $1 AND size = 3", game),
		c.count("SELECT count(*) FROM lineup_games g JOIN lineups l ON l.id = g.lineup_id WHERE game_id = $1 AND size = 4", game))
}

func TestLineupsFollowTheirGames(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	in := c.input(60, 50)
	first, second := c.record(in), c.record(c.input(61, 50))
	if got := c.links(first); got != "6 4 1" {
		t.Errorf("four players give %s", got)
	}
	if n := c.count("SELECT count(*) FROM lineups"); n != 11 {
		t.Errorf("two games of the same lineup made %d lineups", n)
	}
	if n := c.count("SELECT count(*) FROM lineup_members m JOIN lineups l ON l.id = m.lineup_id WHERE size = 4"); n != 4 {
		t.Errorf("%d members", n)
	}

	// One player less, and another position for P1.
	center := "C"
	in.Participants[0].PlayerID, in.Participants[0].BuildID = pgtype.UUID{}, pgtype.UUID{}
	in.Participants[1].PositionPlayed = &center
	c.do("PUT", c.path+"/"+first, c.correction(1, "Typo", in), 200)
	if got := c.links(first) + ", " + c.links(second); got != "3 1 0, 6 4 1" {
		t.Errorf("after the correction %s", got)
	}
	if n := c.count(`SELECT count(*) FROM lineup_games g JOIN lineup_members m USING (lineup_id)
		WHERE g.game_id = $1 AND m.player_id = $2 AND m.position_played <> 'C'`, first, c.players[1]); n != 0 {
		t.Errorf("%d outdated links are left", n)
	}

	list := `SELECT md5(string_agg(lineup_id::text || game_id::text, ',' ORDER BY lineup_id, game_id))::uuid::text FROM lineup_games`
	var before, after string
	if err := c.pool.QueryRow(t.Context(), list).Scan(&before); err != nil {
		t.Fatal(err)
	}
	c.exec("DELETE FROM lineup_games WHERE game_id = $1", second)
	if n, err := lineups.Rebuild(t.Context(), c.pool); err != nil || n != 2 {
		t.Errorf("rebuilt %d, %v", n, err)
	}
	if err := c.pool.QueryRow(t.Context(), list).Scan(&after); err != nil || after != before {
		t.Errorf("rebuilding changed the links, %v", err)
	}

	c.do("POST", c.path+"/"+first+"/void", `{"reason":"x"}`, 200)
	if got := c.links(first); got != "0 0 0" {
		t.Errorf("a voided game has %s", got)
	}
	c.do("POST", c.path+"/"+first+"/restore", `{"reason":"x"}`, 200)
	if got := c.links(first); got != "3 1 0" {
		t.Errorf("a restored game has %s", got)
	}
}

func TestAssignments(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	in := c.input(60, 50)
	pg := "PG"
	in.Participants[8].PositionPlayed = &pg // two opponents at PG, nobody at PF
	game := c.path + "/" + c.record(in)
	c.exec(`ALTER TABLE extractions DISABLE TRIGGER extractions_frozen`)
	c.exec(`UPDATE extractions SET payload = '{"matchups":[{"ours":3,"opponent":5}]}'`)
	rows := c.do("GET", game, "", 200)["participants"].([]any)
	id := func(row int) string { return rows[row].(map[string]any)["id"].(string) }

	show := func(a map[string]any) string {
		var out []string
		for _, d := range a["defenders"].([]any) {
			d := d.(map[string]any)
			s := strings.ToUpper(d["classification"].(string)[:1])
			for _, o := range d["opponent_ids"].([]any) {
				for i := range rows {
					if id(i) == o {
						s += fmt.Sprint(i)
					}
				}
			}
			out = append(out, s)
		}
		return strings.Join(out, " ")
	}
	start := c.do("GET", game+"/assignments", "", 200)
	if got := show(start); got != "U A6 A7 U" {
		t.Errorf("without records: %s", got)
	}
	if d := start["defenders"].([]any)[2].(map[string]any); d["marked_opponent_id"] != id(9) {
		t.Errorf("the arrow is %v", d["marked_opponent_id"])
	}
	if n := c.count("SELECT count(*) FROM defensive_assignments"); n != 0 {
		t.Errorf("reading stored %d rows", n)
	}

	type entry map[string]any
	put := func(status int, revision int, entries ...entry) map[string]any {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"game_revision": revision, "entries": entries})
		return c.do("PUT", game+"/assignments", string(b), status)
	}
	both := entry{"participant_id": id(0), "status": "confirmed", "opponent_ids": []string{id(5), id(8)}}
	unknown := entry{"participant_id": id(1), "status": "unavailable"}
	revision := c.count("SELECT data_revision FROM squads WHERE id = $1", c.squad)
	if got := show(put(200, 1, both, unknown, entry{"participant_id": id(3), "status": "confirmed", "opponent_ids": []string{id(5)}})); got != "C58 U A7 C5" {
		t.Errorf("recorded %s", got)
	}
	if now := c.count("SELECT data_revision FROM squads WHERE id = $1", c.squad); now <= revision {
		t.Error("the data revision did not rise")
	}
	if got := show(put(200, 1, both)); got != "C58 A6 A7 U" {
		t.Errorf("replaced %s", got)
	}
	if n := c.count("SELECT count(*) FROM audit_log WHERE entity_type = 'game_assignments'"); n != 2 {
		t.Errorf("%d audit entries", n)
	}

	for want, e := range map[string][]entry{
		"entries[0].status":         {{"participant_id": id(0), "status": "assumed", "opponent_ids": []string{id(5)}}},
		"entries[0].opponent_ids":   {{"participant_id": id(0), "status": "confirmed"}},
		"entries[1].participant_id": {both, {"participant_id": id(0), "status": "unavailable"}},
		"entries[0].participant_id": {{"participant_id": id(4), "status": "unavailable"}}, // the AI player
	} {
		if got := fields(put(422, 1, e...)); got != want {
			t.Errorf("want %s, got %s", want, got)
		}
	}
	if got := fields(put(422, 1, entry{"participant_id": id(1), "status": "confirmed", "opponent_ids": []string{id(0)}})); got != "entries[0].opponent_ids" {
		t.Errorf("a teammate as opponent: %s", got)
	}
	if got := show(c.do("GET", game+"/assignments", "", 200)); got != "C58 A6 A7 U" {
		t.Errorf("a refused request changed the records to %s", got)
	}
	put(409, 7, both)
	c.do("POST", game+"/void", `{"reason":"x"}`, 200)
	put(409, 2, both)
	other := c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	c.do("GET", strings.Replace(game, c.squad, other, 1)+"/assignments", "", 404)
}
