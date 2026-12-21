package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

func TestGameOfSides(t *testing.T) {
	t.Parallel()
	side := func(s string) vision.Team {
		score := len(s)
		team := vision.Team{Players: make([]vision.Row, 5), Score: vision.Field[int]{Value: &score}}
		if s != "" {
			team.Side.Value = &s
		}
		return team
	}
	for name, tc := range map[string]struct {
		top, bottom string
		first       string
		known       bool
	}{
		"ours first":     {"ours", "opponent", "ours", true},
		"ours below":     {"opponent", "ours", "opponent", true},
		"top unread":     {"", "ours", "opponent", true},
		"both unread":    {"", "", "ours", false},
		"both look ours": {"ours", "ours", "ours", false},
	} {
		in, _, known := gameOf(vision.GamePayload{Teams: []vision.Team{side(tc.top), side(tc.bottom)}})
		if known != tc.known || in.Participants[0].Side != tc.first || in.Participants[5].Side == tc.first || *in.Participants[6].PositionPlayed != "SG" {
			t.Errorf("%s: known %v, first %s", name, known, in.Participants[0].Side)
		}
	}
	if in, _, _ := gameOf(vision.GamePayload{}); in.Participants == nil || in.OurScore != nil {
		t.Errorf("nothing read: %+v", in)
	}
}

// squadOf registers the four people in the fixture, each with one build at the position they play.
func (e env) squadOf() (players, builds []pgtype.UUID) {
	e.t.Helper()
	for i, tag := range []string{"Guard_One", "Guard_Two", "Wing_Three", "Big_Four"} {
		player := e.player(tag)
		e.exec("INSERT INTO player_gamertags (player_id, gamertag) VALUES ($1, $2)", player, tag)
		e.exec("INSERT INTO squad_memberships (squad_id, player_id) VALUES ($1, $2)", e.squad, player)
		var build pgtype.UUID
		e.scan(&build, "INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k27', 'Main', $2) RETURNING id",
			player, []string{"PG", "SG", "PF", "C"}[i])
		players, builds = append(players, player), append(builds, build)
	}
	return players, builds
}

func (e env) reviewedGame(svc *Service, scenario string, image int) Ingestion {
	e.t.Helper()
	f := picture(e.t, image)
	f.Name = fmt.Sprintf("NBA 2K27 (XBOX Series X_S)-2026_12_20-05_36_%02d.png", image) // as Xbox names it, in UTC
	ing, err := svc.Create(e.t.Context(), e.squad, "game", "nba2k27", []File{f})
	if err != nil {
		e.t.Fatal(err)
	}
	e.drain(e.fake(scenario))
	if ing, err = svc.Get(e.t.Context(), e.squad, ing.ID); err != nil {
		e.t.Fatal(err)
	}
	return ing
}

func codes(findings []fault.Finding) []string {
	out := []string{}
	for _, f := range findings {
		out = append(out, f.Field.Field+":"+f.Code)
	}
	return out
}

