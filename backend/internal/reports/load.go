// Package reports reads verified games, lets analytics compute results from them, and keeps those results for reuse.
package reports

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
)

// source is every verified game that counts, oldest first.
type source struct {
	games   []*analytics.Game
	winRate float64
	names   Names
	q       *db.Queries
	squadID pgtype.UUID
}

// Names are read again for each response, because renaming changes no statistic.
type Names struct {
	Players map[string]string    `json:"players"`
	Builds  map[string]BuildName `json:"builds"`
}

// BuildName is what a reader needs to recognise a build.
type BuildName struct {
	PlayerID string `json:"player_id"`
	Nickname string `json:"nickname"`
	Position string `json:"position"`
	Archived bool   `json:"archived"`
}

func loadNames(ctx context.Context, q *db.Queries, squadID pgtype.UUID, edition *string) (Names, error) {
	out := Names{map[string]string{}, map[string]BuildName{}}
	people, err := q.ListSquadPeople(ctx, squadID)
	if err != nil {
		return out, fmt.Errorf("list players: %w", err)
	}
	ids := make([]pgtype.UUID, len(people))
	for i, p := range people {
		ids[i], out.Players[p.ID.String()] = p.ID, p.DisplayName
	}
	builds, err := q.ListBuildsOfPlayers(ctx, db.ListBuildsOfPlayersParams{PlayerIds: ids, Edition: edition})
	if err != nil {
		return out, fmt.Errorf("list builds: %w", err)
	}
	for _, b := range builds {
		out.Builds[b.ID.String()] = BuildName{b.PlayerID.String(), b.Nickname, b.Position, b.ArchivedAt != nil}
	}
	return out, nil
}

// rowsOf collects the rows of one game.
type rowsOf struct {
	ours, opponents, ai []analytics.Line
	members             []db.ListCountedRowsRow
	rivals              []matchups.Opponent
	lines               map[pgtype.UUID]analytics.Line
	totals              map[string]analytics.Line
	guest               bool
}

// loadGames needs a transaction that sees one moment, so the games and their rows belong together.
func loadGames(ctx context.Context, q *db.Queries, squadID pgtype.UUID, edition *string) ([]*analytics.Game, error) {
	counted, err := q.ListCountedGames(ctx, db.ListCountedGamesParams{SquadID: squadID, Edition: edition})
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	rows, err := q.ListCountedRows(ctx, squadID)
	if err != nil {
		return nil, fmt.Errorf("list participants: %w", err)
	}
	totals, err := q.ListCountedTotals(ctx, squadID)
	if err != nil {
		return nil, fmt.Errorf("list team statistics: %w", err)
	}
	assignments, err := q.ListCountedAssignments(ctx, squadID)
	if err != nil {
		return nil, fmt.Errorf("list assignments: %w", err)
	}
	stored := matchups.Records(assignments)

	byGame := map[pgtype.UUID]*rowsOf{}
	for _, g := range counted {
		byGame[g.ID] = &rowsOf{lines: map[pgtype.UUID]analytics.Line{}, totals: map[string]analytics.Line{}}
	}
	for _, r := range rows {
		g := byGame[r.GameID]
		if g == nil {
			continue // another edition
		}
		line := lineOf(r.Pts, r.Reb, r.Ast, r.Stl, r.Blk, r.Pf, r.Tov, r.Fgm, r.Fga, r.Tpm, r.Tpa, r.Ftm, r.Fta)
		if r.Side == "opponent" {
			g.opponents, g.lines[r.ID] = append(g.opponents, line), line
			g.rivals = append(g.rivals, matchups.Opponent{ID: r.ID, Position: r.PositionPlayed})
			continue
		}
		g.ours, g.lines[r.ID] = append(g.ours, line), line
		switch {
		case r.IsAi:
			g.ai = append(g.ai, line)
		case r.PlayerID.Valid:
			g.members = append(g.members, r)
		default:
			g.guest = true
		}
	}
	for _, t := range totals {
		if g := byGame[t.GameID]; g != nil {
			g.totals[t.Side] = lineOf(t.Pts, t.Reb, t.Ast, t.Stl, t.Blk, t.Pf, t.Tov, t.Fgm, t.Fga, t.Tpm, t.Tpa, t.Ftm, t.Fta)
		}
	}

	out := make([]*analytics.Game, len(counted))
	for i, row := range counted {
		r := byGame[row.ID]
		ours, oursDiffer := analytics.TeamLine(r.totals["ours"], r.ours)
		theirs, theirsDiffer := analytics.TeamLine(r.totals["opponent"], r.opponents)
		g := &analytics.Game{ID: row.ID.String(), AddedAt: row.CreatedAt, PlayedAt: row.PlayedAt, Won: row.Result == "win", EndedEarly: row.EndedEarly,
			Scored: int(row.OurScore), Conceded: int(row.OpponentScore), Ours: analytics.SubtractAI(ours, r.ai...), Opponent: theirs,
			Guest: r.guest, Conflict: oursDiffer || theirsDiffer}
		if g.Periods, err = periodsOf(row.Metadata); err != nil {
			return nil, err
		}
		for _, m := range r.members {
			g.Members = append(g.Members, analytics.Member{PlayerID: m.PlayerID.String(), BuildID: m.BuildID.String(),
				Position: text(m.PositionPlayed), BuildPosition: text(m.BuildPosition), LeftEarly: m.LeftEarly, Line: r.lines[m.ID], Guarded: guarded(m, r, stored)})
		}
		for _, o := range r.rivals {
			if o.Position != nil {
				g.OpponentPositions = append(g.OpponentPositions, *o.Position)
			}
		}
		out[i] = g
	}
	return out, nil
}

