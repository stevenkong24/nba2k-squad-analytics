package ingestion

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Match says whose gamertag a row shows. Only an exact match names a player; a candidate is never chosen by itself.
type Match struct {
	Status     string      `json:"status"`
	PlayerID   pgtype.UUID `json:"player_id"`
	Reason     string      `json:"reason"`
	Candidates []Candidate `json:"candidates"`
}

// Candidate is a player whose gamertag looks similar.
type Candidate struct {
	PlayerID    pgtype.UUID `json:"player_id"`
	DisplayName string      `json:"display_name"`
	Gamertag    string      `json:"gamertag"`
}

const maxCandidates = 3

// lookAlike replaces characters that are easily confused with one of them.
var lookAlike = strings.NewReplacer("0", "o", "1", "l", "i", "l", "|", "l", "5", "s")

// match compares a gamertag with every current and former one. It does not get position or statistics, on purpose.
func match(tag *string, isAI bool, known []db.ListKnownGamertagsRow) Match {
	out := Match{Status: "unknown", Reason: "Nobody has this gamertag", Candidates: []Candidate{}}
	switch {
	case isAI:
		out.Status, out.Reason = "ai", "Computer-controlled player"
		return out
	case tag == nil:
		out.Status, out.Reason = "unread", "The gamertag could not be read"
		return out
	}
	read := strings.ToLower(*tag)
	type near struct {
		Candidate
		distance int
	}
	var similar []near
	for _, k := range known {
		candidate := Candidate{k.PlayerID, k.DisplayName, k.Gamertag}
		if strings.ToLower(k.Gamertag) == read {
			if k.IsMember {
				return Match{"matched", k.PlayerID, "Exactly the gamertag of " + k.DisplayName, []Candidate{}}
			}
			return Match{"not_member", pgtype.UUID{}, k.DisplayName + " has this gamertag but is not in the squad", []Candidate{candidate}}
		}
		d := editDistance(lookAlike.Replace(read), lookAlike.Replace(strings.ToLower(k.Gamertag)))
		if k.IsMember && d <= max(1, len([]rune(read))/4) {
			similar = append(similar, near{candidate, d})
		}
	}
	slices.SortStableFunc(similar, func(a, b near) int { return a.distance - b.distance })
	for _, s := range similar {
		seen := slices.ContainsFunc(out.Candidates, func(c Candidate) bool { return c.PlayerID == s.PlayerID })
		if !seen && len(out.Candidates) < maxCandidates {
			out.Candidates = append(out.Candidates, s.Candidate)
		}
	}
	if len(out.Candidates) > 0 {
		out.Status, out.Reason = "similar", "Similar to a gamertag in the squad, but not the same"
	}
	return out
}

// editDistance is how many characters must be added, removed or replaced to turn a into b.
func editDistance(a, b string) int {
	from, to := []rune(a), []rune(b)
	row := make([]int, len(to)+1)
	for j := range row {
		row[j] = j
	}
	for i, x := range from {
		diagonal := row[0]
		row[0] = i + 1
		for j, y := range to {
			change := diagonal
			if x != y {
				change++
			}
			diagonal = row[j+1]
			row[j+1] = min(change, row[j]+1, diagonal+1)
		}
	}
	return row[len(to)]
}

// BuildSuggestion ranks a player's builds by evidence. BuildID is set only when the evidence points at one build.
type BuildSuggestion struct {
	BuildID    pgtype.UUID   `json:"build_id"`
	Confidence string        `json:"confidence"`
	Reasons    []string      `json:"reasons"`
	Options    []BuildOption `json:"options"` // best first
}

// BuildOption is one active build of the player. Games counts confirmed games with it at the position shown.
type BuildOption struct {
	BuildID  pgtype.UUID `json:"build_id"`
	Nickname string      `json:"nickname"`
	Position string      `json:"position"`
	HeightIn *int16      `json:"height_in"`
	Overall  *int16      `json:"overall"`
	Games    int64       `json:"games"`
}

// suggestBuild never relies on position alone, because people play out of position. No box score shows a build's own
// characteristics, so high confidence does not occur yet.
func suggestBuild(position *string, options []BuildOption) BuildSuggestion {
	out := BuildSuggestion{Confidence: "low", Reasons: []string{}, Options: options}
	if len(options) == 0 {
		out.Options, out.Reasons = []BuildOption{}, []string{"This player has no builds yet. Add one first"}
		return out
	}
	if position == nil {
		out.Reasons = []string{"The position played is unknown"}
		return out
	}
	fits := func(o BuildOption) int {
		if o.Position == *position {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(options, func(a, b BuildOption) int {
		if d := fits(b) - fits(a); d != 0 {
			return d
		}
		return int(b.Games - a.Games)
	})
	best, samePosition, used := options[0], 0, 0
	for _, o := range options {
		samePosition += fits(o)
		if o.Games > 0 {
			used++
		}
	}
	switch samePosition {
	case 0:
		out.Reasons = append(out.Reasons, "No build has the position "+*position)
	case 1:
		out.Reasons = append(out.Reasons, best.Nickname+" is the only "+*position+" build")
	default:
		out.Reasons = append(out.Reasons, fmt.Sprintf("%d builds have the position %s", samePosition, *position))
	}
	if best.Games > 0 {
		out.Reasons = append(out.Reasons, fmt.Sprintf("%s was used at %s in %d recorded games", best.Nickname, *position, best.Games))
	}
	switch {
	case used == 0:
		out.Reasons = append(out.Reasons, "No recorded game at "+*position+" confirms it, and position alone proves nothing")
	case samePosition == 1 && used == 1 && best.Games > 0:
		out.Confidence, out.BuildID = "medium", best.BuildID
	default:
		out.Reasons = append(out.Reasons, "Other builds were also used at "+*position)
	}
	return out
}
