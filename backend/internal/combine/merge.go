package combine

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
)

// Side names a computer.
type Side int

// Here is the computer that runs the sync.
const (
	Here Side = iota + 1
	There
)

// Answers holds, by the key of a question, whose version to keep.
type Answers map[string]Side

// Question is a difference that only a person can settle.
type Question struct {
	Key     string
	Title   string
	Changes []games.Change // Before is here, After is there
}

// Note is an audit entry about a change that the merge itself makes.
type Note struct {
	Type, Action, Reason string
	Entity, Squad        pgtype.UUID
	Before, After        any
}

// Plan says what both computers should hold.
type Plan struct {
	Result    State
	Notes     []Note
	Questions []Question // the result is not usable until each is answered
	Warnings  []string
}

// Merge combines two states. Base is what both held after the last sync, and nil when that is unknown. Nothing is ever left
// out of the result: a record that only one side has is new.
func Merge(base *State, ours, theirs State, answers Answers, now time.Time) (Plan, error) {
	if theirs.Schema > ours.Schema {
		return Plan{}, errors.New("the other computer runs a newer version of the app. Here, run: git pull && make migrate")
	}
	known := base != nil
	if !known {
		base = &State{}
	}
	m := &merger{answers: answers, now: now.UTC().Truncate(time.Microsecond), known: known}
	m.trace(ours.Audit, theirs.Audit)
	r := &m.plan.Result
	r.Schema = ours.Schema
	r.Audit = union(ours.Audit, theirs.Audit, auditKey, func(a, _ AuditEntry) AuditEntry { return a })
	r.Screenshots = union(ours.Screenshots, theirs.Screenshots, screenshotKey, func(a, _ Screenshot) Screenshot { return a })
	r.Imports = union(ours.Imports, theirs.Imports, importKey, fuller)
	r.Memberships = union(ours.Memberships, theirs.Memberships, membershipKey, func(a, b Membership) Membership {
		if a.LeftAt == nil || b.LeftAt != nil && b.LeftAt.Before(*a.LeftAt) {
			return b // an end is final, because somebody who comes back gets a new membership
		}
		return a
	})
	var err error
	if r.Gamertags, err = m.gamertags(base.Gamertags, ours.Gamertags, theirs.Gamertags); err != nil {
		return Plan{}, err
	}

	// Names for titles and differences, from both sides.
	m.names = map[pgtype.UUID]string{}
	for _, s := range []State{theirs, ours} {
		for _, p := range s.Players {
			m.names[p.ID] = p.DisplayName
		}
		for _, b := range s.Builds {
			m.names[b.ID] = b.Nickname
		}
	}
	r.Squads = merge(m, squadKind, base.Squads, ours.Squads, theirs.Squads)
	r.Players = merge(m, playerKind, base.Players, ours.Players, theirs.Players)
	r.Goals = merge(m, goalKind, base.Goals, ours.Goals, theirs.Goals)
	r.Builds = merge(m, buildKind, base.Builds, ours.Builds, theirs.Builds)
	r.Games = merge(m, gameKind, base.Games, ours.Games, theirs.Games)
	if len(m.plan.Questions) > 0 {
		return m.plan, nil // what follows depends on the answers
	}

	m.memberships()
	m.goals()
	if err := m.builds(ours, theirs); err != nil {
		return Plan{}, err
	}
	m.games(ours, theirs)
	if r2, err := tidy(*r); err != nil {
		return Plan{}, err
	} else {
		m.plan.Result = r2
	}
	return m.plan, nil
}

type merger struct {
	plan     Plan
	answers  Answers
	now      time.Time
	known    bool                      // there is a last synced version
	imported map[pgtype.UUID]time.Time // updated_at of a record when it was loaded from the published copy
	quiet    [2]map[pgtype.UUID]bool   // records that one side changed without a new updated_at: here, there
	names    map[pgtype.UUID]string
}

