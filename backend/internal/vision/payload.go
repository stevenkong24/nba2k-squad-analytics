package vision

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

// BuildPayload is what an Attribute Upgrades screen shows. Attributes are keyed as in the request.
type BuildPayload struct {
	Gamertag   Field[string]         `json:"gamertag"`
	Name       Field[string]         `json:"name"`
	Position   Field[string]         `json:"position"`
	HeightIn   Field[int]            `json:"height_in"`
	WeightLb   Field[int]            `json:"weight_lb"`
	WingspanIn Field[int]            `json:"wingspan_in"`
	Overall    Field[int]            `json:"overall"`
	Attributes map[string]Field[int] `json:"attributes"`
	Conflicts  []Conflict            `json:"conflicts,omitempty"`
	Notes      []string              `json:"notes,omitempty"` // why something could not be read
}

// Conflict is a value that several screenshots show differently. The value itself is then null.
type Conflict struct {
	Field  string   `json:"field"` // such as "attributes.steal"
	Values []string `json:"values"`
}

// combineBuilds merges screenshots of one build. A value that only some of them show is kept.
func combineBuilds(parts []BuildPayload) BuildPayload {
	out := BuildPayload{Attributes: map[string]Field[int]{}}
	out.Gamertag = combine(&out.Conflicts, "gamertag", pick(parts, func(p BuildPayload) Field[string] { return p.Gamertag })...)
	out.Name = combine(&out.Conflicts, "name", pick(parts, func(p BuildPayload) Field[string] { return p.Name })...)
	out.Position = combine(&out.Conflicts, "position", pick(parts, func(p BuildPayload) Field[string] { return p.Position })...)
	out.HeightIn = combine(&out.Conflicts, "height_in", pick(parts, func(p BuildPayload) Field[int] { return p.HeightIn })...)
	out.WeightLb = combine(&out.Conflicts, "weight_lb", pick(parts, func(p BuildPayload) Field[int] { return p.WeightLb })...)
	out.WingspanIn = combine(&out.Conflicts, "wingspan_in", pick(parts, func(p BuildPayload) Field[int] { return p.WingspanIn })...)
	out.Overall = combine(&out.Conflicts, "overall", pick(parts, func(p BuildPayload) Field[int] { return p.Overall })...)
	keys := map[string]bool{}
	for _, p := range parts {
		for key := range p.Attributes {
			keys[key] = true
		}
		out.Notes = addNotes(out.Notes, p.Notes)
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		out.Attributes[key] = combine(&out.Conflicts, "attributes."+key, pick(parts, func(p BuildPayload) Field[int] { return p.Attributes[key] })...)
	}
	return out
}

// combineGames merges box scores of one game by side and gamertag. Rows without a shared gamertag are merged by position.
func combineGames(parts []GamePayload) GamePayload {
	out := GamePayload{Teams: slices.Clone(parts[0].Teams)}
	teams := make([][]Team, len(out.Teams)) // what every screenshot shows of each team
	rows := make([][][]Row, len(out.Teams)) // the same for each player
	for i, team := range out.Teams {
		teams[i], rows[i] = []Team{team}, make([][]Row, len(team.Players))
		for r, row := range team.Players {
			rows[i][r] = []Row{row}
		}
	}
	for n, part := range parts {
		out.Notes = addNotes(out.Notes, part.Notes)
		at := map[string][]int{} // where the rows of each side went
		for i, team := range part.Teams {
			side := valueOr(team.Side)
			to := slices.IndexFunc(out.Teams, func(t Team) bool { return side != "" && valueOr(t.Side) == side })
			if to < 0 {
				to = min(i, len(out.Teams)-1)
			}
			place := places(out.Teams[to].Players, team.Players)
			at[side] = place
			if n == 0 {
				continue
			}
			teams[to] = append(teams[to], team)
			for r, row := range team.Players {
				if place[r] < len(rows[to]) {
					rows[to][place[r]] = append(rows[to][place[r]], row)
				}
			}
		}
		for _, m := range part.Matchups {
			ours, theirs := at[Ours], at[Opponent]
			if m.Ours < 1 || m.Ours > len(ours) || m.Opponent < 1 || m.Opponent > len(theirs) {
				continue
			}
			if pair := (Matchup{ours[m.Ours-1] + 1, theirs[m.Opponent-1] + 1}); !slices.Contains(out.Matchups, pair) {
				out.Matchups = append(out.Matchups, pair)
			}
		}
	}
	for i := range out.Teams {
		path, seen := fmt.Sprintf("teams[%d]", i), teams[i]
		merged := Team{
			Side:    combine(&out.Conflicts, path+".side", pick(seen, func(t Team) Field[string] { return t.Side })...),
			Score:   combine(&out.Conflicts, path+".score", pick(seen, func(t Team) Field[int] { return t.Score })...),
			Total:   combineRows(&out.Conflicts, path+".total", pick(seen, func(t Team) Row { return t.Total })),
			Players: make([]Row, len(rows[i])),
		}
		for q := range out.Teams[i].Quarters {
			merged.Quarters = append(merged.Quarters, combine(&out.Conflicts, fmt.Sprintf("%s.quarters[%d]", path, q), pick(seen, func(t Team) Field[int] {
				if q < len(t.Quarters) {
					return t.Quarters[q]
				}
				return Field[int]{}
			})...))
		}
		for r := range rows[i] {
			merged.Players[r] = combineRows(&out.Conflicts, fmt.Sprintf("%s.players[%d]", path, r), rows[i][r])
		}
		out.Teams[i] = merged
	}
	return out
}

