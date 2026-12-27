package combine

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
)

func TestMain(m *testing.M) {
	time.Local = time.UTC // as in the command
	os.Exit(m.Run())
}

func ptr[T any](v T) *T { return &v }

func id(n int) (out pgtype.UUID) {
	if err := out.Scan(fmt.Sprintf("00000000-0000-7000-8000-%012d", n)); err != nil {
		panic(err)
	}
	return out
}

func day(n int) time.Time { return time.Date(2026, 12, n, 12, 0, 0, 0, time.UTC) }

const (
	squadN, playerN, buildN = 1, 10, 20
	now                     = 30 // the day of every sync
)

func build(n int, nickname string, created int) builds.Build {
	return builds.Build{ID: id(n), PlayerID: id(playerN), Edition: "nba2k27", Nickname: nickname, Position: "PG", Overall: ptr(int16(90)),
		Attributes: map[string]*int16{"steal": ptr(int16(80)), "block": nil}, CreatedAt: day(created), UpdatedAt: day(created)}
}

func game(n int, score int16, buildID, created int) games.Stored {
	g := games.Game{ID: id(n), SquadID: id(squadN), Edition: "nba2k27", IngestionID: id(n + 1000), Revision: 1, CreatedAt: day(created), UpdatedAt: day(created),
		Input: games.Input{OurScore: &score, OpponentScore: ptr(int16(40)), Result: ptr("win")}}
	g.Participants = []games.Player{
		{ID: id(n + 2000), Participant: games.Participant{Side: "ours", Slot: 1, Gamertag: ptr("Tag"), PlayerID: id(playerN), BuildID: id(buildID),
			PositionPlayed: ptr("PG"), Stats: games.StatLine{Pts: ptr(int16(20)), Ast: ptr(int16(5))}}},
		{ID: id(n + 3000), Participant: games.Participant{Side: "opponent", Slot: 1, Gamertag: ptr("Them"), PositionPlayed: ptr("PG"),
			Stats: games.StatLine{Pts: ptr(int16(9))}}},
	}
	return games.Stored{Game: g}
}

func start(t *testing.T) State {
	t.Helper()
	return neat(t, State{Schema: 14, Squads: []squads.Squad{{ID: id(squadN), Name: "Unit", CreatedAt: day(1), UpdatedAt: day(1)}},
		Players:     []Player{{ID: id(playerN), DisplayName: "P", Gamertag: "tag", CreatedAt: day(1), UpdatedAt: day(1)}},
		Gamertags:   []Gamertag{{id(playerN), "Tag", day(1)}},
		Memberships: []Membership{{id(squadN), id(playerN), day(1), nil}},
		Builds:      []builds.Build{build(buildN, "Main", 1)},
		Games:       []games.Stored{game(100, 50, buildN, 2)},
	})
}

