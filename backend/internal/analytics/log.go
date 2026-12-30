package analytics

// LogEntry is one game of a player or build: the result and what the box score showed.
type LogEntry struct {
	Result
	BuildID   string   `json:"build_id"`
	Position  string   `json:"position_played"`
	LeftEarly *string  `json:"left_early"` // graded_out or fouled_out
	Line      Line     `json:"line"`
	GameScore *float64 `json:"game_score"` // null unless every input was recorded
	// Shooting splits of this one game; a percentage is null when not recorded or with no attempts.
	TwoMade      *int     `json:"two_pm"`
	TwoAttempts  *int     `json:"two_pa"`
	TwoPct       *float64 `json:"two_pct"`
	ThreePct     *float64 `json:"three_pct"`
	FreeThrowPct *float64 `json:"ft_pct"`
	// Matchup is confirmed, assumed or unavailable. Opponent is set only when exactly one known opponent was guarded.
	Matchup          string  `json:"matchup"`
	OpponentPosition *string `json:"opponent_position"`
	Opponent         *Line   `json:"opponent"`
	PlusMinus        *int    `json:"matchup_plus_minus"` // our points minus theirs
}

// GameLog lists appearances newest first.
func GameLog(list []Appearance) []LogEntry {
	out := make([]LogEntry, len(list))
	for i, a := range list {
		e := LogEntry{Result: resultOf(a.Game), BuildID: a.Member.BuildID, Position: a.Member.Position, LeftEarly: a.Member.LeftEarly, Line: a.Member.Line,
			GameScore: GameScore([]Line{a.Member.Line}).Value, Matchup: a.Member.Guarded.Classification}
		one := []Line{a.Member.Line}
		e.TwoMade, e.TwoAttempts = TwoMade(a.Member.Line), TwoAttempts(a.Member.Line)
		e.TwoPct, e.ThreePct, e.FreeThrowPct = TwoPointPct(one).Value, ThreePointPct(one).Value, FreeThrowPct(one).Value
		if m := matchupsOf([]Appearance{a}, false); len(m) == 1 {
			e.Opponent = &m[0].rival.Line
			if m[0].rival.Position != "" {
				e.OpponentPosition = &m[0].rival.Position
			}
			e.PlusMinus = minus(a.Member.Line.Pts, m[0].rival.Line.Pts)
		}
		out[len(list)-1-i] = e
	}
	return out
}
