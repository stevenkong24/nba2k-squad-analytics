package games

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Change is a value that differs between two versions of a game. Nil means empty.
type Change struct {
	Field  string `json:"field"`
	Before any    `json:"before"`
	After  any    `json:"after"`
}

// Diff lists what differs, except the IDs of players and builds, which mean nothing to a reader.
func Diff(before, after map[string]any) []Change {
	out := []Change{}
	add := func(field string) {
		if before[field] != after[field] && !strings.HasSuffix(field, "player_id") && !strings.HasSuffix(field, "build_id") {
			out = append(out, Change{field, before[field], after[field]})
		}
	}
	for field := range before {
		add(field)
	}
	for field := range after {
		if _, both := before[field]; !both {
			add(field)
		}
	}
	slices.SortFunc(out, func(a, b Change) int { return strings.Compare(a.Field, b.Field) })
	return out
}

// Flatten maps every path of v, such as participants[2].stats.fgm, to its value.
func Flatten(v any) map[string]any {
	out := map[string]any{}
	var tree any
	b, err := json.Marshal(v)
	if err == nil {
		err = json.Unmarshal(b, &tree)
	}
	if err != nil {
		panic(err) // plain values always encode
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for key, child := range v {
				walk(strings.TrimPrefix(path+"."+key, "."), child)
			}
		case []any:
			for i, child := range v {
				walk(fmt.Sprintf("%s[%d]", path, i), child)
			}
		default:
			out[path] = v
		}
	}
	walk("", tree)
	return out
}

// readable flattens what a person entered. Rows are named by side and slot, such as ours[1].stats.pts, so a removed row
// does not make the ones below it look changed.
func readable(g Game) map[string]any {
	in := g.Input
	in.Participants = nil
	out := Flatten(in)
	for _, p := range g.Participants {
		row := fmt.Sprintf("%s[%d]", p.Side, p.Slot)
		for field, value := range Flatten(p) {
			if field != "id" && field != "side" && field != "slot" {
				out[row+"."+field] = value
			}
		}
	}
	out["voided"] = g.VoidedAt != nil
	return out
}
