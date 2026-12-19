package ingestion

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// Suggestion is what the evidence says about one participant. Build is nil without a chosen player.
type Suggestion struct {
	Match Match            `json:"match"`
	Build *BuildSuggestion `json:"build"`
}

// Change is a value that a person changed. Nil means empty.
type Change struct {
	Field     string `json:"field"`
	Extracted any    `json:"extracted"`
	Current   any    `json:"current"`
}

// gameOf turns what was read into a draft without players. It also returns the draft's path for every payload path that
// can have a conflict, and whether it could tell which team is ours.
func gameOf(p vision.GamePayload) (in games.Input, paths map[string]string, sidesKnown bool) {
	in.Participants, paths = []games.Participant{}, map[string]string{}
	sides := []string{"", ""}
	for t := range min(len(p.Teams), 2) {
		if v := p.Teams[t].Side.Value; v != nil && (*v == vision.Ours || *v == vision.Opponent) {
			sides[t] = *v
		}
	}
	other := map[string]string{games.Ours: games.Opponent, games.Opponent: games.Ours, "": ""}
	sides[0], sides[1] = cmp.Or(sides[0], other[sides[1]]), cmp.Or(sides[1], other[sides[0]])
	sidesKnown = sides[0] != "" && sides[0] != sides[1]
	if !sidesKnown {
		sides = []string{games.Ours, games.Opponent}
	}

	positions := []string{"PG", "SG", "SF", "PF", "C"}
	for t := range min(len(p.Teams), 2) {
		team, side, from := p.Teams[t], sides[t], fmt.Sprintf("teams[%d]", t)
		score, quarters, total := &in.OurScore, &in.Quarters.Ours, &in.TeamStats.Ours
		paths[from+".score"] = "our_score"
		if side == games.Opponent {
			score, quarters, total = &in.OpponentScore, &in.Quarters.Opponent, &in.TeamStats.Opponent
			paths[from+".score"] = "opponent_score"
		}
		*score = toInt16(team.Score.Value)
		for i, f := range team.Quarters {
			*quarters = append(*quarters, toInt16(f.Value))
			paths[fmt.Sprintf("%s.quarters[%d]", from, i)] = fmt.Sprintf("quarters.%s[%d]", side, i)
		}
		*total = statsOf(team.Total)
		for name := range team.Total.Counts() {
			paths[from+".total."+name] = "team_stats." + side + "." + name
		}
		for r, row := range team.Players {
			to, at := fmt.Sprintf("participants[%d]", len(in.Participants)), fmt.Sprintf("%s.players[%d]", from, r)
			player := games.Participant{Side: side, Slot: int16(min(r+1, math.MaxInt16)), Gamertag: row.Gamertag.Value, Grade: row.Grade.Value,
				IsAI: row.Gamertag.Value != nil && *row.Gamertag.Value == vision.AIPlayer, Stats: statsOf(row)}
			if r < len(positions) {
				player.PositionPlayed = &positions[r]
			}
			in.Participants = append(in.Participants, player)
			paths[at+".gamertag"], paths[at+".grade"] = to+".gamertag", to+".grade"
			for name := range row.Counts() {
				paths[at+"."+name] = to + ".stats." + name
			}
		}
	}
	if in.OurScore != nil && in.OpponentScore != nil && *in.OurScore != *in.OpponentScore {
		result := games.Loss
		if *in.OurScore > *in.OpponentScore {
			result = games.Win
		}
		in.Result = &result
	}
	return in, paths, sidesKnown
}

func statsOf(row vision.Row) (s games.StatLine) {
	read := map[string]*int{}
	for name, f := range row.Counts() {
		read[name] = f.Value
	}
	for name, to := range s.Each() {
		*to = toInt16(read[name])
	}
	return s
}

// toInt16 keeps a number that is far out of range out of range, instead of letting it wrap around.
func toInt16(n *int) *int16 {
	if n == nil {
		return nil
	}
	v := int16(min(max(*n, math.MinInt16), math.MaxInt16))
	return &v
}

