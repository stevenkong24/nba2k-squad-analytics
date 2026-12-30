package reports

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
)

// The kinds of subject.
const (
	squadKind    = "squad"
	playerKind   = "player"
	buildKind    = "build"
	lineupKind   = "lineup"
	defenderKind = "defender"
)

// Overview describes the whole squad.
func (s *Service) Overview(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "overview", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.NewOverview(src.games), nil
	}})
}

// Person is a player or a build.
type Person struct {
	analytics.Summary
	Positions []analytics.PositionSplit `json:"positions"`
	Builds    []analytics.Entry         `json:"builds,omitempty"` // of a player
	Matchups  analytics.Coverage        `json:"matchups"`         // behind matchup_plus_minus
	LeftEarly analytics.LeftEarly       `json:"left_early"`
	// Compatibility lists teammates' builds by the adjusted win rate of the pair. Only for a build.
	Compatibility []Pair `json:"compatibility,omitempty"`
}

// Pair is how a build did together with a teammate's build.
type Pair struct {
	BuildID string           `json:"build_id"`
	Rank    *int             `json:"rank"`
	Record  analytics.Record `json:"record"`
}

func buildOf(m analytics.Member) string { return m.BuildID }

// subject returns the games of a player or a build. An unknown one is an error, one without games is not.
func (s *source) subject(kind, id string) ([]analytics.Appearance, error) {
	if kind == buildKind {
		if _, ok := s.names.Builds[id]; !ok {
			return nil, missing("build")
		}
		return analytics.Appearances(s.games, func(m analytics.Member) bool { return m.BuildID == id }), nil
	}
	if _, ok := s.names.Players[id]; !ok {
		return nil, missing("player")
	}
	return analytics.Appearances(s.games, func(m analytics.Member) bool { return m.PlayerID == id }), nil
}

// Person describes a "player" or a "build".
func (s *Service) Person(ctx context.Context, squadID pgtype.UUID, kind, id string, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: kind, key: id, scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		list, err := src.subject(kind, id)
		if err != nil {
			return nil, err
		}
		out := Person{Summary: analytics.PlayerSummary(list, src.winRate), Positions: analytics.ByPosition(list, src.winRate),
			Matchups: analytics.CoverageOf(list), LeftEarly: analytics.LeftEarlyOf(list)}
		if kind == playerKind {
			out.Builds = analytics.By(list, buildOf, src.winRate)
			return out, nil
		}
		var pairs []analytics.Entry
		for _, t := range analytics.WithAndWithout(list, buildOf, src.winRate) {
			pairs = append(pairs, analytics.Entry{ID: t.ID, Summary: t.With})
		}
		for _, e := range analytics.Rank(pairs, analytics.WinRateKey, 0) {
			out.Compatibility = append(out.Compatibility, Pair{e.ID, e.Rank, e.Record})
		}
		return out, nil
	}})
}

// Games lists every game of a player or build, newest first.
func (s *Service) Games(ctx context.Context, squadID pgtype.UUID, kind, id string, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: kind + "_games", key: id, scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		list, err := src.subject(kind, id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": analytics.GameLog(list)}, nil
	}})
}

// Lines lists every game line of the squad's players with records and milestones.
func (s *Service) Lines(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "lines", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.AllLines(analytics.Appearances(src.games, func(analytics.Member) bool { return true })), nil
	}})
}

// Sessions lists runs of games without a long break.
func (s *Service) Sessions(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "sessions", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.SessionsOf(src.games), nil
	}})
}

// Closeness compares close games with the others.
func (s *Service) Closeness(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "closeness", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.ClosenessOf(src.games, src.winRate), nil
	}})
}

// SessionOrder splits games by their place in the session.
func (s *Service) SessionOrder(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "session_order", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.SessionOrderOf(src.games, src.winRate), nil
	}})
}

// Balance compares balanced with top-heavy scoring.
func (s *Service) Balance(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "balance", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.BalanceOf(src.games, src.winRate), nil
	}})
}

// Careers adds up what each player did.
func (s *Service) Careers(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "careers", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return map[string]any{"items": analytics.CareersOf(src.games)}, nil
	}})
}

// Consistency says how much each player's games differ.
func (s *Service) Consistency(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "consistency", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return map[string]any{"items": analytics.ConsistencyOf(src.games)}, nil
	}})
}

// Outcomes compares the squad's wins with its losses.
func (s *Service) Outcomes(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "outcomes", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.NewOutcomes(src.games, src.winRate), nil
	}})
}

// Goals checks the squad's goals against its games. It is never kept, because changing a goal changes no game.
func (s *Service) Goals(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "goals", scope: scope, once: true, compute: func(ctx context.Context, src *source) (any, error) {
		rows, err := src.q.ListActiveGoals(ctx, squadID)
		if err != nil {
			return nil, fmt.Errorf("list goals: %w", err)
		}
		goals := make([]analytics.Goal, len(rows))
		for i, r := range rows {
			goals[i] = analytics.Goal{ID: r.ID.String(), Metric: r.Metric, Direction: r.Direction, Target: r.Target}
		}
		return analytics.GoalsOf(src.games, goals, src.winRate), nil
	}})
}

