package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
)

// court is a squad of four with a build each, ready to record games.
type court struct {
	client
	squad           string
	players, builds []string
	path            string
}

func newCourt(t *testing.T) court {
	t.Helper()
	c := court{client: newClient(t)}
	c.squad = c.do("POST", "/squads", `{"name":"One"}`, 201)["id"].(string)
	c.path = "/squads/" + c.squad + "/games"
	for i, position := range []string{"PG", "SG", "SF", "PF"} {
		player := c.do("POST", "/players", fmt.Sprintf(`{"display_name":"P%d","gamertag":"Tag_%d"}`, i, i), 201)["id"].(string)
		c.do("POST", "/squads/"+c.squad+"/members", `{"player_id":"`+player+`"}`, 201)
		c.players = append(c.players, player)
		c.builds = append(c.builds, c.build(player, "Main", position))
	}
	return c
}

func (c court) build(player, nickname, position string) (id string) {
	c.t.Helper()
	if err := c.pool.QueryRow(c.t.Context(), "INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k27', $2, $3) RETURNING id::text",
		player, nickname, position).Scan(&id); err != nil {
		c.t.Fatal(err)
	}
	return id
}

func (c court) exec(sql string, args ...any) {
	c.t.Helper()
	if _, err := c.pool.Exec(c.t.Context(), sql, args...); err != nil {
		c.t.Fatal(err)
	}
}

// input is a complete game without any warning. Our team is P0 to P3 and an AI player.
func (c court) input(ours, opponent int16) games.Input {
	c.t.Helper()
	in := games.Input{OurScore: &ours, OpponentScore: &opponent, Participants: []games.Participant{}}
	result := games.Loss
	if ours > opponent {
		result = games.Win
	}
	in.Result = &result
	for _, side := range []string{games.Ours, games.Opponent} {
		for i, position := range []string{"PG", "SG", "SF", "PF", "C"} {
			tag, points := fmt.Sprintf("%s_%d", side, i), int16(i)
			p := games.Participant{Side: side, Slot: int16(i + 1), Gamertag: &tag, PositionPlayed: &position, Stats: games.StatLine{Pts: &points}}
			if side == games.Ours && i == 4 {
				p.IsAI = true
			} else if side == games.Ours {
				if err := p.PlayerID.Scan(c.players[i]); err != nil {
					c.t.Fatal(err)
				}
				if err := p.BuildID.Scan(c.builds[i]); err != nil {
					c.t.Fatal(err)
				}
			}
			in.Participants = append(in.Participants, p)
		}
	}
	return in
}

// record stores a confirmed game with one screenshot and returns its ID.
func (c court) record(in games.Input) string {
	c.t.Helper()
	return c.recordIn("nba2k27", in)
}

func (c court) recordIn(edition string, in games.Input) string {
	c.t.Helper()
	ctx := c.t.Context()
	var squad, ingestion pgtype.UUID
	if err := squad.Scan(c.squad); err != nil {
		c.t.Fatal(err)
	}
	if err := c.pool.QueryRow(ctx, `WITH u AS (
			INSERT INTO uploads (squad_id, sha256, mime_type, byte_size)
			VALUES ($1, encode(sha256(gen_random_uuid()::text::bytea), 'hex'), 'image/png', 1) RETURNING id),
		i AS (INSERT INTO ingestions (squad_id, edition, kind, status) VALUES ($1, $2, 'game', 'confirmed') RETURNING id),
		x AS (INSERT INTO extractions (ingestion_id, attempt, status, payload, finished_at) SELECT id, 1, 'succeeded', '{}', now() FROM i)
		SELECT id FROM i`, squad, edition).Scan(&ingestion); err != nil {
		c.t.Fatal(err)
	}
	c.exec(`INSERT INTO ingestion_uploads (ingestion_id, upload_id, squad_id, ordinal)
		SELECT $1, u.id, $2, 1 FROM uploads u WHERE NOT EXISTS (SELECT 1 FROM ingestion_uploads x WHERE x.upload_id = u.id)`, ingestion, squad)
	g, err := games.Create(ctx, db.New(c.pool), squad, ingestion, edition, in)
	if err != nil {
		c.t.Fatal(err)
	}
	return g.ID.String()
}

func (c court) correction(revision int, reason string, in games.Input, accepted ...string) string {
	c.t.Helper()
	b, err := json.Marshal(map[string]any{"revision": revision, "reason": reason, "game": in, "acknowledged_warnings": accepted})
	if err != nil {
		c.t.Fatal(err)
	}
	return string(b)
}