// trace reads from the audit logs what the first sync needs instead of a last synced version.
func (m *merger) trace(ours, theirs []AuditEntry) {
	m.imported = map[pgtype.UUID]time.Time{}
	for i, pair := range [2][2][]AuditEntry{{ours, theirs}, {theirs, ours}} {
		m.quiet[i] = map[pgtype.UUID]bool{}
		other := index(pair[1], auditKey)
		for _, e := range pair[0] {
			if e.Action == "imported" {
				var was struct {
					UpdatedAt time.Time `json:"updated_at"`
					Squad     struct {
						UpdatedAt time.Time `json:"updated_at"`
					} `json:"squad"`
				}
				if json.Unmarshal(e.After, &was) == nil {
					if was.UpdatedAt.IsZero() {
						was.UpdatedAt = was.Squad.UpdatedAt
					}
					m.imported[e.EntityID] = was.UpdatedAt
				}
			}
			if _, both := other[auditKey(e)]; !both && (e.Action == "replaced" || e.Action == "gamertag_set") {
				m.quiet[i][e.EntityID] = true
			}
		}
	}
}

// kind says how to merge one kind of record.
type kind[T any] struct {
	name     string // as in the audit log
	action   string // of the audit entry when both sides changed it
	key      func(T) string
	id       func(T) pgtype.UUID
	squad    func(T) pgtype.UUID
	essence  func(T) T // without bookkeeping, which may differ for equal content
	created  func(*T) *time.Time
	updated  func(*T) *time.Time
	revision func(*T) *int32 // nil when it has none
	title    func(*merger, T) string
	view     func(*merger, T) map[string]any
}

var squadKind = kind[squads.Squad]{name: "squad", action: "renamed", key: squadKey,
	id: func(s squads.Squad) pgtype.UUID { return s.ID }, squad: func(s squads.Squad) pgtype.UUID { return s.ID },
	essence: func(s squads.Squad) squads.Squad { s.UpdatedAt = time.Time{}; return s },
	created: func(s *squads.Squad) *time.Time { return &s.CreatedAt }, updated: func(s *squads.Squad) *time.Time { return &s.UpdatedAt },
	title: func(_ *merger, s squads.Squad) string { return "the squad " + s.Name },
	view:  func(_ *merger, s squads.Squad) map[string]any { return games.Flatten(s) },
}

var playerKind = kind[Player]{name: "player", action: "updated", key: playerKey,
	id: func(p Player) pgtype.UUID { return p.ID }, squad: func(Player) pgtype.UUID { return pgtype.UUID{} },
	essence: func(p Player) Player { p.UpdatedAt, p.ArchivedAt = time.Time{}, flag(p.ArchivedAt); return p },
	created: func(p *Player) *time.Time { return &p.CreatedAt }, updated: func(p *Player) *time.Time { return &p.UpdatedAt },
	title: func(_ *merger, p Player) string { return "the player " + p.DisplayName },
	view:  func(_ *merger, p Player) map[string]any { return games.Flatten(p) },
}

var goalKind = kind[Goal]{name: "goal", action: "updated", key: goalKey,
	id: func(g Goal) pgtype.UUID { return g.ID }, squad: func(g Goal) pgtype.UUID { return g.SquadID },
	essence: func(g Goal) Goal {
		g.CreatedAt, g.UpdatedAt, g.ArchivedAt = time.Time{}, time.Time{}, flag(g.ArchivedAt) // the published copy has no dates of goals
		return g
	},
	created: func(g *Goal) *time.Time { return &g.CreatedAt }, updated: func(g *Goal) *time.Time { return &g.UpdatedAt },
	title: func(_ *merger, g Goal) string {
		return fmt.Sprintf("the goal %s %s %v", g.Metric, g.Direction, g.Target)
	},
	view: func(_ *merger, g Goal) map[string]any { return games.Flatten(g) },
}

