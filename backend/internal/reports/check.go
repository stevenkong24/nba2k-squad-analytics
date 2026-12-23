package reports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Check computes every current snapshot again and describes each that differs. With repair it deletes those, so the
// next read computes them.
func Check(ctx context.Context, s *Service, repair bool) (problems []string, checked int, err error) {
	q := db.New(s.pool)
	stored, err := q.ListCurrentSnapshots(ctx, analytics.FormulaVersion)
	if err != nil {
		return nil, 0, fmt.Errorf("list snapshots: %w", err)
	}
	fresh := &Service{pool: s.pool, fresh: true}
	for _, row := range stored {
		name := fmt.Sprintf("snapshot %s %q of squad %s", row.SubjectType, row.SubjectKey, row.SquadID)
		problem := ""
		report, err := fresh.again(ctx, row)
		switch {
		case ctx.Err() != nil:
			return nil, 0, ctx.Err()
		case err != nil:
			problem = fmt.Sprintf("%s cannot be computed again: %v", name, err)
		case report.DataRevision != row.DataRevision: // the data changed meanwhile, so this snapshot is no longer served
		case !sameJSON(report.Data, row.Payload):
			problem = name + " differs from its source"
		}
		if problem == "" {
			continue
		}
		problems = append(problems, problem)
		if repair {
			if err := q.DeleteSnapshot(ctx, db.DeleteSnapshotParams{SquadID: row.SquadID, SubjectType: row.SubjectType, SubjectKey: row.SubjectKey}); err != nil {
				return nil, 0, fmt.Errorf("delete snapshot: %w", err)
			}
		}
	}
	return problems, len(stored), nil
}

func sameJSON(a, b []byte) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

// again repeats the request that a snapshot came from. Each key is written by the method called here.
func (s *Service) again(ctx context.Context, row db.AnalyticsSnapshot) (Report, error) {
	parts := strings.Split(row.SubjectKey, ":")
	order := func(p []string) (o Order, ok bool) {
		if len(p) != 4 {
			return o, false
		}
		var n [3]int
		for i := range n {
			var err error
			if n[i], err = strconv.Atoi(p[i+1]); err != nil {
				return o, false
			}
		}
		return Order{Metric: p[0], MinGames: n[0], Limit: int32(n[1]), Offset: int32(n[2])}, true //nolint:gosec // written from int32
	}
	switch row.SubjectType {
	case "overview":
		return s.Overview(ctx, row.SquadID, Scope{})
	case "ratings":
		return s.Ratings(ctx, row.SquadID, Scope{})
	case "sessions":
		return s.Sessions(ctx, row.SquadID, Scope{})
	case "wrapped":
		return s.Wrapped(ctx, row.SquadID, Scope{})
	case "closeness":
		return s.Closeness(ctx, row.SquadID, Scope{})
	case "session_order":
		return s.SessionOrder(ctx, row.SquadID, Scope{})
	case "balance":
		return s.Balance(ctx, row.SquadID, Scope{})
	case "careers":
		return s.Careers(ctx, row.SquadID, Scope{})
	case "consistency":
		return s.Consistency(ctx, row.SquadID, Scope{})
	case "outcomes":
		return s.Outcomes(ctx, row.SquadID, Scope{})
	case "quarters":
		return s.Quarters(ctx, row.SquadID, Scope{})
	case "lines":
		return s.Lines(ctx, row.SquadID, Scope{})
	case playerKind + "_games", buildKind + "_games":
		return s.Games(ctx, row.SquadID, strings.TrimSuffix(row.SubjectType, "_games"), row.SubjectKey, Scope{})
	case playerKind, buildKind:
		return s.Person(ctx, row.SquadID, row.SubjectType, row.SubjectKey, Scope{})
	case lineupKind:
		return s.Lineup(ctx, row.SquadID, row.SubjectKey, Scope{})
	case "teammates":
		if len(parts) == 3 {
			return s.Teammates(ctx, row.SquadID, parts[0], parts[1], parts[2], Scope{})
		}
	case "players", "builds":
		if o, ok := order(parts); ok {
			return s.People(ctx, row.SquadID, strings.TrimSuffix(row.SubjectType, "s"), o, Scope{})
		}
	case "lineups":
		if size, err := strconv.Atoi(parts[0]); err == nil && len(parts) == 6 {
			if o, ok := order(parts[2:]); ok {
				return s.Lineups(ctx, row.SquadID, LineupSearch{Size: size, Group: parts[1]}, o, Scope{})
			}
		}
	case "matchups":
		if len(parts) == 2 {
			return s.Matchups(ctx, row.SquadID, MatchupSearch{By: parts[0], ConfirmedOnly: parts[1] == "true"}, Scope{})
		}
	}
	return Report{}, errors.New("unknown kind or key")
}
