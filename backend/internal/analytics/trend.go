package analytics

import "time"

// rollingGames is how many games a rolling value covers.
const rollingGames = 10

// Point is one game or one week of a series. A metric without a value is a gap, not zero.
type Point struct {
	GameID *string   `json:"game_id"` // null for a week
	Start  time.Time `json:"start"`
	Metric Metric    `json:"metric"`
	// Rolling covers this game and up to nine before it. It is null for a week.
	Rolling *Metric `json:"rolling"`
}

// trend is a series of one metric. A nil zone gives one point for each game; otherwise each is a week that starts on
// Monday in that zone, with empty weeks in between.
func trend[T any](items []T, f *formula[T], game func(T) *Game, zone *time.Location) []Point {
	out := []Point{}
	compute := func(items []T) Metric {
		m := f.compute(items)
		m.Estimate = f.estimate
		return m
	}
	if zone == nil {
		for i, item := range items {
			g := game(item)
			rolling := compute(items[max(0, i+1-rollingGames) : i+1])
			out = append(out, Point{&g.ID, g.AddedAt, compute(items[i : i+1]), &rolling})
		}
		return out
	}
	for i := 0; i < len(items); {
		week := monday(game(items[i]).AddedAt, zone)
		if n := len(out); n > 0 {
			for next := out[n-1].Start.AddDate(0, 0, 7); next.Before(week); next = next.AddDate(0, 0, 7) {
				out = append(out, Point{Start: next, Metric: compute(nil)})
			}
		}
		end := i
		for end < len(items) && monday(game(items[end]).AddedAt, zone).Equal(week) {
			end++
		}
		out = append(out, Point{Start: week, Metric: compute(items[i:end])})
		i = end
	}
	return out
}

func monday(t time.Time, zone *time.Location) time.Time {
	t = t.In(zone)
	back := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-back, 0, 0, 0, 0, zone)
}

// PlayerTrend is a series of a player metric. It is nil when the metric does not exist.
func PlayerTrend(list []Appearance, key string, zone *time.Location) []Point {
	f := playerFormulas.find(key)
	if f == nil {
		return nil
	}
	return trend(list, f, func(a Appearance) *Game { return a.Game }, zone)
}

// TeamTrend is a series of a team metric. It is nil when the metric does not exist.
func TeamTrend(games []*Game, key string, zone *time.Location) []Point {
	f := teamFormulas.find(key)
	if f == nil {
		return nil
	}
	return trend(games, f, func(g *Game) *Game { return g }, zone)
}

// MatchupTrend is a series of a matchup metric over the games with one known opponent.
func MatchupTrend(list []Appearance, key string, confirmedOnly bool, zone *time.Location) []Point {
	f := matchupFormulas.find(key)
	if f == nil {
		return nil
	}
	return trend(matchupsOf(list, confirmedOnly), f, func(m matchup) *Game { return m.Game }, zone)
}