var buildKind = kind[builds.Build]{name: "build", action: "updated", key: buildKey,
	id: func(b builds.Build) pgtype.UUID { return b.ID }, squad: func(builds.Build) pgtype.UUID { return pgtype.UUID{} },
	essence: func(b builds.Build) builds.Build {
		b.UpdatedAt, b.ArchivedAt = time.Time{}, flag(b.ArchivedAt)
		return b
	},
	created: func(b *builds.Build) *time.Time { return &b.CreatedAt }, updated: func(b *builds.Build) *time.Time { return &b.UpdatedAt },
	title: func(m *merger, b builds.Build) string {
		return fmt.Sprintf("the build %s of %s", b.Nickname, m.names[b.PlayerID])
	},
	view: func(_ *merger, b builds.Build) map[string]any { return games.Flatten(b) },
}

var gameKind = kind[games.Stored]{name: "game", action: "corrected", key: gameKey,
	id: func(g games.Stored) pgtype.UUID { return g.ID }, squad: func(g games.Stored) pgtype.UUID { return g.SquadID },
	essence: func(g games.Stored) games.Stored {
		g.Revision, g.UpdatedAt, g.VoidedAt = 0, time.Time{}, flag(g.VoidedAt)
		return g
	},
	created:  func(g *games.Stored) *time.Time { return &g.CreatedAt },
	updated:  func(g *games.Stored) *time.Time { return &g.UpdatedAt },
	revision: func(g *games.Stored) *int32 { return &g.Revision },
	title: func(_ *merger, g games.Stored) string {
		on := g.CreatedAt
		if g.PlayedAt != nil {
			on = *g.PlayedAt
		}
		return fmt.Sprintf("the game of %s (%d–%d, %s)", on.UTC().Format("2 January 2006 15:04 UTC"), *g.OurScore, *g.OpponentScore, *g.Result)
	},
	view: func(m *merger, g games.Stored) map[string]any { return m.readable(g) },
}

// flag keeps only whether a time is set.
func flag(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	return &time.Time{}
}

// merge combines the records of one kind.
func merge[T any](m *merger, k kind[T], base, ours, theirs []T) []T {
	was := index(base, k.key)
	return union(ours, theirs, k.key, func(here, there T) T {
		a, b := encode(k.essence(here)), encode(k.essence(there))
		if a == b {
			return m.equal(encode(here), encode(there), here, there, k.created(&here), k.created(&there), k.updated(&here), k.updated(&there)).(T)
		}
		changedHere, changedThere := true, true
		if old, ok := was[k.key(here)]; ok {
			before := encode(k.essence(old))
			changedHere, changedThere = before != a, before != b
		} else if at, ok := m.imported[k.id(here)]; ok && !m.known {
			id := k.id(here)
			changedHere = !k.updated(&here).Equal(at) || m.quiet[0][id]
			changedThere = !k.updated(&there).Equal(at) || m.quiet[1][id]
		}
		if !changedThere {
			return here
		}
		if !changedHere {
			return there
		}
		q := Question{Key: k.name + " " + k.key(here) + " " + digest(a, b), Title: "Both computers changed " + k.title(m, here),
			Changes: differences(k.view(m, here), k.view(m, there))}
		out, kept := here, "this computer"
		switch m.answers[q.Key] {
		case Here:
		case There:
			out, kept = there, "the other computer"
		default:
			m.plan.Questions = append(m.plan.Questions, q)
			return here
		}
		*k.updated(&out) = m.now
		if k.revision != nil {
			*k.revision(&out) = max(*k.revision(&here), *k.revision(&there)) + 1
		}
		m.plan.Notes = append(m.plan.Notes, Note{Type: k.name, Action: k.action, Entity: k.id(here), Squad: k.squad(here),
			Reason: "Both computers had changed this. The sync kept the version of " + kept, Before: here, After: out})
		return out
	})
}

// equal picks one of two records with the same content, and the same one on both computers.
func (m *merger) equal(textA, textB string, a, b any, createdA, createdB, updatedA, updatedB *time.Time) any {
	first := cmp.Or(createdA.Compare(*createdB), updatedB.Compare(*updatedA), strings.Compare(textA, textB))
	if first <= 0 {
		return a
	}
	return b
}

