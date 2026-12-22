package analytics

import "time"

// sessionGap is the longest time between two games of one session. Longer than a meal, shorter than a night.
const sessionGap = 4 * time.Hour

// Session is a run of games without a long break. Its ID is that of its first game.
type Session struct {
	ID     string    `json:"id"`
	Start  time.Time `json:"start"` // when the first game's screenshot was taken
	End    time.Time `json:"end"`
	Games  int       `json:"games"`
	Wins   int       `json:"wins"`
	Losses int       `json:"losses"`
	list   []*Game
}

// Sessions is a list of sessions.
type Sessions struct {
	Items   []Session `json:"items"` // newest first
	Undated int       `json:"undated_games"`
}

// SessionPlayer is what one player did in a session. It describes few games, so it is never a ranking.
type SessionPlayer struct {
	PlayerID string  `json:"player_id"`
	Games    int     `json:"games"`
	Totals   Line    `json:"totals"` // a value is null when one of the games lacks it
	Metrics  Metrics `json:"metrics"`
}

// SessionRecord is a game of the session among the squad's records.
type SessionRecord struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
	RecordEntry
}

// SessionLineup is a lineup and how it did in the session.
type SessionLineup struct {
	ID      string  `json:"id"`
	Members []Place `json:"members"`
	Games   int     `json:"games"`
	Wins    int     `json:"wins"`
}

// SessionDetail is the recap of one session.
type SessionDetail struct {
	Session
	Results []Result        `json:"results"` // in the order they were played
	Players []SessionPlayer `json:"players"`
	Lines   []GameLine      `json:"lines"`
	Best    []RecordEntry   `json:"best"`  // the highest Game Score, more than one when shared
	Worst   []RecordEntry   `json:"worst"` // the lowest; empty when that is the same line
	Records []SessionRecord `json:"records"`
	Awards  []Award         `json:"awards"`
	Lineups []SessionLineup `json:"lineups"` // everybody of the squad who played, for each game
}

// SessionsOf splits games, oldest first, into sessions. A game without a time belongs to none.
func SessionsOf(games []*Game) Sessions {
	out := Sessions{Items: []Session{}}
	for _, s := range sessions(games) {
		out.Items = append([]Session{s}, out.Items...)
	}
	for _, g := range games {
		if g.PlayedAt == nil {
			out.Undated++
		}
	}
	return out
}

// sessions returns them oldest first.
func sessions(games []*Game) []Session {
	var out []Session
	for _, g := range games {
		if g.PlayedAt == nil {
			continue
		}
		if n := len(out); n == 0 || g.PlayedAt.Sub(out[n-1].End) > sessionGap {
			out = append(out, Session{ID: g.ID, Start: *g.PlayedAt})
		}
		s := &out[len(out)-1]
		s.End, s.list = *g.PlayedAt, append(s.list, g)
		s.Games++
		if g.Won {
			s.Wins++
		} else {
			s.Losses++
		}
	}
	return out
}

// SessionOf recaps the session that a game belongs to. It needs every game to tell which records fell.
func SessionOf(games []*Game, lineups []Lineup, gameID string, squadWinRate float64) (SessionDetail, bool) {
	everyone := func(Member) bool { return true }
	for _, s := range sessions(games) {
		in := map[string]bool{}
		for _, g := range s.list {
			in[g.ID] = true
		}
		if !in[gameID] {
			continue
		}
		out := SessionDetail{Session: s, Results: make([]Result, len(s.list)), Players: []SessionPlayer{}, Best: []RecordEntry{},
			Worst: []RecordEntry{}, Records: []SessionRecord{}, Lineups: []SessionLineup{}}
		for i, g := range s.list {
			out.Results[i] = resultOf(g)
		}
		list := Appearances(s.list, everyone)
		for _, p := range groupBy(list, func(a Appearance) string { return a.Member.PlayerID }) {
			out.Players = append(out.Players, SessionPlayer{p.key, len(p.items), totalOf(p.items), PlayerSummary(p.items, squadWinRate).Metrics})
		}
		lines := AllLines(list)
		out.Lines = lines.Items
		out.Best, out.Worst = first(lines.Records, "fame"), first(lines.Records, "shame")
		if len(out.Best) > 0 && sameValue(out.Best[0].Value, out.Worst[0].Value) {
			out.Worst = []RecordEntry{}
		}
		for _, r := range AllLines(Appearances(games, everyone)).Records {
			for _, e := range r.Entries {
				if in[e.GameID] {
					out.Records = append(out.Records, SessionRecord{r.Key, r.Kind, e})
				}
			}
		}
		var earlier []*Game
		for _, g := range games {
			if g.PlayedAt != nil && g.PlayedAt.Before(s.Start) {
				earlier = append(earlier, g)
			}
		}
		out.Awards = awardsOf(s.list, earlier, 1)
		out.Lineups = sessionLineups(s.list, lineups)
		return out, true
	}
	return SessionDetail{}, false
}

// first returns whoever holds the first place for Game Score.
func first(records []GameRecord, kind string) []RecordEntry {
	out := []RecordEntry{}
	for _, r := range records {
		if r.Key != GameScoreKey || r.Kind != kind {
			continue
		}
		for _, e := range r.Entries {
			if e.Place == 1 {
				out = append(out, e)
			}
		}
	}
	return out
}

func totalOf(list []Appearance) Line {
	out := list[0].Member.Line
	for _, a := range list[1:] {
		total, part := out.counts(), a.Member.Line.counts()
		for i := range total {
			if *total[i] == nil || *part[i] == nil {
				*total[i] = nil
				continue
			}
			v := **total[i] + **part[i]
			*total[i] = &v
		}
	}
	return out
}

// sessionLineups keeps the lineups that hold everybody of the squad who played a game, not the pairs and trios in them.
func sessionLineups(games []*Game, lineups []Lineup) []SessionLineup {
	in := map[*Game]bool{}
	for _, g := range games {
		in[g] = true
	}
	out := []SessionLineup{}
	for _, l := range lineups {
		s := SessionLineup{ID: l.ID, Members: l.Members}
		for _, g := range l.Games {
			if in[g] && len(g.Members) == len(l.Members) {
				s.Games++
				if g.Won {
					s.Wins++
				}
			}
		}
		if s.Games > 0 {
			out = append(out, s)
		}
	}
	return out
}