// reviewGame fills in the part of an ingestion that a person checks.
func reviewGame(ctx context.Context, q *db.Queries, ing db.Ingestion, payload []byte, own pgtype.UUID, out *Ingestion) error {
	var p vision.GamePayload
	var err error
	if payload != nil {
		if p, err = vision.Decode[vision.GamePayload](payload); err != nil {
			return fmt.Errorf("read payload: %w", err)
		}
	}
	read, paths, sidesKnown := gameOf(p)
	in := read
	if ing.Draft != nil {
		in = games.Input{}
		if err := json.Unmarshal(ing.Draft, &in); err != nil {
			return fmt.Errorf("read draft: %w", err)
		}
	} else {
		in.Participants = slices.Clone(read.Participants)
	}
	if out.Suggestions, err = suggest(ctx, q, ing, &in); err != nil {
		return err
	}
	if out.Findings, out.Duplicates, err = games.Check(ctx, q, ing.SquadID, ing.Edition, in, own); err != nil {
		return err
	}
	current := flatten(in)
	if payload != nil {
		if !sidesKnown {
			out.Findings = append(out.Findings, fault.Warn("participants", "side_unread", "It is not readable which team is yours. Check that the teams are the right way round"))
		}
		for _, c := range p.Conflicts {
			if field, ok := paths[c.Field]; ok && current[field] == nil {
				out.Findings = append(out.Findings, fault.Warn(field, "conflict", "The screenshots disagree: "+strings.Join(c.Values, ", ")))
			}
		}
		out.Changes = changes(flatten(read), current)
	}
	out.Draft = &in
	return nil
}

// suggest matches gamertags on our side and ranks builds. In a draft that nobody saved yet, it also fills in exact matches.
func suggest(ctx context.Context, q *db.Queries, ing db.Ingestion, in *games.Input) ([]Suggestion, error) {
	known, err := q.ListKnownGamertags(ctx, ing.SquadID)
	if err != nil {
		return nil, fmt.Errorf("list gamertags: %w", err)
	}
	out := make([]Suggestion, len(in.Participants))
	var players []pgtype.UUID
	for i := range in.Participants {
		p := &in.Participants[i]
		if p.Side != games.Ours {
			out[i].Match = Match{Status: "opponent", Reason: "Opponents are not matched", Candidates: []Candidate{}}
			continue
		}
		out[i].Match = match(p.Gamertag, p.IsAI, known)
		if ing.Draft == nil {
			p.PlayerID = out[i].Match.PlayerID
		}
		if p.PlayerID.Valid {
			players = append(players, p.PlayerID)
		}
	}
	builds, err := q.ListActiveBuildsOf(ctx, db.ListActiveBuildsOfParams{Edition: ing.Edition, PlayerIds: players})
	if err != nil {
		return nil, fmt.Errorf("list builds: %w", err)
	}
	uses, err := q.CountBuildUse(ctx, db.CountBuildUseParams{SquadID: ing.SquadID, PlayerIds: players})
	if err != nil {
		return nil, fmt.Errorf("count build use: %w", err)
	}
	for i := range in.Participants {
		p := &in.Participants[i]
		if p.Side != games.Ours || !p.PlayerID.Valid {
			continue
		}
		options := []BuildOption{}
		for _, b := range builds {
			if b.PlayerID != p.PlayerID {
				continue
			}
			option := BuildOption{b.ID, b.Nickname, b.Position, b.HeightIn, b.Overall, 0}
			for _, u := range uses {
				if u.BuildID == b.ID && u.PositionPlayed != nil && p.PositionPlayed != nil && *u.PositionPlayed == *p.PositionPlayed {
					option.Games = u.Games
				}
			}
			options = append(options, option)
		}
		s := suggestBuild(p.PositionPlayed, options)
		out[i].Build = &s
		if ing.Draft == nil {
			p.BuildID = s.BuildID
		}
	}
	return out, nil
}

// changes lists what differs from the extraction, except for players and builds, which no screenshot shows.
func changes(read, current map[string]any) []Change {
	fields := map[string]bool{}
	for field := range read {
		fields[field] = true
	}
	for field := range current {
		fields[field] = true
	}
	out := []Change{}
	for field := range fields {
		if read[field] != current[field] && !strings.HasSuffix(field, ".player_id") && !strings.HasSuffix(field, ".build_id") {
			out = append(out, Change{field, read[field], current[field]})
		}
	}
	slices.SortFunc(out, func(a, b Change) int { return strings.Compare(a.Field, b.Field) })
	return out
}

// flatten maps every path of a draft, such as participants[2].stats.fgm, to its value.
func flatten(in games.Input) map[string]any {
	out := map[string]any{}
	var tree any
	b, err := json.Marshal(in)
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