// gamertags are never removed or given to somebody else. Only their spelling can differ.
func (m *merger) gamertags(base, ours, theirs []Gamertag) ([]Gamertag, error) {
	was := index(base, gamertagKey)
	var bad error
	out := union(ours, theirs, gamertagKey, func(here, there Gamertag) Gamertag {
		if here.PlayerID != there.PlayerID {
			bad = fmt.Errorf("the gamertag %s belongs to one player here and to another player on the other computer. Nothing was changed. "+
				"Such a player was probably added on both computers", here.Gamertag)
		}
		if old, ok := was[gamertagKey(here)]; ok && encode(old) == encode(here) {
			return there
		}
		return here
	})
	return out, bad
}

// memberships ends all but the oldest of a player's active memberships of one squad.
func (m *merger) memberships() {
	active := map[string]bool{}
	list := m.plan.Result.Memberships // sorted by squad, player and date
	for i := range list {
		if list[i].LeftAt != nil {
			continue
		}
		who := list[i].SquadID.String() + list[i].PlayerID.String()
		if active[who] {
			list[i].LeftAt = &list[i].JoinedAt
		}
		active[who] = true
	}
}

func (m *merger) goals() {
	list := m.plan.Result.Goals
	for _, group := range repeated(list, func(g Goal) string {
		if g.ArchivedAt != nil {
			return ""
		}
		return fmt.Sprintf("%s %s %s %v", g.SquadID, g.Metric, g.Direction, g.Target)
	}, func(g Goal) (time.Time, string) { return g.CreatedAt, goalKey(g) }) {
		for _, i := range group[1:] {
			before := list[i]
			list[i].ArchivedAt, list[i].UpdatedAt = &m.now, m.now
			m.note(Note{Type: "goal", Action: "updated", Entity: before.ID, Squad: before.SquadID, Reason: "The same goal was set on both computers",
				Before: before, After: list[i]})
		}
	}
}

const twinReason = "The same build was added on both computers"

// builds archives the newer of two identical builds and gives its games to the older one.
func (m *merger) builds(ours, theirs State) error {
	list := m.plan.Result.Builds
	name := func(b builds.Build) string {
		return b.PlayerID.String() + " " + b.Edition + " " + strings.ToLower(b.Nickname)
	}
	content := func(b builds.Build) string {
		b.ID, b.IngestionID, b.Nickname = pgtype.UUID{}, pgtype.UUID{}, strings.ToLower(b.Nickname)
		b.CreatedAt, b.UpdatedAt, b.ArchivedAt = time.Time{}, time.Time{}, nil
		return encode(b)
	}
	twin := map[pgtype.UUID]pgtype.UUID{}
	for _, group := range repeated(list, func(b builds.Build) string {
		if b.ArchivedAt != nil {
			return ""
		}
		return name(b)
	}, func(b builds.Build) (time.Time, string) { return b.CreatedAt, buildKey(b) }) {
		kept := list[group[0]]
		for _, i := range group[1:] {
			if content(kept) != content(list[i]) {
				return fmt.Errorf("%s has two different builds with the name %s, one from each computer. Nothing was changed. "+
					"Rename or archive the one here, then sync again", m.names[kept.PlayerID], kept.Nickname)
			}
			before := list[i]
			list[i].ArchivedAt, list[i].UpdatedAt = &m.now, m.now
			twin[before.ID] = kept.ID
			m.note(Note{Type: "build", Action: "updated", Entity: before.ID, Reason: twinReason, Before: before, After: list[i]})
		}
	}
	// The other computer may have archived a twin while games were still added with it here.
	active := map[string]pgtype.UUID{}
	for _, b := range list {
		if b.ArchivedAt == nil {
			active[content(b)] = b.ID
		}
	}
	was := map[pgtype.UUID]bool{}
	for _, b := range slices.Concat(ours.Builds, theirs.Builds) {
		was[b.ID] = was[b.ID] || b.ArchivedAt == nil
	}
	for _, b := range list {
		if other, ok := active[content(b)]; ok && b.ArchivedAt != nil && was[b.ID] {
			twin[b.ID] = other
		}
	}
	for i, g := range m.plan.Result.Games {
		players, moved := slices.Clone(g.Participants), false
		for j := range players {
			if to, ok := twin[players[j].BuildID]; ok {
				players[j].BuildID, moved = to, true
			}
		}
		if moved {
			after := g
			after.Participants, after.Revision, after.UpdatedAt = players, g.Revision+1, m.now
			m.plan.Result.Games[i] = after
			m.noteGame("corrected", twinReason+". This game now belongs to the older one", g, after)
		}
	}
	return nil
}

