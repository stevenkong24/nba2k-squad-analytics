package games

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const (
	teamSize      = 5
	maxCount      = 999 // only catches typing mistakes
	maxTextLength = 60
	maxQuarters   = 12 // four and any overtime
)

// Roster is what is known about the players and builds that a game names.
type Roster struct {
	Players map[pgtype.UUID]bool
	Builds  map[pgtype.UUID]BuildOwner
}

// BuildOwner says whose build it is and in which edition.
type BuildOwner struct {
	PlayerID pgtype.UUID
	Edition  string
}

// Validate applies the rules of docs/screenshot-ingestion.md. It never changes a value, and skips a rule when one of its
// inputs is missing.
func Validate(in Input, edition string, known Roster) []fault.Finding {
	out := []fault.Finding{}
	add := func(f fault.Finding) { out = append(out, f) }
	text := func(field string, value *string) {
		if value != nil && (*value == "" || utf8.RuneCountInString(*value) > maxTextLength || strings.ContainsRune(*value, 0)) {
			add(fault.Block(field, "invalid_text", fmt.Sprintf("Must be from 1 to %d characters", maxTextLength)))
		}
	}
	count := func(field string, value *int16) {
		if value != nil && (*value < 0 || *value > maxCount) {
			add(fault.Block(field, "out_of_range", fmt.Sprintf("Must be from 0 to %d", maxCount)))
		}
	}

	checkResult(in, add)
	count("our_score", in.OurScore)
	count("opponent_score", in.OpponentScore)
	text("opponent_name", in.OpponentName)

	players, slots := map[pgtype.UUID]int{}, map[string]bool{}
	for i, p := range in.Participants {
		field := fmt.Sprintf("participants[%d]", i)
		if p.Side != Ours && p.Side != Opponent {
			add(fault.Block(field+".side", "unknown_side", "Must be ours or opponent"))
		}
		slot := fmt.Sprint(p.Side, p.Slot)
		if p.Slot < 1 || p.Slot > teamSize || slots[slot] {
			add(fault.Block(field+".slot", "wrong_slot", "Each row of a team needs its own number from 1 to 5"))
		}
		slots[slot] = true
		text(field+".gamertag", p.Gamertag)
		text(field+".grade", p.Grade)
		if p.PositionPlayed != nil && !slices.Contains(positions, *p.PositionPlayed) {
			add(fault.Block(field+".position_played", "unknown_position", "Must be one of: "+strings.Join(positions, ", ")))
		}
		checkPerson(field, p, edition, known, add)
		if p.LeftEarly != nil {
			if *p.LeftEarly != GradedOut && *p.LeftEarly != FouledOut {
				add(fault.Block(field+".left_early", "unknown_reason", "Must be graded_out or fouled_out"))
			}
			if p.Side != Ours || !p.PlayerID.Valid {
				add(fault.Block(field+".left_early", "not_our_player", "Only one of your players can be marked as graded out or fouled out"))
			}
		}
		if p.PlayerID.Valid {
			if first, again := players[p.PlayerID]; again {
				add(fault.Block(field+".player_id", "duplicate_player", fmt.Sprintf("Already chosen for row %d", in.Participants[first].Slot)))
			} else {
				players[p.PlayerID] = i
			}
		}
		checkStats(field+".stats", p.Stats, count, add)
	}

	for _, t := range []struct {
		side     string
		score    *int16
		quarters []*int16
		total    StatLine
	}{
		{Ours, in.OurScore, in.Quarters.Ours, in.TeamStats.Ours},
		{Opponent, in.OpponentScore, in.Quarters.Opponent, in.TeamStats.Opponent},
	} {
		field := "quarters." + t.side
		if len(t.quarters) > maxQuarters {
			add(fault.Block(field, "too_many", "Too many quarters"))
		}
		for i, q := range t.quarters {
			count(fmt.Sprintf("%s[%d]", field, i), q)
		}
		if sum, ok := sumOf(t.quarters); ok && len(t.quarters) > 0 && t.score != nil && sum != *t.score {
			add(fault.Warn(field, "sum_differs", fmt.Sprintf("The quarters add up to %d, but the score is %d", sum, *t.score)))
		}
		checkTeam(in, t.side, t.score, t.total, count, add)
	}
	return out
}

