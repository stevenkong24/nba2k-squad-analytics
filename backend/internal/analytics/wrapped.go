package analytics

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// SeasonEnd is when the current season ends: 9:00 AM Mountain Time. A game played from then on belongs to the next one.
var SeasonEnd = time.Date(2027, time.January, 15, 16, 0, 0, 0, time.UTC)

// Wrapped tells the season, for the squad and for each player. A part without its numbers is empty or null.
type Wrapped struct {
	End     time.Time     `json:"end"`
	Undated int           `json:"undated_games"` // left out, because nobody knows their season
	Squad   SquadStory    `json:"squad"`
	Players []PlayerStory `json:"players"`
}

// SquadStory is the season of the squad. Lists hold more than one entry only when it is shared.
type SquadStory struct {
	Games        int             `json:"games"`
	Wins         int             `json:"wins"`
	Losses       int             `json:"losses"`
	Sessions     int             `json:"sessions"`
	BiggestWin   []Result        `json:"biggest_win"` // games that ended early are left out of both
	HeaviestLoss []Result        `json:"heaviest_loss"`
	Points       []PointsPart    `json:"points"` // the most first
	TotalPoints  *int            `json:"total_points"`
	BestSessions []Session       `json:"best_sessions"` // only with more wins than losses
	Comebacks    []Comeback      `json:"comebacks"`
	Lineups      []SessionLineup `json:"lineups"` // the most played, from 5 games
	Awards       []Award         `json:"awards"`
	Titles       []Title         `json:"titles"`
}

// PointsPart is what one player scored in the season, at least, when some games lack the value.
type PointsPart struct {
	PlayerID string `json:"player_id"`
	Total    int    `json:"total"`
	Missing  int    `json:"missing_games"`
}

// Comeback is a game won after trailing at the end of a quarter.
type Comeback struct {
	Result
	Deficit int `json:"deficit"`
	After   int `json:"after"` // quarters played
}

// Title is a playful name for what a player stands out in. Every player with enough games has a different one.
type Title struct {
	PlayerID string  `json:"player_id"`
	Key      string  `json:"key"`     // a metric, or glue
	Value    float64 `json:"value"`   // per game; for glue the games played
	Average  float64 `json:"average"` // of all our players; for glue 0
}

// PlayerStory is the season of one player.
type PlayerStory struct {
	PlayerID string        `json:"player_id"`
	Games    int           `json:"games"`
	Wins     int           `json:"wins"`
	Losses   int           `json:"losses"`
	Totals   []CareerTotal `json:"totals"`
	Best     []GameLine    `json:"best"`  // the highest Game Score
	Worst    []GameLine    `json:"worst"` // the lowest; empty when that is the same
	Builds   []BuildGames  `json:"builds"`
	Averages Metrics       `json:"averages"` // only those with 5 games
	Records  []Held        `json:"records"`
	Title    *Title        `json:"title"`
}

// BuildGames is how often a build was played.
type BuildGames struct {
	BuildID string `json:"build_id"`
	Games   int    `json:"games"`
	Wins    int    `json:"wins"`
}

// Held is a first place in the hall of fame, among the games of the season.
type Held struct {
	Key    string  `json:"key"`
	Value  float64 `json:"value"`
	Shared bool    `json:"shared"` // with another player
}

// WrappedOf tells the season of the games, oldest first, that were played before end.
func WrappedOf(all []*Game, lineups []Lineup, end time.Time) Wrapped {
	out := Wrapped{End: end, Players: []PlayerStory{}}
	var games []*Game
	for _, g := range all {
		switch {
		case g.PlayedAt == nil:
			out.Undated++
		case g.PlayedAt.Before(end):
			games = append(games, g)
		}
	}
	careers := CareersOf(games)
	titles := titlesOf(games)
	out.Squad = squadStory(games, lineups, careers, titles)
	records := AllLines(Appearances(games, func(Member) bool { return true })).Records
	for i, p := range byPlayer(games) { // in the order of careers
		out.Players = append(out.Players, playerStory(p.key, p.items, careers[i].Totals, records, titles))
	}
	return out
}