func neat(t *testing.T, s State) State {
	t.Helper()
	out, err := tidy(s)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func text(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// change returns a tidy copy of s after fn.
func change(t *testing.T, s State, fn func(*State)) State {
	t.Helper()
	s = neat(t, s)
	fn(&s)
	return neat(t, s)
}

func merged(t *testing.T, base *State, ours, theirs State, answers Answers) Plan {
	t.Helper()
	p, err := Merge(base, ours, theirs, answers, day(now))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMergeTakesWhatOnlyOneSideChanged(t *testing.T) {
	t.Parallel()
	base := start(t)
	ours := change(t, base, func(s *State) {
		s.Players[0].DisplayName, s.Players[0].UpdatedAt = "New name", day(5)
		s.Games = append(s.Games, game(101, 61, buildN, 5))
	})
	theirs := change(t, base, func(s *State) {
		s.Builds[0].Overall, s.Builds[0].UpdatedAt = ptr(int16(95)), day(6)
		s.Games[0].OpponentName, s.Games[0].Revision, s.Games[0].UpdatedAt = ptr("Foes"), 2, day(6)
		s.Games = append(s.Games, game(102, 62, buildN, 6))
	})
	want := change(t, theirs, func(s *State) {
		s.Players = ours.Players
		s.Games = append(s.Games, game(101, 61, buildN, 5))
	})
	for name, p := range map[string]Plan{"here": merged(t, &base, ours, theirs, nil), "there": merged(t, &base, theirs, ours, nil)} {
		if len(p.Questions)+len(p.Notes) > 0 {
			t.Errorf("%s: asked or noted something: %+v %+v", name, p.Questions, p.Notes)
		}
		for _, c := range games.Diff(games.Flatten(p.Result), games.Flatten(want)) {
			t.Errorf("%s: got %+v", name, c)
		}
		if text(t, p.Result) != text(t, want) {
			t.Errorf("%s: another result", name)
		}
	}
	// Merging again what is already merged changes nothing.
	if again := merged(t, &want, want, want, nil); text(t, again.Result) != text(t, want) {
		t.Error("a second merge changed something")
	}
}

func TestMergeAsksWhenBothChanged(t *testing.T) {
	t.Parallel()
	base := start(t)
	edit := func(name string, on int) State {
		return change(t, base, func(s *State) {
			s.Games[0].OpponentName, s.Games[0].Revision, s.Games[0].UpdatedAt = &name, 2, day(on)
		})
	}
	ours, theirs := edit("Here", 5), edit("There", 6)
	p := merged(t, &base, ours, theirs, nil)
	if len(p.Questions) != 1 {
		t.Fatalf("got %+v", p.Questions)
	}
	question := p.Questions[0]
	if len(question.Changes) != 1 || question.Changes[0] != (games.Change{Field: "opponent_name", Before: "Here", After: "There"}) {
		t.Errorf("got %+v", question)
	}
	for side, want := range map[Side]string{Here: "Here", There: "There"} {
		p := merged(t, &base, ours, theirs, Answers{question.Key: side})
		g := p.Result.Games[0]
		if len(p.Questions) != 0 || *g.OpponentName != want || g.Revision != 3 || !g.UpdatedAt.Equal(day(now)) {
			t.Errorf("%v: got %+v, %+v", side, p.Questions, g)
		}
		if len(p.Notes) != 1 || p.Notes[0].Entity != id(100) || p.Notes[0].Type != "game" || p.Notes[0].Reason == "" {
			t.Errorf("%v: got notes %+v", side, p.Notes)
		}
	}
	// An answer about older versions does not count.
	if p := merged(t, &base, edit("Later", 7), theirs, Answers{question.Key: Here}); len(p.Questions) != 1 {
		t.Error("an old answer was used for a new version")
	}
	// The same change on both sides is no question.
	if p := merged(t, &base, edit("Same", 5), edit("Same", 6), nil); len(p.Questions) != 0 || !p.Result.Games[0].UpdatedAt.Equal(day(6)) {
		t.Errorf("got %+v", p)
	}
}

func imported(t *testing.T, s State) State {
	t.Helper()
	return change(t, s, func(s *State) {
		s.Audit = append(s.Audit,
			AuditEntry{ID: id(9001), EntityType: "game", EntityID: id(100), Action: "imported", After: json.RawMessage(text(t, s.Games[0])), CreatedAt: day(4)},
			AuditEntry{ID: id(9002), EntityType: "build", EntityID: id(buildN), Action: "imported", After: json.RawMessage(text(t, s.Builds[0])), CreatedAt: day(4)},
			AuditEntry{ID: id(9003), EntityType: "player", EntityID: id(playerN), Action: "imported", After: json.RawMessage(text(t, s.Players[0])), CreatedAt: day(4)},
			AuditEntry{ID: id(9004), EntityType: "squad", EntityID: id(squadN), Action: "imported", After: json.RawMessage(`{"squad":` + text(t, s.Squads[0]) + `}`), CreatedAt: day(4)})
	})
}

func TestFirstSyncUsesTheImport(t *testing.T) {
	t.Parallel()
	original := start(t)
	copied := imported(t, original)
	correct := func(s State, name string, on int) State {
		return change(t, s, func(s *State) {
			s.Games[0].OpponentName, s.Games[0].Revision, s.Games[0].UpdatedAt = &name, 2, day(on)
			s.Squads[0].Name, s.Squads[0].UpdatedAt = name, day(on)
		})
	}
	for name, c := range map[string]struct {
		ours, theirs State
		want         string
		questions    int
	}{
		"changed on the copy":     {correct(copied, "New", 5), original, "New", 0},
		"changed on the original": {copied, correct(original, "New", 5), "New", 0},
		"changed on both":         {correct(copied, "A", 5), correct(original, "B", 6), "", 2},
	} {
		for _, p := range []Plan{merged(t, nil, c.ours, c.theirs, nil), merged(t, nil, c.theirs, c.ours, nil)} {
			if len(p.Questions) != c.questions {
				t.Errorf("%s: got questions %+v", name, p.Questions)
			} else if c.questions == 0 && (*p.Result.Games[0].OpponentName != c.want || p.Result.Squads[0].Name != c.want) {
				t.Errorf("%s: got %+v", name, p.Result.Games[0])
			}
		}
	}
	// Matchups and the current gamertag change without touching updated_at, so their audit entries count.
	matchup := change(t, copied, func(s *State) {
		s.Games[0].Assignments = []games.Assignment{{DefenderID: id(2100), OpponentID: id(3100), Status: "confirmed"}}
		s.Audit = append(s.Audit, AuditEntry{ID: id(9100), EntityType: "game_assignments", EntityID: id(100), Action: "replaced", CreatedAt: day(5)})
		s.Gamertags = append(s.Gamertags, Gamertag{id(playerN), "Other", day(5)})
		s.Players[0].Gamertag = "other"
		s.Audit = append(s.Audit, AuditEntry{ID: id(9101), EntityType: "player", EntityID: id(playerN), Action: "gamertag_set", CreatedAt: day(5)})
	})
	for _, p := range []Plan{merged(t, nil, matchup, original, nil), merged(t, nil, original, matchup, nil)} {
		if len(p.Questions) != 0 || len(p.Result.Games[0].Assignments) != 1 || p.Result.Players[0].Gamertag != "other" || len(p.Result.Gamertags) != 2 {
			t.Errorf("got %+v, %+v", p.Questions, p.Result)
		}
	}
	// Without any trace of what a record was, a difference is a question.
	if p := merged(t, nil, correct(original, "A", 5), original, nil); len(p.Questions) != 2 {
		t.Errorf("got %+v", p.Questions)
	}
}

func TestSameGameTwiceCountsOnce(t *testing.T) {
	t.Parallel()
	base := start(t)
	add := func(n, on int, fn func(*games.Stored)) State {
		return change(t, base, func(s *State) {
			g := game(n, 61, buildN, on)
			if fn != nil {
				fn(&g)
			}
			s.Games = append(s.Games, g)
		})
	}
	ours, theirs := add(201, 6, nil), add(202, 5, nil)
	for _, p := range []Plan{merged(t, &base, ours, theirs, nil), merged(t, &base, theirs, ours, nil)} {
		if len(p.Questions) != 0 || len(p.Result.Games) != 3 || p.Result.Games[1].VoidedAt == nil || p.Result.Games[2].VoidedAt != nil {
			t.Fatalf("the older game does not count alone: %+v, %+v", p.Questions, p.Result.Games)
		}
		if n := p.Notes; len(n) != 1 || n[0].Entity != id(201) || n[0].Action != "voided" || p.Result.Games[1].Revision != 2 {
			t.Errorf("got notes %+v", n)
		}
	}
	ours = add(201, 6, func(g *games.Stored) { g.Participants[0].Stats.Ast = ptr(int16(6)) })
	p := merged(t, &base, ours, theirs, nil)
	if len(p.Questions) != 1 || len(p.Questions[0].Changes) != 1 || p.Questions[0].Changes[0].Field != "ours[1].stats.ast" {
		t.Fatalf("got %+v", p.Questions)
	}
	p = merged(t, &base, ours, theirs, Answers{p.Questions[0].Key: Here})
	if len(p.Questions) != 0 || p.Result.Games[1].VoidedAt != nil || p.Result.Games[2].VoidedAt == nil {
		t.Errorf("the chosen game does not count: %+v", p.Result.Games)
	}
	// A misread number gives another fingerprint. That is only pointed out.
	ours = add(201, 6, func(g *games.Stored) { g.Participants[0].Stats.Pts = ptr(int16(21)) })
	if p := merged(t, &base, ours, theirs, nil); len(p.Questions)+len(p.Notes) != 0 || len(p.Warnings) != 1 {
		t.Errorf("got %+v", p.Warnings)
	}
}

func TestIdenticalBuildTwiceBecomesOne(t *testing.T) {
	t.Parallel()
	base := start(t)
	ours := change(t, base, func(s *State) {
		s.Builds = append(s.Builds, build(31, "Lock", 6))
		s.Games = append(s.Games, game(201, 61, 31, 6), game(203, 63, 31, 6))
	})
	theirs := change(t, base, func(s *State) {
		s.Builds = append(s.Builds, build(32, "lock", 5))
		s.Games = append(s.Games, game(202, 61, 32, 5)) // the same game, played with the same build
	})
	p := merged(t, &base, ours, theirs, nil)
	if len(p.Questions) != 0 || p.Result.Builds[1].ArchivedAt == nil || p.Result.Builds[2].ArchivedAt != nil {
		t.Fatalf("got %+v, %+v", p.Questions, p.Result.Builds)
	}
	for _, g := range p.Result.Games[1:] {
		if g.Participants[0].BuildID != id(32) {
			t.Errorf("game %s was left with the twin", g.ID)
		}
	}
	if p.Result.Games[1].VoidedAt == nil || p.Result.Games[2].VoidedAt != nil || p.Result.Games[3].VoidedAt != nil {
		t.Error("the game that was added twice does not count once")
	}
	// The other computer played on with the twin before it heard about it.
	late := change(t, ours, func(s *State) { s.Games = append(s.Games, game(204, 64, 31, 7)) })
	if again := merged(t, &ours, late, p.Result, nil); again.Result.Games[4].Participants[0].BuildID != id(32) {
		t.Error("a later game was left with the twin")
	}
	// Different builds with one name cannot both stay.
	other := change(t, theirs, func(s *State) { s.Builds[1].Position = "C" })
	if _, err := Merge(&base, ours, other, nil, day(now)); err == nil || !strings.Contains(err.Error(), "ock") {
		t.Errorf("got %v", err)
	}
}

func TestMergeRepairsWhatOnlyOneRowCanHave(t *testing.T) {
	t.Parallel()
	base := start(t)
	goal := func(n, on int) Goal {
		return Goal{id(squadN), squads.Goal{ID: id(n), Metric: "assists", Direction: "at_least", Target: 20, CreatedAt: day(on), UpdatedAt: day(on)}}
	}
	rejoin := func(s *State, on int) {
		s.Memberships[0].LeftAt = ptr(day(on))
		s.Memberships = append(s.Memberships, Membership{id(squadN), id(playerN), day(on), nil})
	}
	ours := change(t, base, func(s *State) { s.Goals = []Goal{goal(41, 6)}; rejoin(s, 6) })
	theirs := change(t, base, func(s *State) { s.Goals = []Goal{goal(42, 5)}; rejoin(s, 5) })
	p := merged(t, &base, ours, theirs, nil)
	if g := p.Result.Goals; len(g) != 2 || g[0].ArchivedAt == nil || g[1].ArchivedAt != nil {
		t.Errorf("got goals %+v", g)
	}
	if m := p.Result.Memberships; len(m) != 3 || !m[0].LeftAt.Equal(day(5)) || m[1].LeftAt != nil || m[2].LeftAt == nil {
		t.Errorf("got memberships %+v", m)
	}
	// One gamertag can only belong to one player.
	theirs = change(t, base, func(s *State) {
		s.Players = append(s.Players, Player{ID: id(12), DisplayName: "Twin", Gamertag: "new", CreatedAt: day(5), UpdatedAt: day(5)})
		s.Gamertags = append(s.Gamertags, Gamertag{id(12), "New", day(5)})
	})
	ours = change(t, base, func(s *State) { s.Gamertags = append(s.Gamertags, Gamertag{id(playerN), "NEW", day(6)}) })
	if _, err := Merge(&base, ours, theirs, nil, day(now)); err == nil || !strings.Contains(err.Error(), "NEW") {
		t.Errorf("got %v", err)
	}
}

func TestEvidenceComesFromTheComputerThatHasIt(t *testing.T) {
	t.Parallel()
	hash := strings.Repeat("a", 64)
	stub := Evidence{ID: id(1100), SquadID: id(squadN), Edition: "nba2k27", Kind: "game", CreatedAt: day(2), UpdatedAt: day(2)}
	full := stub
	full.Draft, full.UpdatedAt, full.Screenshots = json.RawMessage(`{"a":1}`), day(3), []string{hash}
	shot := func(name string) Screenshot { return Screenshot{id(squadN), hash, "image/png", 5, &name, day(2)} }
	ours := change(t, start(t), func(s *State) { s.Imports = []Evidence{stub} })
	theirs := change(t, start(t), func(s *State) { s.Imports, s.Screenshots = []Evidence{full}, []Screenshot{shot("there.png")} })
	for _, p := range []Plan{merged(t, nil, ours, theirs, nil), merged(t, nil, theirs, ours, nil)} {
		if len(p.Questions) != 0 || len(p.Result.Imports) != 1 || len(p.Result.Imports[0].Screenshots) != 1 || len(p.Result.Screenshots) != 1 {
			t.Errorf("got %+v", p.Result.Imports)
		}
	}
	// The record of an original never changes, so each computer keeps its own name for the same file.
	ours = change(t, theirs, func(s *State) { s.Screenshots = []Screenshot{shot("here.png")} })
	p := merged(t, nil, ours, theirs, nil)
	if *p.Result.Screenshots[0].OriginalFilename != "here.png" || !same(p.Result, theirs) {
		t.Errorf("got %+v", p.Result.Screenshots)
	}
}

func TestNewerSchemaStops(t *testing.T) {
	t.Parallel()
	ours := start(t)
	theirs := change(t, ours, func(s *State) { s.Schema++ })
	if _, err := Merge(nil, ours, theirs, nil, day(now)); err == nil {
		t.Error("merged data of a newer version")
	}
	if p, err := Merge(nil, theirs, ours, nil, day(now)); err != nil || p.Result.Schema != theirs.Schema {
		t.Errorf("older data was refused: %v", err)
	}
}
