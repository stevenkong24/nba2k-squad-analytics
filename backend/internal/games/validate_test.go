package games

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func num(n int16) *int16    { return &n }
func text(s string) *string { return &s }
func id(n byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{n}, Valid: true} }
func line(v ...int16) (s StatLine) {
	i := 0
	for _, f := range s.Each() {
		*f, i = num(v[i]), i+1
	}
	return s
}

// valid is a game of four registered players and an AI player against five strangers.
func valid() (Input, Roster) {
	known := Roster{Players: map[pgtype.UUID]bool{}, Builds: map[pgtype.UUID]BuildOwner{}}
	in := Input{OurScore: num(50), OpponentScore: num(45), Result: text(Win),
		Quarters:  Sides[[]*int16]{Ours: []*int16{num(10), num(10), num(10), num(20)}, Opponent: []*int16{num(45), num(0), num(0), num(0)}},
		TeamStats: Sides[StatLine]{Ours: line(50, 5, 10, 5, 0, 5, 5, 20, 40, 5, 10, 5, 10), Opponent: line(45, 5, 10, 5, 0, 5, 5, 20, 40, 0, 10, 5, 10)}}
	for i := range byte(5) {
		ours := Participant{Side: Ours, Slot: int16(i) + 1, Gamertag: text(fmt.Sprint("Us", i)), PositionPlayed: &positions[i],
			Stats: line(10, 1, 2, 1, 0, 1, 1, 4, 8, 1, 2, 1, 2)}
		if i == 2 {
			ours.IsAI = true
		} else {
			ours.PlayerID, ours.BuildID = id(i), id(10+i)
			known.Players[ours.PlayerID], known.Builds[ours.BuildID] = true, BuildOwner{ours.PlayerID, "e"}
		}
		in.Participants = append(in.Participants, ours, Participant{Side: Opponent, Slot: int16(i) + 1,
			Stats: line(9, 1, 2, 1, 0, 1, 1, 4, 8, 0, 2, 1, 2)})
	}
	return in, known
}