func periodsOf(metadata []byte) ([]analytics.Period, error) {
	quarters, err := games.QuartersOf(metadata)
	if err != nil {
		return nil, err
	}
	at := func(side []*int16, i int) *int {
		if i >= len(side) {
			return nil
		}
		return number(side[i])
	}
	out := make([]analytics.Period, max(len(quarters.Ours), len(quarters.Opponent)))
	for i := range out {
		out[i] = analytics.Period{Ours: at(quarters.Ours, i), Theirs: at(quarters.Opponent, i)}
	}
	return out, nil
}

func guarded(m db.ListCountedRowsRow, r *rowsOf, stored map[pgtype.UUID]*matchups.Record) analytics.Guarded {
	record := stored[m.ID]
	class, ids, _ := matchups.Classify(m.PositionPlayed, r.rivals, record)
	out := analytics.Guarded{Classification: string(class), Open: class == matchups.Unavailable && record == nil}
	for _, id := range ids {
		for _, o := range r.rivals {
			if o.ID == id {
				out.Opponents = append(out.Opponents, analytics.Rival{Position: text(o.Position), Line: r.lines[id]})
			}
		}
	}
	return out
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func number(v *int16) *int {
	if v == nil {
		return nil
	}
	i := int(*v)
	return &i
}

func lineOf(pts, reb, ast, stl, blk, pf, tov, fgm, fga, tpm, tpa, ftm, fta *int16) analytics.Line {
	n := number
	return analytics.Line{Pts: n(pts), Reb: n(reb), Ast: n(ast), Stl: n(stl), Blk: n(blk), PF: n(pf), Tov: n(tov),
		FGM: n(fgm), FGA: n(fga), TPM: n(tpm), TPA: n(tpa), FTM: n(ftm), FTA: n(fta)}
}

// lineups returns the lineups of one size that played in the loaded games.
func (s *source) lineups(ctx context.Context, size int16) ([]analytics.Lineup, error) {
	places, err := s.q.ListLineupPlaces(ctx, s.squadID)
	if err != nil {
		return nil, fmt.Errorf("list lineups: %w", err)
	}
	links, err := s.q.ListLineupLinks(ctx, s.squadID)
	if err != nil {
		return nil, fmt.Errorf("list lineup games: %w", err)
	}
	played := map[pgtype.UUID]map[string]bool{}
	for _, l := range links {
		if played[l.GameID] == nil {
			played[l.GameID] = map[string]bool{}
		}
		played[l.GameID][l.LineupID.String()] = true
	}
	at := map[string]*analytics.Lineup{}
	var order []string
	for _, p := range places {
		if size != 0 && p.Size != size {
			continue
		}
		id := p.LineupID.String()
		if at[id] == nil {
			at[id] = &analytics.Lineup{ID: id}
			order = append(order, id)
		}
		at[id].Members = append(at[id].Members, analytics.Place{PlayerID: p.PlayerID.String(), BuildID: p.BuildID.String(), Position: p.PositionPlayed})
	}
	for _, g := range s.games { // keeps each lineup's games in order
		var id pgtype.UUID
		if err := id.Scan(g.ID); err != nil {
			return nil, fmt.Errorf("read game ID: %w", err)
		}
		for lineup := range played[id] {
			if l := at[lineup]; l != nil {
				l.Games = append(l.Games, g)
			}
		}
	}
	out := []analytics.Lineup{}
	for _, id := range order {
		if len(at[id].Games) > 0 {
			out = append(out, *at[id])
		}
	}
	return out, nil
}