// Quarters says in which quarters games are won and lost.
func (s *Service) Quarters(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "quarters", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		return analytics.NewQuarters(src.games, src.winRate), nil
	}})
}

// Session recaps the session that a game belongs to.
func (s *Service) Session(ctx context.Context, squadID pgtype.UUID, gameID string, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "session", scope: scope, once: true, compute: func(ctx context.Context, src *source) (any, error) {
		lineups, err := src.lineups(ctx, 0)
		if err != nil {
			return nil, err
		}
		out, ok := analytics.SessionOf(src.games, lineups, gameID, src.winRate)
		if !ok {
			return nil, missing("session")
		}
		return out, nil
	}})
}

// Wrapped tells the season, for the squad and for each player.
func (s *Service) Wrapped(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "wrapped", scope: scope, compute: func(ctx context.Context, src *source) (any, error) {
		lineups, err := src.lineups(ctx, 0)
		if err != nil {
			return nil, err
		}
		return analytics.WrappedOf(src.games, lineups, analytics.SeasonEnd), nil
	}})
}

// Awards names the best players of each month in a time zone.
func (s *Service) Awards(ctx context.Context, squadID pgtype.UUID, tz string, scope Scope) (Report, error) {
	zone, err := ZoneOf(tz)
	if err != nil {
		return Report{}, err
	}
	return s.run(ctx, squadID, request{kind: "awards", scope: scope, once: true, compute: func(_ context.Context, src *source) (any, error) {
		return map[string]any{"items": analytics.MonthsOf(src.games, zone)}, nil
	}})
}

// ZoneOf reads the name of a time zone; an empty one is UTC.
func ZoneOf(name string) (*time.Location, error) {
	zone, err := time.LoadLocation(name)
	if err != nil || name == "Local" {
		return nil, invalid("tz", "unknown_zone", "Must be a time zone such as Europe/Amsterdam")
	}
	return zone, nil
}

// Story tells how one game went. A voided game has none, because it does not count.
func (s *Service) Story(ctx context.Context, squadID pgtype.UUID, id string, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "story", scope: scope, once: true, compute: func(_ context.Context, src *source) (any, error) {
		i := slices.IndexFunc(src.games, func(g *analytics.Game) bool { return g.ID == id })
		if i < 0 {
			return nil, missing("game")
		}
		return analytics.NewStory(src.games[i]), nil
	}})
}

// Teammates compares a player or build with and without each teammate, or each teammate's build.
func (s *Service) Teammates(ctx context.Context, squadID pgtype.UUID, kind, id, by string, scope Scope) (Report, error) {
	key := func(m analytics.Member) string { return m.PlayerID }
	switch by {
	case "", playerKind:
		by = playerKind
	case buildKind:
		key = buildOf
	default:
		return Report{}, invalid("by", "unknown_group", "Must be player or build")
	}
	return s.run(ctx, squadID, request{kind: "teammates", key: kind + ":" + id + ":" + by, scope: scope,
		compute: func(_ context.Context, src *source) (any, error) {
			list, err := src.subject(kind, id)
			if err != nil {
				return nil, err
			}
			return map[string]any{"relation": "association", "items": analytics.WithAndWithout(list, key, src.winRate)}, nil
		}})
}

// Order says how a list is ranked. Entries with fewer games than MinGames are left out.
type Order struct {
	Metric        string
	MinGames      int
	Limit, Offset int32
}

// Page is one page of a ranked list. Entries without a rank come last.
type Page[T any] struct {
	Metric string `json:"metric"`
	Items  []T    `json:"items"`
	Total  int    `json:"total"`
	Limit  int32  `json:"limit"`
	Offset int32  `json:"offset"`
}

func (o *Order) check(known func(string) bool) error {
	if o.Metric == "" {
		o.Metric = analytics.WinRateKey
	}
	if !known(o.Metric) {
		return invalid("metric", "unknown_metric", "This list has no such metric")
	}
	return nil
}

func (o Order) String() string {
	return fmt.Sprintf("%s:%d:%d:%d", o.Metric, o.MinGames, o.Limit, o.Offset)
}

func pageOf[T any](items []T, games func(T) int, o Order) Page[T] {
	items = slices.DeleteFunc(items, func(item T) bool { return games(item) < o.MinGames })
	from := min(int(o.Offset), len(items))
	return Page[T]{o.Metric, items[from:min(from+int(o.Limit), len(items))], len(items), o.Limit, o.Offset}
}