// games voids the newer of two records of the same game.
func (m *merger) games(ours, theirs State) {
	list := m.plan.Result.Games
	countsHere := map[pgtype.UUID]bool{}
	for _, g := range ours.Games {
		countsHere[g.ID] = g.VoidedAt == nil
	}
	for _, group := range repeated(list, func(g games.Stored) string {
		print := g.Fingerprint()
		if g.VoidedAt != nil || print == nil {
			return ""
		}
		return g.SquadID.String() + *print
	}, func(g games.Stored) (time.Time, string) { return g.CreatedAt, gameKey(g) }) {
		kept := group[0]
		for _, i := range group[1:] {
			here, there := kept, i
			if !countsHere[list[here].ID] {
				here, there = there, here
			}
			a, b := m.readable(list[here]), m.readable(list[there])
			if encode(a) != encode(b) {
				q := Question{Key: "same game " + gameKey(list[here]) + " " + gameKey(list[there]) + " " + digest(encode(a), encode(b)),
					Title: "Both computers added " + gameKind.title(m, list[here]) + ", with different details", Changes: differences(a, b)}
				switch m.answers[q.Key] {
				case Here:
					kept, i = here, there
				case There:
					kept, i = there, here
				default:
					m.plan.Questions = append(m.plan.Questions, q)
					continue
				}
			}
			before := list[i]
			list[i].VoidedAt, list[i].UpdatedAt, list[i].Revision = &m.now, m.now, before.Revision+1
			m.noteGame("voided", "The same game was added on both computers", before, list[i])
		}
	}
	m.lookAlikes(ours, theirs)
}

// lookAlikes points out new games that are probably one game, read slightly differently.
func (m *merger) lookAlikes(ours, theirs State) {
	here, there := index(ours.Games, gameKey), index(theirs.Games, gameKey)
	var newHere, newThere []games.Stored
	for _, g := range m.plan.Result.Games {
		if g.VoidedAt != nil {
			continue
		}
		_, a := here[gameKey(g)]
		_, b := there[gameKey(g)]
		if a && !b {
			newHere = append(newHere, g)
		} else if b && !a {
			newThere = append(newThere, g)
		}
	}
	for _, a := range newHere {
		for _, b := range newThere {
			if a.SquadID != b.SquadID || a.Edition != b.Edition || *a.OurScore != *b.OurScore || *a.OpponentScore != *b.OpponentScore {
				continue
			}
			tags, others, shared := tagsOf(a), tagsOf(b), 0
			for _, tag := range tags {
				if slices.Contains(others, tag) {
					shared++
				}
			}
			if 2*shared >= min(len(tags), len(others)) {
				m.plan.Warnings = append(m.plan.Warnings, fmt.Sprintf("Each computer added a game that looks like the other: %s and %s. If they are one game, void one",
					gameKind.title(m, a), gameKind.title(m, b)))
			}
		}
	}
}

func tagsOf(g games.Stored) (out []string) {
	for _, p := range g.Participants {
		if p.Gamertag != nil && !p.IsAI {
			out = append(out, p.Side+":"+tagKey(*p.Gamertag))
		}
	}
	return out
}

func (m *merger) note(n Note) { m.plan.Notes = append(m.plan.Notes, n) }

func (m *merger) noteGame(action, reason string, before, after games.Stored) {
	m.note(Note{Type: "game", Action: action, Reason: reason, Entity: before.ID, Squad: before.SquadID, Before: before, After: after})
}

