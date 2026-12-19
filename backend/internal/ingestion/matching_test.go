package ingestion

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

func uid(n byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{n}, Valid: true} }

func TestMatch(t *testing.T) {
	t.Parallel()
	known := []db.ListKnownGamertagsRow{
		{PlayerID: uid(1), DisplayName: "Ann", Gamertag: "Big_Ilona05", IsMember: true},
		{PlayerID: uid(1), DisplayName: "Ann", Gamertag: "old_ann", IsMember: true},
		{PlayerID: uid(2), DisplayName: "Bo", Gamertag: "Bo_Buckets", IsMember: true},
		{PlayerID: uid(3), DisplayName: "Cy", Gamertag: "Bo_Bucketz", IsMember: true},
		{PlayerID: uid(4), DisplayName: "Dee", Gamertag: "Dee_Away", IsMember: false},
	}
	for tag, want := range map[string]string{
		"Big_Ilona05": "matched 1 []",
		"big_ilona05": "matched 1 []", // case
		"OLD_ANN":     "matched 1 []", // former
		"Big_lIonaO5": "similar 0 [Ann]",
		"8ig_llonaOS": "similar 0 [Ann]",
		"Bo_Bucket5":  "similar 0 [Bo Cy]",
		"Dee_Away":    "not_member 0 [Dee]",
		"Dee_Awoy":    "unknown 0 []", // not in the squad, so not suggested
		"Stranger":    "unknown 0 []",
	} {
		m := match(&tag, false, known)
		var names []string
		for _, c := range m.Candidates {
			names = append(names, c.DisplayName)
		}
		if got := fmt.Sprintf("%s %d %v", m.Status, m.PlayerID.Bytes[0], names); got != want || m.Reason == "" {
			t.Errorf("%s: got %s", tag, got)
		}
	}
	ai := "AI Player"
	if m := match(&ai, true, append(known, db.ListKnownGamertagsRow{PlayerID: uid(5), Gamertag: ai, IsMember: true})); m.Status != "ai" || m.PlayerID.Valid || len(m.Candidates) != 0 {
		t.Errorf("an AI player was matched: %+v", m)
	}
	if m := match(nil, false, known); m.Status != "unread" || m.PlayerID.Valid {
		t.Errorf("no gamertag: %+v", m)
	}
}

func TestSuggestBuild(t *testing.T) {
	t.Parallel()
	option := func(n byte, position string, games int64) BuildOption {
		return BuildOption{BuildID: uid(n), Nickname: fmt.Sprint("B", n), Position: position, Games: games}
	}
	for name, tc := range map[string]struct {
		options []BuildOption
		want    string
		reason  string
	}{
		"no builds":                {nil, "low 0 []", "Add one first"},
		"position alone":           {[]BuildOption{option(1, "PG", 0)}, "low 0 [1]", "position alone proves nothing"},
		"same position":            {[]BuildOption{option(1, "PG", 0), option(2, "PG", 0)}, "low 0 [1 2]", "2 builds have the position PG"},
		"position and history":     {[]BuildOption{option(1, "C", 0), option(2, "PG", 3)}, "medium 2 [2 1]", "in 3 recorded games"},
		"two with history":         {[]BuildOption{option(1, "PG", 1), option(2, "PG", 3)}, "low 0 [2 1]", "Other builds were also used"},
		"used out of position":     {[]BuildOption{option(1, "C", 4), option(2, "PG", 1)}, "low 0 [2 1]", "Other builds were also used"},
		"only out of position":     {[]BuildOption{option(1, "C", 4)}, "low 0 [1]", "No build has the position PG"},
		"same position, one known": {[]BuildOption{option(1, "PG", 0), option(2, "PG", 3)}, "low 0 [2 1]", "2 builds"},
	} {
		position := "PG"
		s := suggestBuild(&position, tc.options)
		var order []byte
		for _, o := range s.Options {
			order = append(order, o.BuildID.Bytes[0])
		}
		if got := fmt.Sprintf("%s %d %v", s.Confidence, s.BuildID.Bytes[0], order); got != tc.want || !strings.Contains(strings.Join(s.Reasons, ". "), tc.reason) {
			t.Errorf("%s: got %s, %v", name, got, s.Reasons)
		}
	}
	if s := suggestBuild(nil, []BuildOption{option(1, "PG", 5)}); s.BuildID.Valid {
		t.Error("a build was suggested without a position")
	}
}
