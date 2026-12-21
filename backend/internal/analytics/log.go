package analytics

// LogEntry is one game of a player or build: the result and what the box score showed.
type LogEntry struct {
	Result
	BuildID   string   `json:"build_id"`
	Position  string   `json:"position_played"`
	Line      Line     `json:"line"`
	GameScore *float64 `json:"game_score"` // null unless every input was recorded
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
		e := LogEntry{Result: resultOf(a.Game), BuildID: a.Member.BuildID, Position: a.Member.Position, Line: a.Member.Line,
			GameScore: GameScore([]Line{a.Member.Line}).Value, Matchup: a.Member.Guarded.Classification}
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
