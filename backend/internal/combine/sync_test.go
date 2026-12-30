package combine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// computer is one installation of the app.
type computer struct {
	Options
	store  *uploads.Store
	squad  pgtype.UUID
	people []players.Player // PG and C
	own    []builds.Build
}

func newRemote(t *testing.T) string {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "remote.git")
	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "--bare", "-b", "main", remote).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return remote
}

func newComputer(t *testing.T, remote string) *computer {
	t.Helper()
	pool, dir := dbtest.New(t), t.TempDir()
	return &computer{Options: Options{Pool: pool, Repo: remote, Dir: filepath.Join(dir, "sync"), Uploads: filepath.Join(dir, "uploads"), Password: "secret",
		Out: io.Discard, rounds: 1000, Ask: func(q Question) (Side, error) {
			t.Errorf("asked %+v", q)
			return 0, errors.New("nobody answers")
		}}, store: uploads.NewStore(pool, filepath.Join(dir, "uploads"))}
}

func (c *computer) sync(t *testing.T) {
	t.Helper()
	if err := Run(t.Context(), c.Options); err != nil {
		t.Fatal(err)
	}
}

func (c *computer) state(t *testing.T) (s State) {
	t.Helper()
	if err := pgx.BeginFunc(t.Context(), c.Pool, func(tx pgx.Tx) (err error) {
		s, err = read(t.Context(), tx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return s
}

// fill makes a squad with two players and their builds.
func (c *computer) fill(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	squadService := squads.NewService(c.Pool)
	c.squad = must[squads.Squad](t)(squadService.Create(ctx, "Ünit")).ID
	must[squads.Goal](t)(squadService.AddGoal(ctx, c.squad, squads.GoalChanges{Metric: ptr("turnovers"), Direction: ptr("at_most"), Target: ptr(9.0)}))
	for _, position := range []string{"PG", "C"} {
		p := must[players.Player](t)(players.NewService(c.Pool).Create(ctx, players.NewPlayer{DisplayName: "P" + position, NewGamertag: players.NewGamertag{Gamertag: "Tag_" + position}}))
		must[squads.Member](t)(squadService.AddMember(ctx, c.squad, p.ID))
		c.people, c.own = append(c.people, p), append(c.own, c.build(t, p.ID, "Main", position))
	}
}

func (c *computer) build(t *testing.T, player pgtype.UUID, nickname, position string) builds.Build {
	t.Helper()
	var in builds.NewBuild
	if err := json.Unmarshal([]byte(`{"edition": "nba2k27", "nickname": "`+nickname+`", "position": "`+position+`", "overall": 90, "attributes": {"steal": 80}}`), &in); err != nil {
		t.Fatal(err)
	}
	return must[builds.Build](t)(builds.NewService(c.Pool).Create(t.Context(), player, in))
}

func picture(t *testing.T, shade int16) []byte {
	t.Helper()
	img := image.NewGray16(image.Rect(0, 0, 2, 2))
	img.SetGray16(0, 0, color.Gray16{Y: uint16(shade)}) //nolint:gosec // a small number
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func (c *computer) input(score int16) games.Input {
	in := games.Input{OurScore: &score, OpponentScore: ptr(int16(40)), Result: ptr("win"), Quarters: games.Sides[[]*int16]{Ours: []*int16{ptr(int16(20)), nil}}}
	for i, position := range []string{"PG", "C"} {
		in.Participants = append(in.Participants,
			games.Participant{Side: "ours", Slot: int16(i + 1), Gamertag: ptr("Tag_" + position), PlayerID: c.people[i].ID, BuildID: c.own[i].ID, //nolint:gosec // at most 2
				PositionPlayed: ptr(position), LeftEarly: ptr(games.GradedOut), Grade: ptr("A-"), Stats: games.StatLine{Pts: ptr(int16(10 + i)), Reb: ptr(int16(0))}}, //nolint:gosec // small
			games.Participant{Side: "opponent", Slot: int16(i + 1), Gamertag: ptr("Them_" + position), PositionPlayed: ptr(position), //nolint:gosec // at most 2
				Stats: games.StatLine{Pts: ptr(int16(5))}})
	}
	in.TeamStats.Ours = games.StatLine{Pts: &score}
	return in
}

// game records a game with a screenshot, as confirming an import does.
func (c *computer) game(t *testing.T, score int16, file string) (g games.Game) {
	t.Helper()
	ctx := t.Context()
	if err := pgx.BeginFunc(ctx, c.Pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		upload, err := c.store.Save(ctx, q, c.squad, file, bytes.NewReader(picture(t, score)))
		if err != nil {
			return err
		}
		var ingestion pgtype.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO ingestions (squad_id, edition, kind, status, draft, revision)
			VALUES ($1, 'nba2k27', 'game', 'confirmed', '{"note": "<draft>"}', 2) RETURNING id`, c.squad).Scan(&ingestion); err != nil {
			return err
		}
		if err := q.InsertIngestionUpload(ctx, db.InsertIngestionUploadParams{IngestionID: ingestion, UploadID: upload.ID, SquadID: c.squad, Ordinal: 1}); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO extractions (ingestion_id, attempt, status, payload, finished_at) VALUES ($1, 1, 'succeeded', '{"matchups": []}', now())`, ingestion); err != nil {
			return err
		}
		g, err = games.Create(ctx, q, c.squad, ingestion, "nba2k27", c.input(score))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return g
}

func (c *computer) correct(t *testing.T, g games.Game, fn func(*games.Input)) games.Game {
	t.Helper()
	service := games.NewService(c.Pool)
	now := must[games.Game](t)(service.Get(t.Context(), c.squad, g.ID))
	in := c.input(*now.OurScore)
	fn(&in)
	return must[games.Game](t)(service.Correct(t.Context(), c.squad, g.ID, games.Correction{Revision: &now.Revision, Reason: "Typo", Game: in,
		AcknowledgedWarnings: []string{"participants:not_five_ours", "participants:not_five_opponent", "our_score:likely_duplicate"}}))
}

// equal checks that computers hold the same data, that lineups fit and that every screenshot is there.
func equal(t *testing.T, list ...*computer) {
	t.Helper()
	first := list[0].state(t)
	for i, c := range list {
		for _, d := range games.Diff(games.Flatten(plain(first)), games.Flatten(plain(c.state(t)))) {
			t.Errorf("computer %d differs: %+v", i, d)
		}
		if problems, _, err := lineups.Check(t.Context(), c.Pool, false); err != nil || len(problems) > 0 {
			t.Errorf("computer %d: lineups: %v, %v", i, problems, err)
		}
		if problems, n, err := c.store.Check(t.Context()); err != nil || len(problems) > 0 || n < len(first.Screenshots) {
			t.Errorf("computer %d: %d screenshots: %v, %v", i, n, problems, err)
		}
	}
}

func commits(t *testing.T, remote string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", "--git-dir", remote, "rev-list", "--count", "--all").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// pair returns two computers with the same data.
func pair(t *testing.T) (a, b *computer, remote string) {
	t.Helper()
	remote = newRemote(t)
	a, b = newComputer(t, remote), newComputer(t, remote)
	a.fill(t)
	a.sync(t)
	b.sync(t)
	b.squad, b.people, b.own = a.squad, a.people, a.own
	return a, b, remote
}

func TestSync(t *testing.T) {
	t.Parallel()
	a, b, remote := pair(t)
	equal(t, a, b)

	first := a.game(t, 61, "a.png")
	second := b.game(t, 62, "b.png")
	b.game(t, 63, "NBA 2K27-2026_12_20-05_36_01.png")
	at := map[string]pgtype.UUID{}
	for _, p := range second.Participants {
		at[p.Side+*p.PositionPlayed] = p.ID
	}
	must[matchups.Assignments](t)(matchups.NewService(b.Pool).Replace(t.Context(), b.squad, second.ID, matchups.Update{GameRevision: &second.Revision,
		Entries: []matchups.Entry{{ParticipantID: at["oursPG"], Status: "confirmed", OpponentIDs: []pgtype.UUID{at["opponentC"], at["opponentPG"]}},
			{ParticipantID: at["oursC"], Status: "unavailable"}}}))
	// An unfinished import stays where it is.
	if _, err := b.Pool.Exec(t.Context(), "INSERT INTO ingestions (squad_id, edition, kind) VALUES ($1, 'nba2k27', 'game')", b.squad); err != nil {
		t.Fatal(err)
	}
	a.sync(t)
	b.sync(t)
	a.sync(t)
	equal(t, a, b)
	if s := a.state(t); len(s.Games) != 3 || len(s.Screenshots) != 3 || len(s.Imports) != 3 {
		t.Errorf("got %d games, %d screenshots, %d imports", len(s.Games), len(s.Screenshots), len(s.Imports))
	}
	// A correction and a void travel with their history. Rows can swap players.
	b.correct(t, first, func(in *games.Input) {
		in.Participants[0].PlayerID, in.Participants[2].PlayerID = in.Participants[2].PlayerID, in.Participants[0].PlayerID
		in.Participants[0].BuildID, in.Participants[2].BuildID = in.Participants[2].BuildID, in.Participants[0].BuildID
		in.Participants = in.Participants[:3]
	})
	must[games.Game](t)(games.NewService(b.Pool).Void(t.Context(), b.squad, second.ID, games.Reason{Reason: "Wrong"}))
	b.sync(t)
	a.sync(t)
	equal(t, a, b)
	if h := must[[]games.Event](t)(games.NewService(a.Pool).History(t.Context(), a.squad, first.ID)); len(h) != 2 || len(h[1].Changes) == 0 {
		t.Errorf("got history %+v", h)
	}
	// Nothing new makes no new version.
	before := commits(t, remote)
	a.sync(t)
	b.sync(t)
	if after := commits(t, remote); after != before {
		t.Errorf("%s versions became %s", before, after)
	}
	// What leaves the computer cannot be read.
	r := must[*repo](t)(openRepo(t.Context(), a.Dir, remote))
	head := must[string](t)(r.fetch(t.Context()))
	for name := range must[map[string]bool](t)(r.names(t.Context(), head)) {
		file := must[[]byte](t)(r.file(t.Context(), head, name))
		if bytes.Contains(file, []byte("Tag_PG")) || bytes.HasPrefix(file, []byte("\x89PNG")) || bytes.HasPrefix(file, []byte("\x1f\x8b")) {
			t.Errorf("%s is not encrypted", name)
		}
	}
}

func TestSyncAsksAndSettles(t *testing.T) {
	t.Parallel()
	a, b, _ := pair(t)
	g := a.game(t, 61, "a.png")
	a.sync(t)
	b.sync(t)
	name := func(c *computer, s string) { c.correct(t, g, func(in *games.Input) { in.OpponentName = &s }) }
	name(a, "From A")
	name(b, "From B")
	a.sync(t)
	b.Ask = func(Question) (Side, error) { return 0, errors.New("the person left") }
	before := encode(b.state(t))
	if err := Run(t.Context(), b.Options); err == nil || encode(b.state(t)) != before {
		t.Errorf("a question without an answer changed something: %v", err)
	}
	asked := 0
	b.Ask = func(q Question) (Side, error) {
		asked++
		if len(q.Changes) != 1 || q.Changes[0] != (games.Change{Field: "opponent_name", Before: "From B", After: "From A"}) {
			t.Errorf("got %+v", q)
		}
		a.game(t, 64, "late.png") // meanwhile the other computer is faster
		a.sync(t)
		return Here, nil
	}
	b.sync(t)
	a.sync(t)
	equal(t, a, b)
	s := a.state(t)
	if asked != 1 || len(s.Games) != 2 || *s.Games[0].OpponentName != "From B" {
		t.Errorf("asked %d times, got %+v", asked, s.Games)
	}

	// The same game and the same build on both count once.
	twin, other := b.build(t, b.people[0].ID, "Lock", "PG"), a.build(t, a.people[0].ID, "lock", "PG")
	b.own, a.own = []builds.Build{twin, b.own[1]}, []builds.Build{other, a.own[1]}
	b.game(t, 65, "one name.png")
	a.game(t, 65, "another name.png")
	b.Ask = nil
	a.sync(t)
	b.sync(t)
	a.sync(t)
	equal(t, a, b)
	s = b.state(t)
	counted, active := 0, 0
	for _, g := range s.Games {
		if *g.OurScore == 65 && g.VoidedAt == nil {
			counted++
		}
		if *g.OurScore == 65 && g.Participants[0].BuildID != twin.ID {
			t.Error("a game was left with the archived twin")
		}
	}
	for _, x := range s.Builds {
		if strings.EqualFold(x.Nickname, "lock") && x.ArchivedAt == nil {
			active++
		}
	}
	if counted != 1 || active != 1 || len(s.Screenshots) != 3 {
		t.Errorf("%d games and %d builds count, %d screenshots", counted, active, len(s.Screenshots))
	}
}

func TestSyncSwapsWhatIsUnique(t *testing.T) {
	t.Parallel()
	a, b, _ := pair(t)
	other := a.build(t, a.people[0].ID, "Lock", "SG")
	a.sync(t)
	b.sync(t)
	rename := func(id pgtype.UUID, name string) {
		var in builds.Changes
		if err := json.Unmarshal([]byte(`{"nickname": "`+name+`"}`), &in); err != nil {
			t.Fatal(err)
		}
		must[builds.Build](t)(builds.NewService(a.Pool).Update(t.Context(), id, in))
	}
	rename(other.ID, "Later")
	rename(a.own[0].ID, "Lock")
	rename(other.ID, "Main")
	service := players.NewService(a.Pool)
	must[players.Player](t)(service.SetGamertag(t.Context(), a.people[0].ID, players.NewGamertag{Gamertag: "Fresh"}))
	must[players.Player](t)(service.SetGamertag(t.Context(), a.people[0].ID, players.NewGamertag{Gamertag: "TAG_pg"}))
	team := squads.NewService(a.Pool)
	if err := team.EndMembership(t.Context(), a.squad, a.people[1].ID); err != nil {
		t.Fatal(err)
	}
	must[squads.Member](t)(team.AddMember(t.Context(), a.squad, a.people[1].ID))
	a.sync(t)
	b.sync(t)
	equal(t, a, b)
}

func TestSyncFillsEvidence(t *testing.T) {
	t.Parallel()
	remote := newRemote(t)
	a, b := newComputer(t, remote), newComputer(t, remote)
	a.fill(t)
	a.game(t, 61, "a.png")
	// The second computer started from the published copy, which has no screenshots.
	copied := a.state(t)
	copied.Screenshots, copied.Audit = nil, nil
	copied.Imports[0].Screenshots, copied.Imports[0].Readings, copied.Imports[0].Draft = nil, nil, nil
	copied = neat(t, copied)
	if err := pgx.BeginFunc(t.Context(), b.Pool, func(tx pgx.Tx) error {
		_, err := apply(t.Context(), tx, State{}, Plan{Result: copied})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	b.sync(t) // the copy goes first
	a.sync(t)
	b.sync(t)
	equal(t, a, b)
	if s := b.state(t); len(s.Screenshots) != 1 || len(s.Imports[0].Readings) != 1 {
		t.Errorf("got %+v", s.Imports)
	}
}

func TestSyncFailsWithoutLoss(t *testing.T) {
	t.Parallel()
	a, b, remote := pair(t)
	a.game(t, 61, "a.png")
	before, versions := encode(a.state(t)), commits(t, remote)

	wrong := a.Options
	wrong.Password = "other"
	if err := Run(t.Context(), wrong); err == nil || !strings.Contains(err.Error(), "SYNC_PASSWORD") {
		t.Errorf("a wrong password: %v", err)
	}
	// The other computer adds a game, and then the upload of this one fails after the merge.
	b.game(t, 62, "b.png")
	b.sync(t)
	hook := filepath.Join(remote, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil { //nolint:gosec // Git runs it
		t.Fatal(err)
	}
	if err := Run(t.Context(), a.Options); err == nil {
		t.Error("a refused upload succeeded")
	}
	if len(a.state(t).Games) != 2 || encode(a.state(t)) == before || commits(t, remote) == versions {
		t.Error("the merge was lost with the upload")
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	b.sync(t)
	a.sync(t)
	b.sync(t)
	equal(t, a, b)

	// Another repository is never written to.
	r := must[*repo](t)(openRepo(t.Context(), filepath.Join(t.TempDir(), "x"), newRemote(t)))
	if _, err := r.push(t.Context(), "", func(add func(string, []byte) error) error { return add("README.md", []byte("code")) }); err != nil {
		t.Fatal(err)
	}
	foreign := a.Options
	foreign.Repo, foreign.Dir = r.url, filepath.Join(t.TempDir(), "y")
	if err := Run(t.Context(), foreign); err == nil || commits(t, r.url) != "1" {
		t.Errorf("wrote into a repository with something else: %v", err)
	}
}

func TestSyncAfterAnOldBackup(t *testing.T) {
	t.Parallel()
	a, b, remote := pair(t)
	g := a.game(t, 61, "a.png")
	a.sync(t)
	old, commit := a.state(t), must[string](t)(db.New(a.Pool).GetSyncedCommit(t.Context()))
	a.correct(t, g, func(in *games.Input) { in.OpponentName = ptr("Later") })
	a.game(t, 62, "b.png")
	a.sync(t)
	b.sync(t)

	restored := newComputer(t, remote)
	restored.Uploads = a.Uploads
	restored.store = uploads.NewStore(restored.Pool, a.Uploads)
	if err := pgx.BeginFunc(t.Context(), restored.Pool, func(tx pgx.Tx) error {
		if _, err := apply(t.Context(), tx, State{}, Plan{Result: old}); err != nil {
			return err
		}
		return db.New(tx).SetSyncedCommit(context.WithoutCancel(t.Context()), commit)
	}); err != nil {
		t.Fatal(err)
	}
	// In the backup, the second game was still being read.
	if _, err := restored.Pool.Exec(t.Context(), `WITH i AS (INSERT INTO ingestions (id, squad_id, edition, kind, status)
		VALUES ($1, $2, 'nba2k27', 'game', 'extracting') RETURNING id) INSERT INTO extractions (ingestion_id, attempt) SELECT id, 1 FROM i`,
		b.state(t).Games[1].IngestionID, a.squad); err != nil {
		t.Fatal(err)
	}
	restored.sync(t)
	equal(t, restored, b)
}
