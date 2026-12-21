package analytics

import (
	"cmp"
	"maps"
	"slices"
)

// GameScoreKey is the metric that a build's rating mostly rests on.
const GameScoreKey = "game_score"

// GameScore adds up one box score, in points. It is Hollinger's formula with one weight for every rebound, because the
// game does not show offensive ones.
func GameScore(lines []Line) Metric {
	return ratio(lines, func(l Line) (float64, float64, bool) {
		v, ok := values(l.Pts, l.FGM, l.FGA, l.FTA, l.FTM, l.Reb, l.Ast, l.Stl, l.Blk, l.Tov, l.PF)
		if !ok {
			return 0, 0, false
		}
		return v[0] + 0.4*v[1] - 0.7*v[2] - 0.4*(v[3]-v[4]) + 0.4*v[5] + 0.7*v[6] + v[7] + 0.7*v[8] - v[9] - 0.4*v[10], 1, true
	})
}

// BuildRating says how well a build did, whoever played it. Its ranks are null with fewer than 5 complete box scores.
type BuildRating struct {
	ID       string `json:"id"`
	Position string `json:"position"` // of the build
	Rank     *int   `json:"rank"`
	// PositionRank is among the PositionTotal ranked builds with the same position.
	PositionRank  *int     `json:"position_rank"`
	PositionTotal int      `json:"position_total"`
	Record        Record   `json:"record"`
	Matchups      Coverage `json:"matchups"` // behind the defence component
	Rating        Scores   `json:"rating"`
}

// RateBuilds rates and ranks builds, given the position of each. docs/analytics.md explains the weights and scales.
func RateBuilds(games []*Game, positions map[string]string) []BuildRating {
	everyone := Appearances(games, func(Member) bool { return true })
	// What our players allow at each position, so that guarding a scoring position is no disadvantage.
	allowed, allowedTS := map[string]*float64{}, map[string]*float64{}
	for _, g := range groupBy(matchupsOf(everyone, false), func(m matchup) string { return m.Member.Position }) {
		allowed[g.key], allowedTS[g.key] = opponentPoints(g.items).Value, opponentTrueShooting(g.items).Value
	}
	// Each position's average weighs as many shooting possessions as the opponent used, like the build's own sum over sums.
	usualTS := ratioOf(func(m matchup) (float64, float64, bool) {
		average := allowedTS[m.Member.Position]
		_, attempts, ok := trueShooting(m.rival.Line)
		if !ok || average == nil {
			return 0, 0, false
		}
		return *average * attempts, attempts, true
	})
	usual := perGameOf(func(m matchup) (float64, bool) {
		average := allowed[m.Member.Position]
		if m.rival.Line.Pts == nil || average == nil {
			return 0, false
		}
		return *average, true
	})
	line := func(a Appearance) Line { return a.Member.Line }
	squadScore, squadMargin, squadWins := GameScore(lines(everyone, line)), perGameOf(margin)(games), winRate(games)

	out := []BuildRating{}
	for _, id := range slices.Sorted(maps.Keys(positions)) {
		list := Appearances(games, func(m Member) bool { return m.BuildID == id })
		played, guarded := gamesOf(list), matchupsOf(list, false)
		rate := func(key string, weight, scale float64, inverted bool, m, average Metric) Component {
			c := Component{Key: key, Weight: weight, Scale: scale, Inverted: inverted, Games: m.SampleSize, Average: average.Value}
			if m.Value != nil && average.Value != nil {
				c.rate(*m.Value, Shrink(*m.Value, m.SampleSize, *average.Value))
			}
			return c
		}
		out = append(out, BuildRating{ID: id, Position: positions[id], Record: recordOf(played, SquadWinRate(games)), Matchups: CoverageOf(list),
			Rating: *scoresOf([]Component{
				rate(GameScoreKey, 0.6, 10, false, GameScore(lines(list, line)), squadScore),
				rate("defence", 0.1, 10, true, opponentPoints(guarded), usual(guarded)),
				rate("defence_ts", 0.1, 0.1, true, opponentTrueShooting(guarded), usualTS(guarded)),
				rate(WinRateKey, 0.1, 0.25, false, winRate(played), squadWins),
				rate(MarginKey, 0.1, 10, false, perGameOf(margin)(played), squadMargin),
			})})
	}

	ranked := func(b BuildRating) bool { return b.Rating.Overall != nil && b.Rating.Components[0].Games >= lowFrom }
	slices.SortFunc(out, func(a, b BuildRating) int {
		if ranked(a) != ranked(b) {
			if ranked(a) {
				return -1
			}
			return 1
		}
		byScore := 0 // those without a rank are not put in order of merit either
		if ranked(a) {
			byScore = cmp.Compare(*b.Rating.Overall, *a.Rating.Overall)
		}
		return cmp.Or(byScore, cmp.Compare(b.Record.Games, a.Record.Games), cmp.Compare(a.ID, b.ID))
	})
	total := map[string]int{}
	for i := range out {
		if ranked(out[i]) {
			total[out[i].Position]++
			rank, among := i+1, total[out[i].Position]
			out[i].Rank, out[i].PositionRank = &rank, &among
		}
	}
	for i := range out {
		out[i].PositionTotal = total[out[i].Position]
	}
	return out
}