func squadStory(games []*Game, lineups []Lineup, careers []Career, titles []Title) SquadStory {
	out := SquadStory{Games: len(games), Wins: wins(games), Points: []PointsPart{}, Titles: titles, Awards: awardsOf(games, nil, lowFrom)}
	out.Losses = out.Games - out.Wins

	var won, lost []Result
	var comebacks []Comeback
	margin := map[string]int{}
	for _, g := range games {
		r := resultOf(g)
		margin[g.ID] = r.Margin
		if g.EndedEarly {
			continue
		}
		if g.Won {
			won = append(won, r)
		} else {
			lost = append(lost, r)
		}
		if g.Won && !g.periodsConflict() {
			best := Comeback{Result: r}
			for after := 1; after < quarters; after++ {
				if ours, theirs, ok := g.scoreAfter(after); ok && theirs-ours > best.Deficit {
					best.Deficit, best.After = theirs-ours, after
				}
			}
			if best.Deficit > 0 {
				comebacks = append(comebacks, best)
			}
		}
	}
	out.BiggestWin = highest(won, func(a, b Result) int { return cmp.Compare(a.Margin, b.Margin) })
	out.HeaviestLoss = highest(lost, func(a, b Result) int { return cmp.Compare(b.Margin, a.Margin) })
	out.Comebacks = highest(comebacks, func(a, b Comeback) int { return cmp.Compare(a.Deficit, b.Deficit) })

	for _, c := range careers {
		if t := c.Totals[0]; t.Total != nil { // points
			out.Points = append(out.Points, PointsPart{c.PlayerID, *t.Total, t.Missing})
			if out.TotalPoints == nil {
				out.TotalPoints = new(int)
			}
			*out.TotalPoints += *t.Total
		}
	}
	slices.SortStableFunc(out.Points, func(a, b PointsPart) int { return cmp.Compare(b.Total, a.Total) })

	evenings := sessions(games)
	out.Sessions = len(evenings)
	total := func(s Session) (sum int) {
		for _, g := range s.list {
			sum += margin[g.ID]
		}
		return sum
	}
	out.BestSessions = highest(slices.DeleteFunc(evenings, func(s Session) bool { return s.Wins <= s.Losses }), func(a, b Session) int {
		return cmp.Or(cmp.Compare(a.Wins-a.Losses, b.Wins-b.Losses), cmp.Compare(total(a), total(b)))
	})
	played := slices.DeleteFunc(sessionLineups(games, lineups), func(l SessionLineup) bool { return l.Games < lowFrom })
	out.Lineups = highest(played, func(a, b SessionLineup) int {
		return cmp.Or(cmp.Compare(a.Games, b.Games), cmp.Compare(a.Wins, b.Wins))
	})
	return out
}