// readable describes a game by side and row, with names, so two records of one game can be compared.
func (m *merger) readable(g games.Stored) map[string]any {
	named := g.Game
	named.Participants = slices.Clone(g.Participants)
	row := map[pgtype.UUID]string{}
	for i, p := range named.Participants {
		row[p.ID] = fmt.Sprintf("%s[%d]", p.Side, p.Slot)
		if p.PlayerID.Valid {
			player, build := m.names[p.PlayerID], m.names[p.BuildID]
			named.Participants[i].PlayerName, named.Participants[i].BuildNickname = &player, &build
		}
	}
	out := games.Readable(named)
	out["played_at"] = nil
	if g.PlayedAt != nil {
		out["played_at"] = g.PlayedAt.UTC().Format(time.DateTime)
	}
	guarded := map[string][]string{}
	for _, a := range g.Assignments {
		opponent := "unknown"
		if a.OpponentID.Valid {
			opponent = row[a.OpponentID]
		}
		guarded[row[a.DefenderID]] = append(guarded[row[a.DefenderID]], opponent)
	}
	for defender, opponents := range guarded {
		slices.Sort(opponents)
		out[defender+".guarded"] = strings.Join(opponents, ", ")
	}
	return out
}

func differences(here, there map[string]any) []games.Change {
	out := games.Diff(here, there)
	return slices.DeleteFunc(out, func(c games.Change) bool { return c.Field == "updated_at" || c.Field == "created_at" })
}

// fuller returns the import that has its evidence. What is confirmed never changes, so there is nothing else to choose.
func fuller(here, there Evidence) Evidence {
	weight := func(e Evidence) int {
		n := 2 * len(e.Screenshots)
		if len(e.Draft) > 0 && string(e.Draft) != "null" {
			n++
		}
		return n
	}
	a, b := encode(here), encode(there)
	if w := cmp.Compare(weight(there), weight(here)); w > 0 || w == 0 && b < a {
		return there
	}
	return here
}

// same reports whether two states hold the same data. Each computer keeps its own name and date for an original.
func same(a, b State) bool {
	return encode(plain(a)) == encode(plain(b))
}

func plain(s State) State {
	s.Screenshots = slices.Clone(s.Screenshots)
	for i := range s.Screenshots {
		s.Screenshots[i].OriginalFilename, s.Screenshots[i].CreatedAt = nil, time.Time{}
	}
	return s
}

func index[T any](list []T, key func(T) string) map[string]T {
	out := make(map[string]T, len(list))
	for _, v := range list {
		out[key(v)] = v
	}
	return out
}

// union returns the records of both lists, sorted by key. Both decides about a record that is in each.
func union[T any](ours, theirs []T, key func(T) string, both func(here, there T) T) []T {
	other := index(theirs, key)
	out := make([]T, 0, max(len(ours), len(theirs)))
	for _, v := range ours {
		if t, ok := other[key(v)]; ok {
			v = both(v, t)
			delete(other, key(v))
		}
		out = append(out, v)
	}
	for _, v := range theirs {
		if _, ok := other[key(v)]; ok {
			out = append(out, v)
		}
	}
	return sorted(out, key)
}

// sorted sorts by key and drops repeated keys. It never returns nil, because that is another text than an empty list.
func sorted[T any](list []T, key func(T) string) []T {
	list = append([]T{}, list...)
	slices.SortStableFunc(list, func(a, b T) int { return strings.Compare(key(a), key(b)) })
	return slices.CompactFunc(list, func(a, b T) bool { return key(a) == key(b) })
}

// repeated returns the places of records that share a key, the oldest first. An empty key counts for nothing.
func repeated[T any](list []T, key func(T) string, age func(T) (time.Time, string)) [][]int {
	groups := map[string][]int{}
	var order []string
	for i, v := range list {
		k := key(v)
		if k == "" {
			continue
		}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], i)
	}
	var out [][]int
	for _, k := range order {
		group := groups[k]
		if len(group) < 2 {
			continue
		}
		slices.SortFunc(group, func(a, b int) int {
			at, idA := age(list[a])
			bt, idB := age(list[b])
			return cmp.Or(at.Compare(bt), strings.Compare(idA, idB))
		})
		out = append(out, group)
	}
	return out
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // plain values always encode
	}
	return string(b)
}

func digest(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:8])
}