func checkResult(in Input, add func(fault.Finding)) {
	if in.OurScore == nil {
		add(fault.Block("our_score", "required", "Enter the score"))
	}
	if in.OpponentScore == nil {
		add(fault.Block("opponent_score", "required", "Enter the score"))
	}
	switch {
	case in.Result == nil:
		add(fault.Block("result", "required", "Choose win or loss"))
	case *in.Result != Win && *in.Result != Loss:
		add(fault.Block("result", "unknown_result", "Must be win or loss"))
	case in.EndedEarly || in.OurScore == nil || in.OpponentScore == nil:
	case *in.OurScore == *in.OpponentScore || (*in.Result == Win) != (*in.OurScore > *in.OpponentScore):
		add(fault.Block("result", "differs_from_score", "Does not fit the score. If somebody quit, mark the game as ended early"))
	}
}

func checkPerson(field string, p Participant, edition string, known Roster, add func(fault.Finding)) {
	if !p.PlayerID.Valid {
		if p.BuildID.Valid {
			add(fault.Block(field+".build_id", "no_player", "A build needs a player"))
		}
		return
	}
	if p.IsAI {
		add(fault.Block(field+".player_id", "ai_player", "An AI player is never one of your players"))
	}
	if !known.Players[p.PlayerID] {
		add(fault.Block(field+".player_id", "unknown_player", "No such player"))
	}
	if p.BuildID.Valid {
		switch owner, ok := known.Builds[p.BuildID]; {
		case !ok || owner.PlayerID != p.PlayerID:
			add(fault.Block(field+".build_id", "wrong_owner", "This build belongs to somebody else"))
		case owner.Edition != edition:
			add(fault.Block(field+".build_id", "wrong_edition", "This build is from another edition"))
		}
	} else if p.Side == Ours {
		add(fault.Block(field+".build_id", "required", "Choose the build"))
	}
	if p.PositionPlayed == nil && p.Side == Ours {
		add(fault.Block(field+".position_played", "required", "Choose the position played"))
	}
}

func checkStats(field string, s StatLine, count func(string, *int16), add func(fault.Finding)) {
	for name, value := range s.Each() {
		count(field+"."+name, *value)
	}
	for _, rule := range []struct {
		name          string
		less, most    *int16
		code, message string
	}{
		{"fgm", s.Fgm, s.Fga, "made_exceeds_attempted", "More made than attempted"},
		{"tpm", s.Tpm, s.Tpa, "made_exceeds_attempted", "More made than attempted"},
		{"ftm", s.Ftm, s.Fta, "made_exceeds_attempted", "More made than attempted"},
		{"tpm", s.Tpm, s.Fgm, "threes_exceed_field_goals", "More three-pointers than field goals made"},
		{"tpa", s.Tpa, s.Fga, "threes_exceed_field_goals", "More three-pointers than field goals attempted"},
	} {
		if rule.less != nil && rule.most != nil && *rule.less > *rule.most {
			add(fault.Block(field+"."+rule.name, rule.code, rule.message))
		}
	}
	if s.Pts != nil && s.Fgm != nil && s.Tpm != nil && s.Ftm != nil {
		if made := 2**s.Fgm + *s.Tpm + *s.Ftm; made != *s.Pts {
			add(fault.Warn(field+".pts", "points_differ", fmt.Sprintf("The shots made are worth %d points", made)))
		}
	}
}

func checkTeam(in Input, side string, score *int16, total StatLine, count func(string, *int16), add func(fault.Finding)) {
	field := "team_stats." + side
	checkStats(field, total, count, add)
	if score != nil && total.Pts != nil && *score != *total.Pts {
		add(fault.Warn(field+".pts", "differs_from_score", fmt.Sprintf("The score is %d", *score)))
	}
	columns, rows := map[string][]*int16{}, 0
	for _, p := range in.Participants {
		if p.Side == side {
			rows++
			for name, value := range p.Stats.Each() {
				columns[name] = append(columns[name], *value)
			}
		}
	}
	if rows != teamSize {
		add(fault.Warn("participants", "not_five_"+side, fmt.Sprintf("%d rows instead of 5 for %s", rows, map[string]string{Ours: "your team", Opponent: "the opponent"}[side])))
		return
	}
	for name, value := range total.Each() {
		if sum, ok := sumOf(columns[name]); ok && *value != nil && sum != **value {
			add(fault.Warn(field+"."+name, "sum_differs", fmt.Sprintf("The rows add up to %d", sum)))
		}
	}
}

// sumOf adds values, unless one is missing.
func sumOf(values []*int16) (sum int16, ok bool) {
	for _, v := range values {
		if v == nil {
			return 0, false
		}
		sum += *v
	}
	return sum, true
}