func playerStory(id string, list []Appearance, totals []CareerTotal, records []GameRecord, titles []Title) PlayerStory {
	out := PlayerStory{PlayerID: id, Games: len(list), Wins: wins(gamesOf(list)), Totals: totals, Averages: Metrics{}, Records: []Held{}}
	out.Losses = out.Games - out.Wins

	lines := AllLines(list)
	pick := func(kind string) []GameLine {
		found := []GameLine{}
		for _, e := range first(lines.Records, kind) {
			i := slices.IndexFunc(lines.Items, func(l GameLine) bool { return l.GameID == e.GameID })
			found = append(found, lines.Items[i])
		}
		return found
	}
	out.Best, out.Worst = pick("fame"), pick("shame")
	if len(out.Best) > 0 && sameValue(*out.Best[0].GameScore, *out.Worst[0].GameScore) {
		out.Worst = []GameLine{}
	}

	var builds []BuildGames
	for _, b := range groupBy(list, func(a Appearance) string { return a.Member.BuildID }) {
		builds = append(builds, BuildGames{b.key, len(b.items), wins(gamesOf(b.items))})
	}
	out.Builds = highest(builds, func(a, b BuildGames) int { return cmp.Compare(a.Games, b.Games) })

	for key, m := range playerFormulas.all(list) {
		if m.Value != nil && m.SampleSize >= lowFrom {
			out.Averages[key] = m
		}
	}
	for _, r := range records {
		if r.Kind != "fame" {
			continue
		}
		held := Held{Key: r.Key}
		mine := false
		for _, e := range r.Entries {
			if e.Place != 1 || e.Value <= 0 { // nobody holds a record of 0 blocks
				continue
			}
			if e.PlayerID == id {
				mine, held.Value = true, e.Value
			} else {
				held.Shared = true
			}
		}
		if mine {
			out.Records = append(out.Records, held)
		}
	}
	for i := range titles {
		if titles[i].PlayerID == id {
			out.Title = &titles[i]
		}
	}
	return out
}

// titleStats are what a title can rest on. Where two stand out equally, the earlier one is given first.
var titleStats = []struct {
	key   string
	of    func(Line) *int
	fewer bool // is better
}{
	{"points", func(l Line) *int { return l.Pts }, false},
	{"three_made", func(l Line) *int { return l.TPM }, false},
	{"assists", func(l Line) *int { return l.Ast }, false},
	{"rebounds", func(l Line) *int { return l.Reb }, false},
	{"steals", func(l Line) *int { return l.Stl }, false},
	{"blocks", func(l Line) *int { return l.Blk }, false},
	{"turnovers", func(l Line) *int { return l.Tov }, true},
}

// titlesOf gives each player with 5 games one title. Whoever is furthest from the average of all our players, relative
// to it, chooses first. A player who is better than average in nothing that is left holds the squad together.
func titlesOf(games []*Game) []Title {
	type option struct {
		Title
		edge float64
	}
	everyone := func(list []Appearance) []Line { return lines(list, func(a Appearance) Line { return a.Member.Line }) }
	average := everyone(Appearances(games, func(Member) bool { return true }))
	var options []option
	players := byPlayer(games)
	for _, s := range titleStats {
		mean := PerGame(average, s.of)
		if mean.Value == nil || *mean.Value == 0 {
			continue
		}
		for _, p := range players {
			m := PerGame(everyone(p.items), s.of)
			if m.Value == nil || m.SampleSize < lowFrom {
				continue
			}
			edge := *m.Value / *mean.Value - 1
			if s.fewer {
				edge = -edge
			}
			if edge > 1e-9 {
				options = append(options, option{Title{p.key, s.key, *m.Value, *mean.Value}, edge})
			}
		}
	}
	slices.SortStableFunc(options, func(a, b option) int {
		if math.Abs(a.edge-b.edge) < 1e-9 {
			return 0
		}
		return cmp.Compare(b.edge, a.edge)
	})
	given := map[string]Title{}
	taken := map[string]bool{}
	for _, o := range options {
		if _, has := given[o.PlayerID]; !has && !taken[o.Key] {
			given[o.PlayerID], taken[o.Key] = o.Title, true
		}
	}
	out := []Title{}
	for _, p := range players {
		if t, ok := given[p.key]; ok {
			out = append(out, t)
		} else if len(p.items) >= lowFrom && !taken["glue"] {
			taken["glue"] = true
			out = append(out, Title{PlayerID: p.key, Key: "glue", Value: float64(len(p.items))})
		}
	}
	return out
}

// highest returns every item that no other exceeds, in order, and never nil.
func highest[T any](items []T, compare func(a, b T) int) []T {
	out := []T{}
	for _, item := range items {
		if len(out) > 0 {
			if c := compare(item, out[0]); c < 0 {
				continue
			} else if c > 0 {
				out = out[:0]
			}
		}
		out = append(out, item)
	}
	return out
}
