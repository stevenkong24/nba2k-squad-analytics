package lineups

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func team(size int) []Member {
	out := make([]Member, size)
	for i := range out {
		id := func(kind byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{kind, byte(i)}, Valid: true} }
		out[i] = Member{id(1), id(2), []string{"PG", "SG", "SF", "PF", "C"}[i]}
	}
	return out
}

func TestSignature(t *testing.T) {
	t.Parallel()
	four := team(4)
	want := Signature(four)
	reversed := slices.Clone(four)
	slices.Reverse(reversed)
	if Signature(reversed) != want {
		t.Error("order changed the signature")
	}
	for name, change := range map[string]func(*Member){
		"player":   func(m *Member) { m.PlayerID.Bytes[5] = 9 },
		"build":    func(m *Member) { m.BuildID.Bytes[5] = 9 },
		"position": func(m *Member) { m.Position = "C" },
	} {
		other := slices.Clone(four)
		change(&other[2])
		if Signature(other) == want {
			t.Errorf("another %s has the same signature", name)
		}
	}
}

func TestCombinations(t *testing.T) {
	t.Parallel()
	for size, want := range map[int][5]int{0: {}, 1: {}, 2: {0, 0, 1}, 3: {0, 0, 3, 1}, 4: {0, 0, 6, 4, 1}, 5: {0, 0, 10, 10, 5}} {
		var got [5]int
		seen := map[string]bool{}
		for _, group := range Combinations(team(size)) {
			got[len(group)]++
			seen[Signature(group)] = true
		}
		if got != want || len(seen) != want[2]+want[3]+want[4] {
			t.Errorf("%d teammates: %v", size, got)
		}
	}
}
