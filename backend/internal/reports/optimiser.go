package reports

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const (
	defaultPreset  = "balanced"
	defaultResults = 5
	maxResults     = 20
	members        = 4
)

// Goal says what makes a lineup good: a preset or own weights, and which opponents to prepare for.
type Goal struct {
	Edition *string           `json:"edition"`
	Preset  *string           `json:"preset"`
	Weights analytics.Weights `json:"weights"`
	// OpponentPositions limits the evidence to games against teams with these positions, such as two centres.
	OpponentPositions []string `json:"opponent_positions"`
}

// EvaluateRequest asks about one configuration.
type EvaluateRequest struct {
	Goal
	Members []analytics.Place `json:"members"`
}

// Choice is what one member is willing to play. An empty list means everything: all active builds, or all positions.
type Choice struct {
	PlayerID  string   `json:"player_id"`
	BuildIDs  []string `json:"build_ids"`
	Positions []string `json:"positions"`
}

// RecommendRequest asks for the best configurations of four members.
type RecommendRequest struct {
	Goal
	Members []Choice `json:"members"`
	Limit   int      `json:"limit"`
}

// Basis is what an optimiser result was calculated from.
type Basis struct {
	Weights analytics.Weights `json:"weights"`
	Games   int               `json:"games"`
	// Opponents is null without a filter.
	Opponents *OpponentFilter `json:"opponents"`
}

// OpponentFilter says which games a filter on opponents left. Only their positions are known, not their builds.
type OpponentFilter struct {
	Positions []string `json:"positions"`
	// UnknownGames were left out because an opponent's position was not recorded.
	UnknownGames int `json:"unknown_games"`
}

// Setup lists what weights can be given to.
type Setup struct {
	Components []string                     `json:"components"`
	Presets    map[string]analytics.Weights `json:"presets"`
}

// OptimiserSetup returns the components and the presets.
func OptimiserSetup() Setup { return Setup{analytics.ComponentKeys(), analytics.Presets} }

func (g Goal) weights() (analytics.Weights, []fault.Field) {
	if g.Weights != nil {
		if g.Preset != nil {
			return nil, []fault.Field{{Field: "weights", Code: "preset_given", Message: "Send a preset or weights, not both"}}
		}
		out, wrong, ok := analytics.Normalise(g.Weights)
		if ok {
			return out, nil
		}
		if wrong == "" {
			return nil, []fault.Field{{Field: "weights", Code: "all_zero", Message: "At least one weight must be above 0"}}
		}
		return nil, []fault.Field{{Field: "weights." + wrong, Code: "invalid_weight", Message: "Must be a known component with a weight from 0 to 100"}}
	}
	name := defaultPreset
	if g.Preset != nil {
		name = *g.Preset
	}
	preset, ok := analytics.Presets[name]
	if !ok {
		return nil, []fault.Field{{Field: "preset", Code: "unknown_preset", Message: "Must be balanced, offence or defence"}}
	}
	out, _, _ := analytics.Normalise(preset)
	return out, nil
}

func (g Goal) check() (analytics.Weights, []fault.Field) {
	weights, bad := g.weights()
	if len(g.OpponentPositions) > len(analytics.Positions) {
		bad = append(bad, fault.Field{Field: "opponent_positions", Code: "too_many", Message: "A team has five players"})
	}
	for i, p := range g.OpponentPositions {
		if !slices.Contains(analytics.Positions, p) {
			bad = append(bad, unknownPosition(fmt.Sprintf("opponent_positions[%d]", i)))
		}
	}
	return weights, bad
}

func unknownPosition(field string) fault.Field {
	return fault.Field{Field: field, Code: "unknown_position", Message: "Must be PG, SG, SF, PF or C"}
}

// optimiser prepares the games that a goal leaves.
func (s *source) optimiser(g Goal, weights analytics.Weights) (*analytics.Optimiser, Basis) {
	basis := Basis{Weights: weights}
	games := s.games
	if len(g.OpponentPositions) > 0 {
		filter := OpponentFilter{Positions: g.OpponentPositions}
		games, filter.UnknownGames = analytics.Against(games, g.OpponentPositions)
		basis.Opponents = &filter
	}
	basis.Games = len(games)
	return analytics.NewOptimiser(games, weights), basis
}

// checkPeople refuses anybody who is not in the squad now, and repeated players.
func (s *source) checkPeople(ctx context.Context, ids []string) ([]fault.Field, error) {
	rows, err := s.q.ListMembers(ctx, db.ListMembersParams{SquadID: s.squadID, RowLimit: 1000})
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	var bad []fault.Field
	for i, id := range ids {
		field := fmt.Sprintf("members[%d].player_id", i)
		switch {
		case !slices.ContainsFunc(rows, func(m db.ListMembersRow) bool { return m.PlayerID.String() == id }):
			bad = append(bad, fault.Field{Field: field, Code: "not_member", Message: "Must be a member of this squad"})
		case slices.Index(ids, id) < i:
			bad = append(bad, fault.Field{Field: field, Code: "repeated", Message: "Choose four different players"})
		}
	}
	return bad, nil
}