func TestConfirmGame(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	players, builds := e.squadOf()
	ing := e.reviewedGame(svc, "success", 1)

	// Exact gamertags name the players, but position alone does not choose a build.
	draft := ing.Draft.(*games.Input)
	ours := []int{0, 1, 3, 4}
	for i, row := range ours {
		p := draft.Participants[row]
		if p.PlayerID != players[i] || p.BuildID.Valid || ing.Suggestions[row].Build.Confidence != "low" {
			t.Errorf("row %d: %+v, %+v", row, p, ing.Suggestions[row].Build)
		}
	}
	if !draft.Participants[2].IsAI || draft.Participants[2].PlayerID.Valid || ing.Suggestions[2].Match.Status != "ai" || *draft.Participants[2].Stats.Pts != 8 {
		t.Errorf("the AI row is %+v", draft.Participants[2])
	}
	if *draft.OurScore != 68 || *draft.Result != "win" || len(draft.Quarters.Ours) != 4 || *draft.TeamStats.Ours.Reb != 32 {
		t.Errorf("draft %+v", draft)
	}
	_, err := svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(0)})
	e.wantFault("builds missing", err, fault.Validation,
		"participants[0].build_id,participants[1].build_id,participants[3].build_id,participants[4].build_id")

	for i, row := range ours {
		draft.Participants[row].BuildID = builds[i]
	}
	draft.Participants[9].Stats.Ast = nil
	if ing, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(draft)}); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(ing.Changes); got != "[{participants[9].stats.ast 0 <nil>}]" {
		t.Errorf("changes %s", got)
	}
	if got := codes(ing.Findings); len(got) != 0 {
		t.Errorf("findings %v", got)
	}
	if _, err := svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(1), json.RawMessage(`{"nickname":"x"}`)}); err == nil {
		t.Error("a build draft was saved for a game")
	}

	// Two confirms at once make one game, and nothing existed before.
	if n := e.number("SELECT count(*) FROM games"); n != 0 {
		t.Fatalf("%d games before confirming", n)
	}
	var wg sync.WaitGroup
	recorded := make([]games.Game, 3)
	for i := range recorded {
		wg.Go(func() {
			v, err := svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(1)})
			if err != nil {
				t.Error(err)
				return
			}
			recorded[i] = v.(games.Game)
		})
	}
	wg.Wait()
	g := recorded[0]
	if g.ID != recorded[1].ID || g.ID != recorded[2].ID || e.number("SELECT count(*) FROM games") != 1 {
		t.Error("confirming at the same moment made several games")
	}
	if len(g.Participants) != 10 || *g.Participants[0].PlayerName != "Guard_One" || *g.Participants[0].BuildNickname != "Main" ||
		*g.Participants[0].Grade != "A" || g.Participants[9].Stats.Ast != nil || *g.Participants[0].Stats.Blk != 0 ||
		*g.TeamStats.Opponent.Pts != 61 || *g.Quarters.Ours[0] != 20 || g.IngestionID != ing.ID ||
		g.PlayedAt == nil || !g.PlayedAt.Equal(time.Date(2026, 12, 20, 5, 36, 1, 0, time.UTC)) {
		t.Errorf("recorded %+v", g)
	}
	if n := e.number("SELECT count(*) FROM audit_log WHERE entity_type = 'game' AND action = 'confirmed' AND squad_id = $1", e.squad); n != 1 {
		t.Errorf("%d audit entries", n)
	}
	if ing, err = svc.Get(ctx, e.squad, ing.ID); err != nil || ing.GameID != g.ID || len(ing.Duplicates) != 0 {
		t.Errorf("confirmed ingestion %+v, %v", ing, err)
	}

	// The recorded game is evidence for the next one. Another screenshot of the same game is only similar,
	// because one value was changed by hand; without changes to gamertags and points it is the same.
	again := e.reviewedGame(svc, "success", 2)
	if s := again.Suggestions[0].Build; s.Confidence != "medium" || s.BuildID != builds[0] || again.Draft.(*games.Input).Participants[0].BuildID != builds[0] {
		t.Errorf("suggestion %+v", s)
	}
	if len(again.Duplicates) != 1 || !again.Duplicates[0].Exact || again.Duplicates[0].GameID != g.ID {
		t.Errorf("duplicates %+v", again.Duplicates)
	}
	_, err = svc.Confirm(ctx, e.squad, again.ID, Confirmation{Revision: rev(0)})
	e.wantFault("same game", err, fault.DuplicateGame, "")

	// With one unread value it might be the same, so it warns.
	almost := again.Draft.(*games.Input)
	almost.Participants[7].Gamertag = nil
	if again, err = svc.SaveDraft(ctx, e.squad, again.ID, DraftUpdate{rev(0), raw(almost)}); err != nil || strings.Join(codes(again.Findings), ",") != "our_score:likely_duplicate" {
		t.Errorf("findings %v, %v", codes(again.Findings), err)
	}
	_, err = svc.Confirm(ctx, e.squad, again.ID, Confirmation{Revision: rev(1)})
	e.wantFault("unaccepted", err, fault.Unacknowledged, "our_score")

	// A voided game does not block, and a rematch with another score is fine.
	e.exec("UPDATE games SET voided_at = now()")
	if again, err = svc.Get(ctx, e.squad, again.ID); err != nil || len(again.Findings) != 0 {
		t.Errorf("voided: %v, %v", codes(again.Findings), err)
	}
}

func TestFailedGameConfirmLeavesNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	ing := e.reviewedGame(svc, "partial", 1)
	if got := strings.Join(codes(ing.Findings), ","); !strings.Contains(got, "opponent_score:required") || !strings.Contains(got, "result:required") {
		t.Errorf("findings %s", got)
	}
	draft := ing.Draft.(*games.Input)
	score, win := int16(61), "win"
	draft.OpponentScore, draft.Result = &score, &win
	if _, err := svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(draft)}); err != nil {
		t.Fatal(err)
	}
	// The last insert fails.
	e.exec("ALTER TABLE game_team_stats ADD CONSTRAINT broken CHECK (side <> 'opponent')")
	if _, err := svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(1)}); err == nil {
		t.Fatal("confirmed")
	}
	if n := e.number("SELECT (SELECT count(*) FROM games) + (SELECT count(*) FROM game_participants) + (SELECT count(*) FROM audit_log)"); n != 0 {
		t.Errorf("%d rows were left", n)
	}
	e.want(ing.ID, "needs_review:succeeded")
}