func TestValidate(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		change func(*Input)
		want   string
	}{
		"valid":          {func(*Input) {}, ""},
		"no score":       {func(in *Input) { in.OurScore = nil }, "blocking our_score required"},
		"no other score": {func(in *Input) { in.OpponentScore = nil }, "blocking opponent_score required"},
		"no result":      {func(in *Input) { in.Result = nil }, "blocking result required"},
		"odd result":     {func(in *Input) { in.Result = text("draw") }, "blocking result unknown_result"},
		"wrong result":   {func(in *Input) { in.Result = text(Loss) }, "blocking result differs_from_score"},
		"ended early":    {func(in *Input) { in.Result, in.EndedEarly = text(Loss), true }, ""},
		"long name":      {func(in *Input) { in.OpponentName = text(strings.Repeat("x", 61)) }, "blocking opponent_name invalid_text"},
		"negative":       {func(in *Input) { in.Participants[0].Stats.Ast, in.TeamStats.Ours.Ast = num(-1), nil }, "blocking participants[0].stats.ast out_of_range"},
		"made": {func(in *Input) {
			in.Participants[0].Stats.Ftm, in.Participants[0].Stats.Pts, in.TeamStats.Ours.Ftm = num(3), nil, nil
		}, "blocking participants[0].stats.ftm made_exceeds_attempted"},
		"threes": {func(in *Input) {
			s := &in.Participants[0].Stats
			s.Tpm, s.Tpa, s.Pts = num(5), num(5), nil
			in.TeamStats.Ours.Tpm, in.TeamStats.Ours.Tpa = nil, nil
		}, "blocking participants[0].stats.tpm threes_exceed_field_goals"},
		"threes attempted": {func(in *Input) { in.Participants[0].Stats.Tpa, in.TeamStats.Ours.Tpa = num(9), nil }, "blocking participants[0].stats.tpa threes_exceed_field_goals"},
		"points":           {func(in *Input) { in.Participants[0].Stats.Pts, in.TeamStats.Ours.Pts = num(11), nil }, "warning participants[0].stats.pts points_differ"},
		"points unknown": {func(in *Input) {
			s := &in.Participants[0].Stats
			s.Pts, s.Tpm = num(11), nil
			in.TeamStats.Ours.Pts = nil
		}, ""},
		"total":           {func(in *Input) { in.TeamStats.Opponent.Reb = num(6) }, "warning team_stats.opponent.reb sum_differs"},
		"total unknown":   {func(in *Input) { in.TeamStats.Opponent.Reb, in.Participants[1].Stats.Reb = num(6), nil }, ""},
		"total and score": {func(in *Input) { in.OurScore, in.Quarters.Ours = num(52), nil }, "warning team_stats.ours.pts differs_from_score"},
		"quarters":        {func(in *Input) { in.Quarters.Ours[0] = num(11) }, "warning quarters.ours sum_differs"},
		"quarter unknown": {func(in *Input) { in.Quarters.Ours[0] = nil }, ""},
		"four rows":       {func(in *Input) { in.Participants = in.Participants[:9] }, "warning participants not_five_opponent"},
		"same slot":       {func(in *Input) { in.Participants[1].Slot = 2 }, "blocking participants[3].slot wrong_slot"},
		"side":            {func(in *Input) { in.Participants[1].Side = "x" }, "blocking participants[1].side unknown_side,warning participants not_five_opponent"},
		"position":        {func(in *Input) { in.Participants[1].PositionPlayed = text("G") }, "blocking participants[1].position_played unknown_position"},
		"no position":     {func(in *Input) { in.Participants[0].PositionPlayed = nil }, "blocking participants[0].position_played required"},
		"no build":        {func(in *Input) { in.Participants[0].BuildID.Valid = false }, "blocking participants[0].build_id required"},
		"other's build":   {func(in *Input) { in.Participants[0].BuildID = id(11) }, "blocking participants[0].build_id wrong_owner"},
		"old build":       {func(in *Input) { in.Participants[0].BuildID = id(99) }, "blocking participants[0].build_id wrong_edition"},
		"unknown player":  {func(in *Input) { in.Participants[0].PlayerID, in.Participants[0].BuildID = id(50), id(51) }, "blocking participants[0].player_id unknown_player"},
		"same player": {func(in *Input) {
			in.Participants[2].PlayerID, in.Participants[2].BuildID = id(0), id(10)
		}, "blocking participants[2].player_id duplicate_player"},
		"AI player":          {func(in *Input) { in.Participants[0].IsAI = true }, "blocking participants[0].player_id ai_player"},
		"build only":         {func(in *Input) { in.Participants[4].BuildID = id(10) }, "blocking participants[4].build_id no_player"},
		"graded out":         {func(in *Input) { in.Participants[0].LeftEarly = text(GradedOut) }, ""},
		"fouled out":         {func(in *Input) { in.Participants[0].LeftEarly = text(FouledOut) }, ""},
		"left for lunch":     {func(in *Input) { in.Participants[0].LeftEarly = text("lunch") }, "blocking participants[0].left_early unknown_reason"},
		"AI player left":     {func(in *Input) { in.Participants[4].LeftEarly = text(FouledOut) }, "blocking participants[4].left_early not_our_player"},
		"rival we know left": {func(in *Input) { in.Participants[1].PlayerID, in.Participants[1].LeftEarly = id(60), text(FouledOut) }, "blocking participants[1].left_early not_our_player"},
		"rival we know":      {func(in *Input) { in.Participants[1].PlayerID = id(60) }, ""},
	} {
		in, known := valid()
		known.Builds[id(99)], known.Builds[id(51)] = BuildOwner{id(0), "old"}, BuildOwner{id(50), "e"}
		known.Players[id(60)] = true
		tc.change(&in)
		before, _ := json.Marshal(in)
		var got []string
		for _, f := range Validate(in, "e", known) {
			got = append(got, string(f.Severity)+" "+f.Field.Field+" "+f.Code)
		}
		if strings.Join(got, ",") != tc.want {
			t.Errorf("%s: got %v", name, got)
		}
		if after, _ := json.Marshal(in); !bytes.Equal(before, after) {
			t.Errorf("%s: validation changed a value", name)
		}
	}
}
