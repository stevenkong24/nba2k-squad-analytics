package vision

import (
	"fmt"
	"maps"
	"slices"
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
	out.Gamertag = combine(&out, "gamertag", parts, func(p BuildPayload) Field[string] { return p.Gamertag })
	out.Name = combine(&out, "name", parts, func(p BuildPayload) Field[string] { return p.Name })
	out.Position = combine(&out, "position", parts, func(p BuildPayload) Field[string] { return p.Position })
	out.HeightIn = combine(&out, "height_in", parts, func(p BuildPayload) Field[int] { return p.HeightIn })
	out.WeightLb = combine(&out, "weight_lb", parts, func(p BuildPayload) Field[int] { return p.WeightLb })
	out.WingspanIn = combine(&out, "wingspan_in", parts, func(p BuildPayload) Field[int] { return p.WingspanIn })
	out.Overall = combine(&out, "overall", parts, func(p BuildPayload) Field[int] { return p.Overall })
	keys := map[string]bool{}
	for _, p := range parts {
		for key := range p.Attributes {
			keys[key] = true
		}
		for _, note := range p.Notes {
			if !slices.Contains(out.Notes, note) {
				out.Notes = append(out.Notes, note)
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		out.Attributes[key] = combine(&out, "attributes."+key, parts, func(p BuildPayload) Field[int] { return p.Attributes[key] })
	}
	return out
}

func combine[T any](out *BuildPayload, name string, parts []BuildPayload, get func(BuildPayload) Field[T]) Field[T] {
	best := Field[T]{Confidence: Low}
	var seen []string
	for _, p := range parts {
		f := get(p)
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
		out.Conflicts = append(out.Conflicts, Conflict{name, seen})
		return Field[T]{Confidence: Low}
	}
	return best
}

// GamePayload is what Game Stats screens show, with teams from top to bottom.
type GamePayload struct {
	Teams []Team   `json:"teams"`
	Notes []string `json:"notes,omitempty"`
}

// The values of Team.Side.
const (
	Ours     = "ours"
	Opponent = "opponent"
)

// Team is one table of a box score. Players are in the order shown.
type Team struct {
	Side    Field[string] `json:"side"`
	Players []Row         `json:"players"`
	Total   Row           `json:"total"`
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
