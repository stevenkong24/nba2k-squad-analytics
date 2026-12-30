package games

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
)

// Game is a verified game.
type Game struct {
	ID           pgtype.UUID `json:"id"`
	SquadID      pgtype.UUID `json:"squad_id"`
	Edition      string      `json:"edition"`
	IngestionID  pgtype.UUID `json:"ingestion_id"`
	Revision     int32       `json:"revision"`
	Participants []Player    `json:"participants"` // replaces the list in Input
	Input
	UploadIDs []pgtype.UUID `json:"upload_ids"`
	PlayedAt  *time.Time    `json:"played_at"` // from the screenshot's name; null when it has none
	VoidedAt  *time.Time    `json:"voided_at"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// Player is a participant with the names behind its IDs.
type Player struct {
	ID pgtype.UUID `json:"id"`
	Participant
	PlayerName    *string `json:"player_name"`
	BuildNickname *string `json:"build_nickname"`
}

// Duplicate is a recorded game that looks the same.
type Duplicate struct {
	GameID    pgtype.UUID `json:"game_id"`
	CreatedAt time.Time   `json:"created_at"`
	Exact     bool        `json:"exact"`
}

var errDuplicate = fault.New(fault.DuplicateGame, "This game was already recorded")

// Check validates a game of a squad and looks for recorded games like it, other than except.
func Check(ctx context.Context, q *db.Queries, squadID pgtype.UUID, edition string, in Input, except pgtype.UUID) ([]fault.Finding, []Duplicate, error) {
	known := Roster{map[pgtype.UUID]bool{}, map[pgtype.UUID]BuildOwner{}}
	var playerIDs, buildIDs []pgtype.UUID
	for _, p := range in.Participants {
		if p.PlayerID.Valid {
			playerIDs = append(playerIDs, p.PlayerID)
		}
		if p.BuildID.Valid {
			buildIDs = append(buildIDs, p.BuildID)
		}
	}
	players, err := q.ListExistingPlayers(ctx, playerIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("read players: %w", err)
	}
	for _, id := range players {
		known.Players[id] = true
	}
	builds, err := q.ListBuildOwners(ctx, buildIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("read builds: %w", err)
	}
	for _, b := range builds {
		known.Builds[b.ID] = BuildOwner{b.PlayerID, b.Edition}
	}
	findings := Validate(in, edition, known)

	duplicates, err := duplicatesOf(ctx, q, squadID, edition, in, except)
	if err != nil {
		return nil, nil, err
	}
	if len(duplicates) > 0 {
		f := fault.Warn("our_score", "likely_duplicate", "A game with this score and mostly the same players was already recorded")
		if slices.ContainsFunc(duplicates, func(d Duplicate) bool { return d.Exact }) {
			f = fault.Block("our_score", string(fault.DuplicateGame), errDuplicate.Message)
		}
		findings = append(findings, f)
	}
	return findings, duplicates, nil
}

func duplicatesOf(ctx context.Context, q *db.Queries, squadID pgtype.UUID, edition string, in Input, except pgtype.UUID) ([]Duplicate, error) {
	if in.OurScore == nil || in.OpponentScore == nil {
		return nil, nil
	}
	rows, err := q.ListGamesWithScore(ctx, db.ListGamesWithScoreParams{SquadID: squadID, Edition: edition, OurScore: *in.OurScore, OpponentScore: *in.OpponentScore})
	if err != nil {
		return nil, fmt.Errorf("find duplicates: %w", err)
	}
	var tags []string
	for _, p := range in.Participants {
		if p.Gamertag != nil && !p.IsAI {
			tags = append(tags, p.Side+":"+strings.ToLower(*p.Gamertag))
		}
	}
	print := fingerprint(edition, in)
	var out []Duplicate
	for _, r := range rows {
		if r.ID == except {
			continue
		}
		shared := 0
		for _, tag := range tags {
			if slices.Contains(r.Gamertags, tag) {
				shared++
			}
		}
		exact := print != nil && r.Fingerprint != nil && *print == *r.Fingerprint
		if exact || 2*shared >= min(len(tags), len(r.Gamertags)) {
			out = append(out, Duplicate{r.ID, r.CreatedAt, exact})
		}
	}
	return out, nil
}

// fingerprint identifies a game by edition, score and each side's gamertags with points. It is nil when any is missing.
func fingerprint(edition string, in Input) *string {
	if in.OurScore == nil || in.OpponentScore == nil || len(in.Participants) == 0 {
		return nil
	}
	rows := make([]string, len(in.Participants))
	for i, p := range in.Participants {
		if p.Gamertag == nil || p.Stats.Pts == nil {
			return nil
		}
		rows[i] = fmt.Sprintf("%s:%q:%d", p.Side, strings.ToLower(*p.Gamertag), *p.Stats.Pts)
	}
	slices.Sort(rows)
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d|%d|%s", edition, *in.OurScore, *in.OpponentScore, strings.Join(rows, "|")))
	text := hex.EncodeToString(sum[:])
	return &text
}

// Create records a game through q, which must belong to a transaction. Check must have accepted it in that transaction.
func Create(ctx context.Context, q *db.Queries, squadID, ingestionID pgtype.UUID, edition string, in Input) (Game, error) {
	metadata, err := encodeMetadata(in)
	if err != nil {
		return Game{}, err
	}
	id, err := q.InsertGame(ctx, db.InsertGameParams{SquadID: squadID, Edition: edition, IngestionID: ingestionID, OurScore: *in.OurScore,
		OpponentScore: *in.OpponentScore, Result: *in.Result, EndedEarly: in.EndedEarly, OpponentName: in.OpponentName,
		Metadata: metadata, Fingerprint: fingerprint(edition, in)})
	if err != nil {
		return Game{}, saveError(err)
	}
	for _, p := range in.Participants {
		if err := insertParticipant(ctx, q, id, p); err != nil {
			return Game{}, err
		}
	}
	if err := insertTeamStats(ctx, q, id, in.TeamStats); err != nil {
		return Game{}, err
	}
	if err := lineups.Sync(ctx, q, id); err != nil {
		return Game{}, err
	}
	out, err := Get(ctx, q, squadID, id)
	if err != nil {
		return Game{}, err
	}
	return out, audit.Record(ctx, q, audit.Entry{SquadID: squadID, EntityType: "game", EntityID: id, Action: "confirmed", After: out})
}

type metadata struct {
	Quarters Sides[[]*int16] `json:"quarters"`
}

// QuartersOf reads the quarter scores from the metadata column of a game.
func QuartersOf(column []byte) (Sides[[]*int16], error) {
	var m metadata
	if err := json.Unmarshal(column, &m); err != nil {
		return m.Quarters, fmt.Errorf("read metadata: %w", err)
	}
	return m.Quarters, nil
}

func encodeMetadata(in Input) ([]byte, error) {
	b, err := json.Marshal(metadata{in.Quarters})
	if err != nil {
		return nil, fmt.Errorf("encode metadata: %w", err)
	}
	return b, nil
}

type extra struct {
	Grade *string `json:"grade"`
}

func insertParticipant(ctx context.Context, q *db.Queries, gameID pgtype.UUID, p Participant) error {
	id, err := q.InsertParticipant(ctx, db.InsertParticipantParams{GameID: gameID, Side: p.Side, Slot: p.Slot, Gamertag: p.Gamertag,
		IsAi: p.IsAI, PlayerID: p.PlayerID, BuildID: p.BuildID, PositionPlayed: p.PositionPlayed, LeftEarly: p.LeftEarly})
	if err != nil {
		return fmt.Errorf("insert participant: %w", err)
	}
	return insertStats(ctx, q, id, p)
}

func insertStats(ctx context.Context, q *db.Queries, id pgtype.UUID, p Participant) error {
	more, err := json.Marshal(extra{p.Grade})
	if err != nil {
		return fmt.Errorf("encode extra statistics: %w", err)
	}
	s := p.Stats
	if err := q.InsertPlayerStats(ctx, db.InsertPlayerStatsParams{ParticipantID: id, Pts: s.Pts, Reb: s.Reb, Ast: s.Ast, Stl: s.Stl, Blk: s.Blk,
		Pf: s.Pf, Tov: s.Tov, Fgm: s.Fgm, Fga: s.Fga, Tpm: s.Tpm, Tpa: s.Tpa, Ftm: s.Ftm, Fta: s.Fta, Extra: more}); err != nil {
		return fmt.Errorf("insert statistics: %w", err)
	}
	return nil
}

// insertTeamStats leaves out a side without any total, because no totals row was visible.
func insertTeamStats(ctx context.Context, q *db.Queries, gameID pgtype.UUID, totals Sides[StatLine]) error {
	for side, s := range map[string]StatLine{Ours: totals.Ours, Opponent: totals.Opponent} {
		if s == (StatLine{}) {
			continue
		}
		if err := q.InsertTeamStats(ctx, db.InsertTeamStatsParams{GameID: gameID, Side: side, Pts: s.Pts, Reb: s.Reb, Ast: s.Ast, Stl: s.Stl,
			Blk: s.Blk, Pf: s.Pf, Tov: s.Tov, Fgm: s.Fgm, Fga: s.Fga, Tpm: s.Tpm, Tpa: s.Tpa, Ftm: s.Ftm, Fta: s.Fta}); err != nil {
			return fmt.Errorf("insert team statistics: %w", err)
		}
	}
	return nil
}

// Get returns a squad's game, voided or not.
func Get(ctx context.Context, q *db.Queries, squadID, id pgtype.UUID) (Game, error) {
	row, err := q.GetGame(ctx, db.GetGameParams{SquadID: squadID, ID: id})
	return one(ctx, q, row, err)
}

// FromIngestion returns the game that an ingestion created.
func FromIngestion(ctx context.Context, q *db.Queries, squadID, ingestionID pgtype.UUID) (Game, error) {
	row, err := q.GetGameByIngestion(ctx, db.GetGameByIngestionParams{SquadID: squadID, IngestionID: ingestionID})
	return one(ctx, q, row, err)
}

func one(ctx context.Context, q *db.Queries, row db.Game, err error) (Game, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return Game{}, fault.New(fault.NotFound, "No such game")
	} else if err != nil {
		return Game{}, fmt.Errorf("read game: %w", err)
	}
	out, err := complete(ctx, q, row)
	if err != nil {
		return Game{}, err
	}
	return out[0], nil
}

// complete adds participants and statistics to games, with the same few queries however many there are.
func complete(ctx context.Context, q *db.Queries, rows ...db.Game) ([]Game, error) {
	ids := make([]pgtype.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	participants, err := q.ListParticipants(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list participants: %w", err)
	}
	totals, err := q.ListTeamStats(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list team statistics: %w", err)
	}
	uploads, err := q.ListGameUploads(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list screenshots: %w", err)
	}
	out, at := make([]Game, len(rows)), map[pgtype.UUID]*Game{}
	for i, r := range rows {
		quarters, err := QuartersOf(r.Metadata)
		if err != nil {
			return nil, err
		}
		out[i] = Game{ID: r.ID, SquadID: r.SquadID, Edition: r.Edition, IngestionID: r.IngestionID, Revision: r.Revision, Participants: []Player{}, UploadIDs: []pgtype.UUID{},
			Input: Input{OurScore: &r.OurScore, OpponentScore: &r.OpponentScore, Result: &r.Result, EndedEarly: r.EndedEarly,
				OpponentName: r.OpponentName, Quarters: quarters},
			PlayedAt: r.PlayedAt, VoidedAt: r.VoidedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
		at[r.ID] = &out[i]
	}
	for _, r := range participants {
		p, s := r.GameParticipant, r.PlayerGameStat
		var e extra
		if err := json.Unmarshal(s.Extra, &e); err != nil {
			return nil, fmt.Errorf("read extra statistics: %w", err)
		}
		g := at[p.GameID]
		g.Participants = append(g.Participants, Player{ID: p.ID, PlayerName: r.PlayerName, BuildNickname: r.BuildNickname,
			Participant: Participant{Side: p.Side, Slot: p.Slot, Gamertag: p.Gamertag, IsAI: p.IsAi, PlayerID: p.PlayerID, BuildID: p.BuildID,
				PositionPlayed: p.PositionPlayed, LeftEarly: p.LeftEarly, Grade: e.Grade,
				Stats: StatLine{s.Pts, s.Reb, s.Ast, s.Stl, s.Blk, s.Pf, s.Tov, s.Fgm, s.Fga, s.Tpm, s.Tpa, s.Ftm, s.Fta}}})
	}
	for _, u := range uploads {
		at[u.GameID].UploadIDs = append(at[u.GameID].UploadIDs, u.UploadID)
	}
	for _, t := range totals {
		line := StatLine{t.Pts, t.Reb, t.Ast, t.Stl, t.Blk, t.Pf, t.Tov, t.Fgm, t.Fga, t.Tpm, t.Tpa, t.Ftm, t.Fta}
		if t.Side == Ours {
			at[t.GameID].TeamStats.Ours = line
		} else {
			at[t.GameID].TeamStats.Opponent = line
		}
	}
	return out, nil
}

// saveError explains a duplicate that another request recorded since Check.
func saveError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "games_active_fingerprint" {
		return errDuplicate
	}
	return fmt.Errorf("save game: %w", err)
}