func TestListGames(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	win, loss := c.record(c.input(60, 50)), c.record(c.input(40, 50))
	swapped := c.input(70, 50)
	a, b := &swapped.Participants[0], &swapped.Participants[1]
	a.PositionPlayed, b.PositionPlayed = b.PositionPlayed, a.PositionPlayed // P0 plays SG with a PG build
	odd := c.record(swapped)
	voided := c.record(c.input(80, 50))
	c.do("POST", c.path+"/"+voided+"/void", `{"reason":"Wrong game"}`, 200)
	c.exec("UPDATE games SET created_at = '2027-01-01'") // the same moment

	list := func(query string) string {
		t.Helper()
		var names []string
		for _, item := range c.do("GET", c.path+query, "", 200)["items"].([]any) {
			names = append(names, map[string]string{win: "win", loss: "loss", odd: "odd", voided: "voided"}[item.(map[string]any)["id"].(string)])
		}
		return strings.Join(names, " ")
	}
	p0, b0, p1 := c.players[0], c.builds[0], c.players[1]
	for query, want := range map[string]string{
		"":                                  "odd loss win",
		"?include_voided=true":              "voided odd loss win",
		"?limit=2":                          "odd loss",
		"?limit=2&offset=2":                 "win",
		"?result=win":                       "odd win",
		"?result=loss&player_id=" + p0:      "loss",
		"?player_id=" + p0 + "&position=SG": "odd",
		"?player_id=" + p0 + "&position=PG&result=win": "win",
		"?player_id=" + p0 + "&build_id=" + b0:         "odd loss win",
		"?player_id=" + p1 + "&build_id=" + b0:         "", // not on the same row
		"?build_id=" + b0 + "&position=SG":             "odd",
		"?position=C":                                  "", // only the AI player
		"?edition=nba2k27":                             "odd loss win",
		"?edition=nba2k26":                             "",
	} {
		if got := list(query); got != want {
			t.Errorf("%q: got %q, want %q", query, got, want)
		}
	}
	if got := c.do("GET", c.path+"?limit=1", "", 200)["total"]; got != 3.0 {
		t.Errorf("total %v", got)
	}
	if got := fields(c.do("GET", c.path+"?result=draw&position=G", "", 422)); got != "result,position" {
		t.Errorf("bad filters reported as %s", got)
	}
	if got := fields(c.do("GET", c.path+"?player_id=x&include_voided=maybe", "", 422)); got != "player_id,include_voided" {
		t.Errorf("bad filters reported as %s", got)
	}

	game := c.do("GET", c.path+"/"+win, "", 200)
	row := game["participants"].([]any)[0].(map[string]any)
	stats := row["stats"].(map[string]any)
	if v, sent := stats["reb"]; !sent || v != nil || stats["pts"] != 0.0 {
		t.Errorf("statistics %v", stats)
	}
	if row["player_name"] != "P0" || row["build_nickname"] != "Main" || len(game["upload_ids"].([]any)) != 1 || game["revision"] != 1.0 {
		t.Errorf("game %v", game)
	}
	other := c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	c.do("GET", "/squads/"+other+"/games/"+win, "", 404)
	if got := c.do("GET", "/squads/"+other+"/games", "", 200); got["total"] != 0.0 || len(got["items"].([]any)) != 0 {
		t.Errorf("another squad sees %v", got)
	}
	c.do("GET", "/squads/"+win+"/games", "", 404)
}