// places says which known row each of more is: the one with its gamertag, or else its own position or the first that is free.
func places(known, more []Row) []int {
	out, taken := make([]int, len(more)), map[int]bool{}
	for r, row := range more {
		tag := valueOr(row.Gamertag)
		out[r] = slices.IndexFunc(known, func(k Row) bool {
			return tag != "" && tag != AIPlayer && strings.EqualFold(valueOr(k.Gamertag), tag)
		})
		taken[out[r]] = true
	}
	for r := range more {
		if out[r] >= 0 {
			continue
		}
		out[r] = r
		for i := 0; taken[out[r]]; i++ {
			out[r] = i
		}
		taken[out[r]] = true
	}
	return out
}

func combineRows(conflicts *[]Conflict, path string, rows []Row) Row {
	var out Row
	out.Gamertag = combine(conflicts, path+".gamertag", pick(rows, func(r Row) Field[string] { return r.Gamertag })...)
	out.Grade = combine(conflicts, path+".grade", pick(rows, func(r Row) Field[string] { return r.Grade })...)
	for name, to := range out.Counts() {
		*to = combine(conflicts, path+"."+name, pick(rows, func(r Row) Field[int] {
			for other, from := range r.Counts() {
				if other == name {
					return *from
				}
			}
			return Field[int]{}
		})...)
	}
	return out
}

// Counts yields every number of a row by its JSON name.
func (r *Row) Counts() iter.Seq2[string, *Field[int]] {
	return func(yield func(string, *Field[int]) bool) {
		for _, f := range []struct {
			name  string
			field *Field[int]
		}{
			{"pts", &r.Pts}, {"reb", &r.Reb}, {"ast", &r.Ast}, {"stl", &r.Stl}, {"blk", &r.Blk}, {"pf", &r.Pf}, {"tov", &r.Tov},
			{"fgm", &r.Fgm}, {"fga", &r.Fga}, {"tpm", &r.Tpm}, {"tpa", &r.Tpa}, {"ftm", &r.Ftm}, {"fta", &r.Fta},
		} {
			if !yield(f.name, f.field) {
				return
			}
		}
	}
}

// combine keeps the most certain reading. Different values are a conflict, and then the value is null.
func combine[T any](conflicts *[]Conflict, name string, readings ...Field[T]) Field[T] {
	best := Field[T]{Confidence: Low}
	var seen []string
	for _, f := range readings {
		if f.Value == nil {
			continue
		}
		if text := fmt.Sprint(*f.Value); !slices.Contains(seen, text) {
			seen = append(seen, text)
		}
		if best.Value == nil || best.Confidence == Low || f.Confidence == High {
			best = f
		}
	}
	if len(seen) > 1 {
		*conflicts = append(*conflicts, Conflict{name, seen})
		return Field[T]{Confidence: Low}
	}
	return best
}

func pick[P, F any](parts []P, get func(P) F) []F {
	out := make([]F, len(parts))
	for i, p := range parts {
		out[i] = get(p)
	}
	return out
}

func addNotes(notes, more []string) []string {
	for _, note := range more {
		if !slices.Contains(notes, note) {
			notes = append(notes, note)
		}
	}
	return notes
}

func valueOr(f Field[string]) string {
	if f.Value == nil {
		return ""
	}
	return *f.Value
}

// GamePayload is what Game Stats screens show, with teams from top to bottom.
type GamePayload struct {
	Teams     []Team     `json:"teams"`
	Matchups  []Matchup  `json:"matchups,omitempty"`
	Conflicts []Conflict `json:"conflicts,omitempty"`
	Notes     []string   `json:"notes,omitempty"`
}

// Matchup is the pair that the arrows of one screenshot mark, as rows counted from 1.
type Matchup struct {
	Ours     int `json:"ours"`
	Opponent int `json:"opponent"`
}

// AIPlayer stands in the gamertag column of a computer-controlled player. It is a label and never a gamertag.
const AIPlayer = "AI Player"

// The values of Team.Side.
const (
	Ours     = "ours"
	Opponent = "opponent"
)

// Team is one table of a box score. Players are in the order shown.
type Team struct {
	Side     Field[string] `json:"side"`
	Score    Field[int]    `json:"score"`    // the final score beside the table
	Quarters []Field[int]  `json:"quarters"` // points in each quarter
	Players  []Row         `json:"players"`
	Total    Row           `json:"total"`
}

// Row is one line of a box score.
type Row struct {
	Gamertag Field[string] `json:"gamertag"` // always unread in a total
	Grade    Field[string] `json:"grade"`
	Pts      Field[int]    `json:"pts"`
	Reb      Field[int]    `json:"reb"`
	Ast      Field[int]    `json:"ast"`
	Stl      Field[int]    `json:"stl"`
	Blk      Field[int]    `json:"blk"`
	Pf       Field[int]    `json:"pf"`
	Tov      Field[int]    `json:"tov"`
	Fgm      Field[int]    `json:"fgm"`
	Fga      Field[int]    `json:"fga"`
	Tpm      Field[int]    `json:"tpm"`
	Tpa      Field[int]    `json:"tpa"`
	Ftm      Field[int]    `json:"ftm"`
	Fta      Field[int]    `json:"fta"`
}

// Check reports whether a payload fits its kind.
func Check(kind Kind, payload []byte) error {
	var err error
	switch kind {
	case Build:
		_, err = Decode[BuildPayload](payload)
	case Game:
		_, err = Decode[GamePayload](payload)
	default:
		err = fmt.Errorf("unknown kind %q", kind)
	}
	return err
}