func (s *source) checkBuild(field, playerID, buildID string) []fault.Field {
	if b, ok := s.names.Builds[buildID]; !ok || b.PlayerID != playerID {
		return []fault.Field{{Field: field, Code: "not_owner", Message: "Must be a build of this player"}}
	} else if b.Archived {
		return []fault.Field{{Field: field, Code: "archived", Message: "This build is archived"}}
	}
	return nil
}

func needFour(n int) []fault.Field {
	if n == members {
		return nil
	}
	return []fault.Field{{Field: "members", Code: "wrong_count", Message: "Choose four players"}}
}

// Evaluate rates one configuration.
func (s *Service) Evaluate(ctx context.Context, squadID pgtype.UUID, in EvaluateRequest) (Report, error) {
	weights, bad := in.check()
	if bad = append(bad, needFour(len(in.Members))...); bad != nil {
		return Report{}, fault.Invalid(bad...)
	}
	return s.run(ctx, squadID, request{kind: "optimiser", scope: Scope{Edition: in.Edition}, once: true, compute: func(ctx context.Context, src *source) (any, error) {
		var people, taken []string
		for _, m := range in.Members {
			people = append(people, m.PlayerID)
		}
		bad, err := src.checkPeople(ctx, people)
		if err != nil {
			return nil, err
		}
		for i, m := range in.Members {
			field := fmt.Sprintf("members[%d]", i)
			bad = append(bad, src.checkBuild(field+".build_id", m.PlayerID, m.BuildID)...)
			if !slices.Contains(analytics.Positions, m.Position) {
				bad = append(bad, unknownPosition(field+".position"))
			} else if slices.Contains(taken, m.Position) {
				bad = append(bad, fault.Field{Field: field + ".position", Code: "repeated", Message: "Choose four different positions"})
			}
			taken = append(taken, m.Position)
		}
		if bad != nil {
			return nil, fault.Invalid(bad...)
		}
		o, basis := src.optimiser(in.Goal, weights)
		return struct {
			Basis
			Evaluation analytics.Evaluation `json:"evaluation"`
		}{basis, o.Evaluate(in.Members)}, nil
	}})
}

// Recommend ranks what four members could play together.
func (s *Service) Recommend(ctx context.Context, squadID pgtype.UUID, in RecommendRequest) (Report, error) {
	weights, bad := in.check()
	bad = append(bad, needFour(len(in.Members))...)
	if in.Limit == 0 {
		in.Limit = defaultResults
	}
	if in.Limit < 1 || in.Limit > maxResults {
		bad = append(bad, fault.Field{Field: "limit", Code: "out_of_range", Message: fmt.Sprintf("Must be from 1 to %d", maxResults)})
	}
	if bad != nil {
		return Report{}, fault.Invalid(bad...)
	}
	return s.run(ctx, squadID, request{kind: "optimiser", scope: Scope{Edition: in.Edition}, once: true, compute: func(ctx context.Context, src *source) (any, error) {
		options, err := src.options(ctx, in.Members)
		if err != nil {
			return nil, err
		}
		candidates, ok := analytics.Candidates(options)
		if !ok {
			return nil, invalid("members", "too_many_candidates",
				fmt.Sprintf("These choices allow more than %d lineups. Allow fewer builds or positions", analytics.CandidateLimit))
		}
		if len(candidates) == 0 {
			return nil, invalid("members", "no_candidate", "Nobody can fill four different positions with these choices")
		}
		o, basis := src.optimiser(in.Goal, weights)
		return struct {
			Basis
			analytics.Recommendation
		}{basis, o.Recommend(candidates, in.Limit)}, nil
	}})
}

func (s *source) options(ctx context.Context, choices []Choice) ([]analytics.Option, error) {
	people := make([]string, len(choices))
	for i, c := range choices {
		people[i] = c.PlayerID
	}
	bad, err := s.checkPeople(ctx, people)
	if err != nil {
		return nil, err
	}
	out := make([]analytics.Option, len(choices))
	for i, c := range choices {
		field := fmt.Sprintf("members[%d]", i)
		o := analytics.Option{PlayerID: c.PlayerID, Builds: unique(c.BuildIDs), Positions: unique(c.Positions)}
		for n, id := range c.BuildIDs {
			bad = append(bad, s.checkBuild(fmt.Sprintf("%s.build_ids[%d]", field, n), c.PlayerID, id)...)
		}
		for n, p := range c.Positions {
			if !slices.Contains(analytics.Positions, p) {
				bad = append(bad, unknownPosition(fmt.Sprintf("%s.positions[%d]", field, n)))
			}
		}
		if len(o.Positions) == 0 {
			o.Positions = analytics.Positions
		}
		if len(o.Builds) == 0 {
			for id, b := range s.names.Builds {
				if b.PlayerID == c.PlayerID && !b.Archived {
					o.Builds = append(o.Builds, id)
				}
			}
			if len(o.Builds) == 0 {
				bad = append(bad, fault.Field{Field: field + ".build_ids", Code: "no_builds", Message: "This player has no active build"})
			}
		}
		out[i] = o
	}
	if bad != nil {
		return nil, fault.Invalid(bad...)
	}
	return out, nil
}

func unique(list []string) []string {
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}
