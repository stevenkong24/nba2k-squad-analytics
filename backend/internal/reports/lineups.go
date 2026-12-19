package reports

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
)

func (s *source) lineup(ctx context.Context, id string) (analytics.Lineup, error) {
	all, err := s.lineups(ctx, 0)
	if err != nil {
		return analytics.Lineup{}, err
	}
	i := slices.IndexFunc(all, func(l analytics.Lineup) bool { return l.ID == id })
	if i < 0 {
		return analytics.Lineup{}, missing("lineup")
	}
	return all[i], nil
}

// LineupSearch narrows a list of lineups. Player, build and position must fit the same member.
type LineupSearch struct {
	Size                        int
	Group                       string // empty for the full identity, or players, build or position
	PlayerID, BuildID, Position string
}

// Lineups ranks lineups or groups of them.
func (s *Service) Lineups(ctx context.Context, squadID pgtype.UUID, f LineupSearch, o Order, edition *string) (Report, error) {
	if f.Size < 2 || f.Size > 4 {
		return Report{}, invalid("size", "wrong_size", "Must be from 2 to 4")
	}
	if f.Group == "" {
		f.Group = lineupKind
	}
	if !slices.Contains([]string{lineupKind, "players", buildKind, "position"}, f.Group) {
		return Report{}, invalid("group", "unknown_group", "Cannot group by this")
	}
	if err := o.check(analytics.TeamMetric); err != nil {
		return Report{}, err
	}
	plain := f.PlayerID == "" && f.BuildID == "" && f.Position == "" && o.MinGames == 0 && o.Offset == 0
	return s.run(ctx, squadID, request{kind: "lineups", key: fmt.Sprintf("%d:%s:%s", f.Size, f.Group, o), edition: edition, once: !plain,
		compute: func(ctx context.Context, src *source) (any, error) {
			all, err := src.lineups(ctx, int16(f.Size)) //nolint:gosec // checked above
			if err != nil {
				return nil, err
			}
			all = slices.DeleteFunc(all, func(l analytics.Lineup) bool {
				return !slices.ContainsFunc(l.Members, func(p analytics.Place) bool {
					return (f.PlayerID == "" || p.PlayerID == f.PlayerID) && (f.BuildID == "" || p.BuildID == f.BuildID) &&
						(f.Position == "" || p.Position == f.Position)
				})
			})
			ranked := analytics.RankLineups(analytics.Combined(all, f.Group, src.winRate), o.Metric, o.MinGames)
			return pageOf(ranked, func(e analytics.LineupEntry) int { return e.Record.Games }, o), nil
		}})
}

// LineupDetail is everything about one lineup.
type LineupDetail struct {
	analytics.LineupEntry
	MemberSummaries []analytics.LineupMember `json:"member_summaries"`
	Company         []analytics.Company      `json:"company"`
	Games           []analytics.Result       `json:"games"`
}

// Lineup describes one lineup.
func (s *Service) Lineup(ctx context.Context, squadID pgtype.UUID, id string, edition *string) (Report, error) {
	return s.run(ctx, squadID, request{kind: lineupKind, key: id, edition: edition, compute: func(ctx context.Context, src *source) (any, error) {
		l, err := src.lineup(ctx, id)
		if err != nil {
			return nil, err
		}
		return LineupDetail{analytics.Combined([]analytics.Lineup{l}, lineupKind, src.winRate)[0], analytics.MembersOf(l, src.winRate),
			analytics.CompanyOf(l, src.winRate), analytics.ResultsOf(l.Games)}, nil
	}})
}

// MatchupSearch narrows matchups.
type MatchupSearch struct {
	By                                            string // defender, build or position
	ConfirmedOnly                                 bool
	PlayerID, BuildID, Position, OpponentPosition string
}

// matchupNote always accompanies matchup plus/minus.
const matchupNote = "Points scored minus points by the player guarded. Help defence and switches are not visible, so it does not isolate one defender."

// openShown is how many games without a matchup a report lists.
const openShown = 10

// Matchups describes what opponents did against whoever guarded them.
func (s *Service) Matchups(ctx context.Context, squadID pgtype.UUID, f MatchupSearch, edition *string) (Report, error) {
	if f.By == "" {
		f.By = defenderKind
	}
	if !slices.Contains([]string{defenderKind, buildKind, "position"}, f.By) {
		return Report{}, invalid("by", "unknown_group", "Must be defender, build or position")
	}
	plain := f.PlayerID == "" && f.BuildID == "" && f.Position == "" && f.OpponentPosition == ""
	return s.run(ctx, squadID, request{kind: "matchups", key: fmt.Sprintf("%s:%t", f.By, f.ConfirmedOnly), edition: edition, once: !plain,
		compute: func(_ context.Context, src *source) (any, error) {
			list := analytics.Appearances(src.games, func(m analytics.Member) bool {
				return (f.PlayerID == "" || m.PlayerID == f.PlayerID) && (f.BuildID == "" || m.BuildID == f.BuildID) &&
					(f.Position == "" || m.Position == f.Position) &&
					(f.OpponentPosition == "" || slices.ContainsFunc(m.Guarded.Opponents, func(r analytics.Rival) bool { return r.Position == f.OpponentPosition }))
			})
			open := analytics.OpenGames(list)
			return map[string]any{"open_total": len(open), "open_games": open[:min(len(open), openShown)], "by": f.By, "confirmed_only": f.ConfirmedOnly, "note": matchupNote,
				"coverage": analytics.CoverageOf(list), "items": analytics.DefenceBy(list, f.By, f.ConfirmedOnly)}, nil
		}})
}
