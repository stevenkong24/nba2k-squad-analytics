package matchups

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestClassify(t *testing.T) {
	t.Parallel()
	id := func(n byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{n}, Valid: true} }
	pg, sg := "PG", "SG"
	one := []Opponent{{id(1), &pg}, {id(2), &sg}, {id(3), nil}}
	for name, tc := range map[string]struct {
		position  *string
		opponents []Opponent
		stored    *Record
		want      string
	}{
		"same position":          {&pg, one, nil, "assumed [1] same_position"},
		"a record wins":          {&pg, one, &Record{Opponents: []pgtype.UUID{id(2)}}, "confirmed [2] recorded"},
		"several recorded":       {&pg, one, &Record{Opponents: []pgtype.UUID{id(2), id(3)}}, "confirmed [2 3] recorded"},
		"marked unknown":         {&pg, one, &Record{Unavailable: true}, "unavailable [] marked_unknown"},
		"nobody there":           {&pg, one[1:], nil, "unavailable [] nobody_at_position"},
		"two there":              {&pg, append(one, Opponent{id(4), &pg}), nil, "unavailable [] several_at_position"},
		"own position is empty":  {nil, one, nil, "unavailable [] position_missing"},
		"recorded, no position":  {nil, one, &Record{Opponents: []pgtype.UUID{id(1)}}, "confirmed [1] recorded"},
		"no opponents were read": {&pg, nil, nil, "unavailable [] nobody_at_position"},
	} {
		c, guarded, reason := Classify(tc.position, tc.opponents, tc.stored)
		ids := []byte{}
		for _, g := range guarded {
			ids = append(ids, g.Bytes[0])
		}
		if got := fmt.Sprintf("%s %v %s", c, ints(ids), reason); got != tc.want {
			t.Errorf("%s: got %s", name, got)
		}
	}
}

func ints(b []byte) []int {
	out := make([]int, len(b))
	for i, v := range b {
		out[i] = int(v)
	}
	return out
}
