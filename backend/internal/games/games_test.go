package games

import (
	"slices"
	"strings"
	"testing"
)

func TestFingerprint(t *testing.T) {
	t.Parallel()
	first, _ := valid()
	for i := range first.Participants {
		first.Participants[i].Gamertag = text("Tag" + string(rune('a'+i)))
	}
	want := fingerprint("e", first)
	if want == nil {
		t.Fatal("a complete game has no fingerprint")
	}
	same := first
	same.Participants = slices.Clone(first.Participants)
	slices.Reverse(same.Participants)
	same.Participants[0].Gamertag = text(strings.ToUpper(*same.Participants[0].Gamertag))
	if got := fingerprint("e", same); *got != *want {
		t.Error("order or letter case changed the fingerprint")
	}
	same.OurScore = num(51)
	if got := fingerprint("e", same); *got == *want {
		t.Error("a rematch with another score has the same fingerprint")
	}
	same.Participants[3].Stats.Pts = nil
	if fingerprint("e", same) != nil || fingerprint("e", Input{OurScore: num(1), OpponentScore: num(2)}) != nil {
		t.Error("incomplete data has a fingerprint")
	}
}