func TestCorrectGame(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	id := c.record(c.input(60, 50))
	game := c.path + "/" + id
	evidence := func() (s string) {
		t.Helper()
		if err := c.pool.QueryRow(t.Context(), `SELECT (SELECT jsonb_agg(x)::text FROM extractions x) || (SELECT jsonb_agg(u)::text FROM uploads u)
			|| (SELECT jsonb_agg(i)::text FROM ingestions i)`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before, original := evidence(), c.do("GET", game, "", 200)
	revision := c.count("SELECT data_revision FROM squads WHERE id = $1", c.squad)

	// Another build for P0, P1 and P2 change places, and a corrected number.
	in := c.input(60, 50)
	if err := in.Participants[0].BuildID.Scan(c.build(c.players[0], "Second", "C")); err != nil {
		t.Fatal(err)
	}
	a, b := &in.Participants[1], &in.Participants[2]
	a.PlayerID, b.PlayerID, a.BuildID, b.BuildID = b.PlayerID, a.PlayerID, b.BuildID, a.BuildID
	fouledOut := games.FouledOut
	b.LeftEarly = &fouledOut // while the same request swaps the players
	points := int16(12)
	in.Participants[0].Stats.Pts = &points

	c.do("PUT", game, c.correction(1, " ", in), 422)
	c.do("PUT", game, strings.Replace(c.correction(1, "Typo", in), `"revision":1`, `"revision":null`, 1), 422)
	if got := c.do("PUT", game, c.correction(7, "Typo", in), 409); got["type"] != "revision_conflict" {
		t.Errorf("stale revision: %v", got)
	}
	bad := c.input(60, 50)
	bad.Participants[0].BuildID = pgtype.UUID{}
	if got := fields(c.do("PUT", game, c.correction(1, "Typo", bad), 422)); got != "participants[0].build_id" {
		t.Errorf("missing build reported as %s", got)
	}

	after := c.do("PUT", game, c.correction(1, "Wrong build", in), 200)
	if after["id"] != id || after["revision"] != 2.0 {
		t.Errorf("corrected %v", after)
	}
	for i, p := range after["participants"].([]any) {
		if p.(map[string]any)["id"] != original["participants"].([]any)[i].(map[string]any)["id"] {
			t.Errorf("row %d got another ID", i)
		}
	}
	if evidence() != before {
		t.Error("the evidence changed")
	}
	if now := c.count("SELECT data_revision FROM squads WHERE id = $1", c.squad); now <= revision {
		t.Errorf("data revision %d after %d", now, revision)
	}
	events := c.do("GET", game+"/history", "", 200)["items"].([]any)
	last := events[len(events)-1].(map[string]any)
	if got := fmt.Sprint(last["changes"]); last["reason"] != "Wrong build" || got != "[map[after:Second before:Main field:ours[1].build_nickname] "+
		"map[after:12 before:0 field:ours[1].stats.pts] map[after:P2 before:P1 field:ours[2].player_name] map[after:fouled_out before:<nil> field:ours[3].left_early] map[after:P1 before:P2 field:ours[3].player_name]]" {
		t.Errorf("history %v", last)
	}

	// A removed row takes its defensive assignment with it, but only after a warning.
	c.exec(`INSERT INTO defensive_assignments (game_id, defender_participant_id, opponent_participant_id, status)
		SELECT d.game_id, d.id, o.id, 'confirmed' FROM game_participants d JOIN game_participants o USING (game_id)
		WHERE d.side = 'ours' AND d.slot = 1 AND o.side = 'opponent' AND o.slot IN (1, 5)`)
	in.Participants = in.Participants[:9]
	if got := c.do("PUT", game, c.correction(2, "Only four", in, "participants:not_five_opponent"), 422); got["type"] != "unacknowledged_warnings" ||
		got["errors"].([]any)[0].(map[string]any)["code"] != "removes_assignments" {
		t.Errorf("got %v", got)
	}
	c.do("PUT", game, c.correction(2, "Only four", in, "participants:not_five_opponent", "participants:removes_assignments"), 200)
	if n := c.count("SELECT count(*) FROM defensive_assignments"); n != 1 {
		t.Errorf("%d assignments are left, want the one of the row that stayed", n)
	}

	// It cannot become a copy of another game.
	other := c.input(61, 50)
	c.record(other)
	if got := c.do("PUT", game, c.correction(3, "Typo", other), 409); got["type"] != "duplicate_game" {
		t.Errorf("got %v", got)
	}
}

func TestVoidGame(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	in := c.input(60, 50)
	id := c.record(in)
	game := c.path + "/" + id

	if got := fields(c.do("POST", game+"/void", `{"reason":""}`, 422)); got != "reason" {
		t.Errorf("got %s", got)
	}
	c.do("POST", game+"/restore", `{"reason":"Oops"}`, 409)
	if got := c.do("POST", game+"/void", `{"reason":"Not ours"}`, 200); got["voided_at"] == nil {
		t.Errorf("voided %v", got)
	}
	c.do("POST", game+"/void", `{"reason":"Again"}`, 409)
	c.do("PUT", game, c.correction(2, "Typo", in), 409)

	// The same game was recorded again, so only one of them may count.
	second := c.path + "/" + c.record(in)
	if got := c.do("POST", game+"/restore", `{"reason":"Oops"}`, 409); got["type"] != "duplicate_game" {
		t.Errorf("got %v", got)
	}
	c.do("POST", second+"/void", `{"reason":"Copy"}`, 200)
	if got := c.do("POST", game+"/restore", `{"reason":"Was ours"}`, 200); got["voided_at"] != nil {
		t.Errorf("restored %v", got)
	}
	points := int16(9)
	in.Participants[0].Stats.Pts = &points
	c.do("PUT", game, c.correction(3, "Typo", in), 200)

	var got []string
	for _, e := range c.do("GET", game+"/history", "", 200)["items"].([]any) {
		got = append(got, fmt.Sprint(e.(map[string]any)["action"], ":", e.(map[string]any)["reason"]))
	}
	if want := "confirmed:<nil> voided:Not ours restored:Was ours corrected:Typo"; strings.Join(got, " ") != want {
		t.Errorf("history %v", got)
	}
	c.do("DELETE", game, "", 404)
	other := c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	c.do("POST", "/squads/"+other+"/games/"+id+"/void", `{"reason":"Mine"}`, 404)
	c.do("GET", "/squads/"+other+"/games/"+id+"/history", "", 404)
}