func TestConflictsOfScreenshotsBecomeWarnings(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	ing, err := svc.Create(ctx, e.squad, "game", "nba2k27", []File{picture(t, 1)})
	if err != nil {
		t.Fatal(err)
	}
	e.drain(e.worker(extractorFunc(func(context.Context, vision.Request) (vision.Response, error) {
		rows := make([]vision.Row, 5)
		b, err := json.Marshal(map[string]any{
			"teams":     []map[string]any{team(rows), team(rows)},
			"conflicts": []vision.Conflict{{Field: "teams[1].players[2].pts", Values: []string{"5", "6"}}},
		})
		return vision.Response{Payload: b}, err
	})))
	if ing, err = svc.Get(ctx, e.squad, ing.ID); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(codes(ing.Findings), ",")
	if !strings.Contains(got, "participants[7].stats.pts:conflict") || !strings.Contains(got, "participants[4].player_id:no_player") ||
		strings.Contains(got, "participants[5].player_id:no_player") || len(ing.Unsure) != 10 || ing.Unsure[0] != "participants[0].gamertag" || !strings.Contains(got, "participants:side_unread") {
		t.Errorf("findings %s, error %v", got, ing.Extraction.Error)
	}
}

// team is one unread box-score table.
func team(rows []vision.Row) map[string]any {
	unread := map[string]any{"value": nil, "confidence": "low"}
	row := map[string]any{"gamertag": map[string]any{"value": "Who", "confidence": "low"}, "grade": unread}
	for name := range rows[0].Counts() {
		row[name] = unread
	}
	players := make([]any, len(rows))
	for i := range players {
		players[i] = row
	}
	return map[string]any{"side": unread, "score": unread, "quarters": []any{}, "players": players, "total": row}
}

func TestExtractAgain(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	ing := e.reviewedGame(svc, "refused", 1)
	if ing.Draft != nil || ing.Status != failed {
		t.Fatalf("got %+v", ing)
	}
	// Continue by hand, then read again without losing the edit.
	name := "Rivals"
	if _, err := svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(games.Input{OpponentName: &name})}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Extract(ctx, e.squad, ing.ID, Retry{}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Extract(ctx, e.squad, ing.ID, Retry{})
	e.wantFault("second retry", err, fault.InvalidState, "")
	e.drain(e.fake("success"))
	e.want(ing.ID, "needs_review:failed,succeeded")
	if ing, err = svc.Get(ctx, e.squad, ing.ID); err != nil || *ing.Draft.(*games.Input).OpponentName != name || len(ing.Changes) == 0 {
		t.Errorf("the edit was lost: %+v, %v", ing.Draft, err)
	}

	if _, err := svc.Extract(ctx, e.squad, ing.ID, Retry{ReplaceDraft: true}); err != nil {
		t.Fatal(err)
	}
	e.drain(e.fake("success"))
	if ing, err = svc.Get(ctx, e.squad, ing.ID); err != nil || ing.Draft.(*games.Input).OpponentName != nil || ing.Revision != 2 {
		t.Errorf("the draft was not replaced: %+v, %v", ing, err)
	}
	if n := e.number("SELECT count(*) FROM ingestions"); n != 1 {
		t.Errorf("%d ingestions", n)
	}
	e.exec("UPDATE ingestions SET status = 'confirmed'")
	_, err = svc.Extract(ctx, e.squad, ing.ID, Retry{})
	e.wantFault("retry after confirm", err, fault.InvalidState, "")
}

func TestMisreadAndCroppedBoxScores(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	svc := NewService(e.pool, e.store)
	players, _ := e.squadOf()
	misread := e.reviewedGame(svc, "misread", 1)
	if m := misread.Suggestions[0].Match; m.Status != "similar" || m.PlayerID.Valid || len(m.Candidates) != 1 || m.Candidates[0].PlayerID != players[0] {
		t.Errorf("a misread gamertag gave %+v", m)
	}
	got := strings.Join(codes(misread.Findings), ",")
	for _, want := range []string{"participants[0].player_id:no_player", "participants[1].stats.fgm:made_exceeds_attempted",
		"participants[3].stats.pts:points_differ", "team_stats.ours.pts:sum_differs"} {
		if !strings.Contains(got, want) {
			t.Errorf("%s is not in %s", want, got)
		}
	}

	cropped := e.reviewedGame(svc, "cropped", 2)
	last := cropped.Draft.(*games.Input).Participants[9]
	if last.Gamertag != nil || last.Stats != (games.StatLine{}) {
		t.Errorf("the row outside the picture is %+v", last)
	}
	for _, f := range cropped.Findings {
		if !strings.HasSuffix(f.Field.Field, ".build_id") && f.Code != "likely_duplicate" {
			t.Errorf("missing values gave %+v", f)
		}
	}
}