// People ranks the squad's players or builds. Somebody without games is listed too.
func (s *Service) People(ctx context.Context, squadID pgtype.UUID, kind string, o Order, scope Scope) (Report, error) {
	if err := o.check(analytics.PlayerMetric); err != nil {
		return Report{}, err
	}
	return s.run(ctx, squadID, request{kind: kind + "s", key: o.String(), scope: scope, once: o.MinGames != 0 || o.Offset != 0,
		compute: func(_ context.Context, src *source) (any, error) {
			entries := []analytics.Entry{}
			add := func(id string) error {
				list, err := src.subject(kind, id)
				entries = append(entries, analytics.Entry{ID: id, Summary: analytics.PlayerSummary(list, src.winRate)})
				return err
			}
			if kind == playerKind {
				for id := range src.names.Players {
					if err := add(id); err != nil {
						return nil, err
					}
				}
			} else {
				for id := range src.names.Builds {
					if err := add(id); err != nil {
						return nil, err
					}
				}
			}
			return pageOf(analytics.Rank(entries, o.Metric, o.MinGames), func(e analytics.Entry) int { return e.Record.Games }, o), nil
		}})
}

// Ratings rates and ranks the squad's builds.
func (s *Service) Ratings(ctx context.Context, squadID pgtype.UUID, scope Scope) (Report, error) {
	return s.run(ctx, squadID, request{kind: "ratings", scope: scope, compute: func(_ context.Context, src *source) (any, error) {
		positions := map[string]string{}
		for id, b := range src.names.Builds {
			positions[id] = b.Position
		}
		return map[string]any{"items": analytics.RateBuilds(src.games, positions)}, nil
	}})
}

// Compare puts two to four players, builds or lineups next to each other.
func (s *Service) Compare(ctx context.Context, squadID pgtype.UUID, kind string, ids []string, scope Scope) (Report, error) {
	if kind != playerKind && kind != buildKind && kind != lineupKind {
		return Report{}, invalid("type", "unknown_type", "Must be player, build or lineup")
	}
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	if len(ids) < 2 || len(ids) > 4 || len(slices.Compact(sorted)) != len(ids) {
		return Report{}, invalid("ids", "wrong_count", "Choose two to four different ones")
	}
	return s.run(ctx, squadID, request{kind: "compare", key: kind + ":" + strings.Join(ids, ","), scope: scope, once: true,
		compute: func(ctx context.Context, src *source) (any, error) {
			wrong := invalid("ids", "unknown", "Each must be a "+kind+" of this squad")
			if kind == lineupKind {
				lineups, err := src.lineups(ctx, 0)
				if err != nil {
					return nil, err
				}
				all := analytics.Combined(lineups, lineupKind, src.winRate)
				items := []analytics.LineupEntry{}
				for _, id := range ids {
					i := slices.IndexFunc(all, func(e analytics.LineupEntry) bool { return e.ID == id })
					if i < 0 {
						return nil, wrong
					}
					items = append(items, all[i])
				}
				return map[string]any{"type": kind, "items": items}, nil
			}
			items := []analytics.Entry{}
			for _, id := range ids {
				list, err := src.subject(kind, id)
				if err != nil {
					return nil, wrong
				}
				items = append(items, analytics.Entry{ID: id, Summary: analytics.PlayerSummary(list, src.winRate)})
			}
			return map[string]any{"type": kind, "items": items}, nil
		}})
}

// Trend asks for a series.
type Trend struct {
	Subject, ID, Metric string
	Bucket              string // game or week
	Zone                string // where weeks begin, such as Europe/Amsterdam
	ConfirmedOnly       bool   // for a defender
}

// Trend returns one metric of a subject over time.
func (s *Service) Trend(ctx context.Context, squadID pgtype.UUID, t Trend, scope Scope) (Report, error) {
	var zone *time.Location
	switch t.Bucket {
	case "", "game":
		t.Bucket = "game"
	case "week":
		var err error
		if zone, err = ZoneOf(t.Zone); err != nil {
			return Report{}, err
		}
	default:
		return Report{}, invalid("bucket", "unknown_bucket", "Must be game or week")
	}
	if !slices.Contains([]string{squadKind, playerKind, buildKind, lineupKind, defenderKind}, t.Subject) {
		return Report{}, invalid("subject", "unknown_subject", "Must be squad, player, build, lineup or defender")
	}
	return s.run(ctx, squadID, request{kind: "trends", scope: scope, once: true, compute: func(ctx context.Context, src *source) (any, error) {
		var points []analytics.Point
		switch t.Subject {
		case squadKind:
			points = analytics.TeamTrend(src.games, t.Metric, zone)
		case lineupKind:
			l, err := src.lineup(ctx, t.ID)
			if err != nil {
				return nil, err
			}
			points = analytics.TeamTrend(l.Games, t.Metric, zone)
		case defenderKind:
			list, err := src.subject(playerKind, t.ID)
			if err != nil {
				return nil, err
			}
			points = analytics.MatchupTrend(list, t.Metric, t.ConfirmedOnly, zone)
		default:
			list, err := src.subject(t.Subject, t.ID)
			if err != nil {
				return nil, err
			}
			points = analytics.PlayerTrend(list, t.Metric, zone)
		}
		if points == nil {
			return nil, invalid("metric", "unknown_metric", "This subject has no such metric")
		}
		return map[string]any{"subject": t.Subject, "metric": t.Metric, "bucket": t.Bucket, "points": points}, nil
	}})
}
