package analytics

import (
	"cmp"
	"math"
	"slices"
)

// GameLine is one player's game, among every line of the squad.
type GameLine struct {
	PlayerID string `json:"player_id"`
	LogEntry
	// Milestones lists the highest of triple_double and double_double, and of 40_points and 30_points.
	Milestones []string `json:"milestones"`
}

// RecordEntry is one game in a record.
type RecordEntry struct {
	// Place is shared by equal values, and the next one skips as many: 1, 1, 3.
	Place    int     `json:"place"`
	GameID   string  `json:"game_id"`
	PlayerID string  `json:"player_id"`
	BuildID  string  `json:"build_id"`
	Value    float64 `json:"value"`
}

// GameRecord is the best or worst single games for one statistic.
type GameRecord struct {
	Key     string        `json:"key"`
	Kind    string        `json:"kind"` // fame or shame
	Entries []RecordEntry `json:"entries"`
}

// Milestones counts a player's notable games.
type Milestones struct {
	PlayerID      string `json:"player_id"`
	DoubleDoubles int    `json:"double_doubles"` // triple-doubles included
	TripleDoubles int    `json:"triple_doubles"`
	ThirtyPoints  int    `json:"thirty_point_games"` // forty included
	FortyPoints   int    `json:"forty_point_games"`
}

// Lines are every game line of the squad with its records and milestones.
type Lines struct {
	Items      []GameLine   `json:"items"`
	Records    []GameRecord `json:"records"`
	Milestones []Milestones `json:"milestones"`
	Exits      []Exits      `json:"exits"`
}

const (
	recordPlaces = 3
	// recordShots is the fewest field goal attempts for a shooting record, so one shot made is not the best game.
	recordShots = 10
)

// stat reads one value of a line, or reports that it is missing.
type stat func(GameLine) (float64, bool)

func count(field func(Line) *int) stat {
	return func(l GameLine) (float64, bool) {
		v, ok := values(field(l.Line))
		if !ok {
			return 0, false
		}
		return v[0], true
	}
}

var recordStats = []struct {
	key         string
	fame, shame bool
	value       stat
}{
	{key: "points", fame: true, value: count(func(l Line) *int { return l.Pts })},
	{key: "rebounds", fame: true, value: count(func(l Line) *int { return l.Reb })},
	{key: "assists", fame: true, value: count(func(l Line) *int { return l.Ast })},
	{key: "steals", fame: true, value: count(func(l Line) *int { return l.Stl })},
	{key: "blocks", fame: true, value: count(func(l Line) *int { return l.Blk })},
	{key: "three_made", fame: true, value: count(func(l Line) *int { return l.TPM })},
	{key: "fgm", fame: true, value: count(func(l Line) *int { return l.FGM })},
	{key: GameScoreKey, fame: true, shame: true, value: func(l GameLine) (float64, bool) {
		if l.GameScore == nil {
			return 0, false
		}
		return *l.GameScore, true
	}},
	{key: plusMinusKey, fame: true, shame: true, value: func(l GameLine) (float64, bool) {
		if l.PlusMinus == nil {
			return 0, false
		}
		return float64(*l.PlusMinus), true
	}},
	{key: "fg_pct", fame: true, shame: true, value: func(l GameLine) (float64, bool) {
		v, ok := values(l.Line.FGM, l.Line.FGA)
		if !ok || v[1] < recordShots {
			return 0, false
		}
		return v[0] / v[1], true
	}},
	{key: "turnovers", shame: true, value: count(func(l Line) *int { return l.Tov })},
	{key: "fouls", shame: true, value: count(func(l Line) *int { return l.PF })},
	{key: "missed_shots", shame: true, value: count(func(l Line) *int { return minus(l.FGA, l.FGM) })},
}

// lowShame lists the records whose worst game is the lowest value; the rest are worst when highest.
var lowShame = map[string]bool{GameScoreKey: true, plusMinusKey: true, "fg_pct": true}

// AllLines lists every member's game newest first, with records and milestones. Ties keep the most recent game first.
func AllLines(list []Appearance) Lines {
	out := Lines{Items: make([]GameLine, len(list)), Records: []GameRecord{}, Milestones: []Milestones{}}
	for i, e := range GameLog(list) {
		a := list[len(list)-1-i]
		out.Items[i] = GameLine{PlayerID: a.Member.PlayerID, LogEntry: e, Milestones: milestonesOf(e.Line)}
	}
	for _, s := range recordStats {
		for _, kind := range []string{"fame", "shame"} {
			if kind == "fame" && !s.fame || kind == "shame" && !s.shame {
				continue
			}
			higher := kind == "fame" || !lowShame[s.key]
			r := GameRecord{Key: s.key, Kind: kind, Entries: []RecordEntry{}}
			for _, l := range out.Items {
				if v, ok := s.value(l); ok {
					r.Entries = append(r.Entries, RecordEntry{GameID: l.GameID, PlayerID: l.PlayerID, BuildID: l.BuildID, Value: v})
				}
			}
			slices.SortStableFunc(r.Entries, func(a, b RecordEntry) int {
				if higher {
					return cmp.Compare(b.Value, a.Value)
				}
				return cmp.Compare(a.Value, b.Value)
			})
			for i := range r.Entries {
				r.Entries[i].Place = i + 1
				if i > 0 && sameValue(r.Entries[i].Value, r.Entries[i-1].Value) {
					r.Entries[i].Place = r.Entries[i-1].Place
				}
				if r.Entries[i].Place > recordPlaces {
					r.Entries = r.Entries[:i]
					break
				}
			}
			out.Records = append(out.Records, r)
		}
	}
	for _, g := range groupBy(out.Items, func(l GameLine) string { return l.PlayerID }) {
		m := Milestones{PlayerID: g.key}
		for _, l := range g.items {
			for _, name := range l.Milestones {
				switch name {
				case "triple_double":
					m.TripleDoubles++
					m.DoubleDoubles++
				case "double_double":
					m.DoubleDoubles++
				case "40_points":
					m.FortyPoints++
					m.ThirtyPoints++
				case "30_points":
					m.ThirtyPoints++
				}
			}
		}
		out.Milestones = append(out.Milestones, m)
	}
	out.Exits = exitsOf(out.Items)
	return out
}

// sameValue compares Game Scores, which are sums of decimals, so equal ones can differ in the last bit.
func sameValue(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// milestonesOf names what a line reached. An unrecorded value counts for nothing, so a milestone is never assumed.
func milestonesOf(l Line) []string {
	out := []string{}
	tens := 0
	for _, v := range []*int{l.Pts, l.Reb, l.Ast, l.Stl, l.Blk} {
		if v != nil && *v >= 10 {
			tens++
		}
	}
	switch {
	case tens >= 3:
		out = append(out, "triple_double")
	case tens == 2:
		out = append(out, "double_double")
	}
	switch {
	case l.Pts != nil && *l.Pts >= 40:
		out = append(out, "40_points")
	case l.Pts != nil && *l.Pts >= 30:
		out = append(out, "30_points")
	}
	return out
}
