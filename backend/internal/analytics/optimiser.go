package analytics

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// The kinds of evidence behind a configuration.
const (
	Historical   = "historical"
	Projection   = "projection"
	NotEnough    = "insufficient_evidence"
	squadSize    = 4
	strongFrom   = 60.0
	weakFrom     = 40.0
	shownReasons = 3
	// CandidateLimit is how many configurations one request may compare.
	CandidateLimit = 50_000
)

// Positions are the five positions of a team, in their usual order.
var Positions = []string{"PG", "SG", "SF", "PF", "C"}

const compatibilityKey = "compatibility"

// component is one thing that an overall score is made of. Scale is the distance from the squad average that moves the
// score by 50 points.
type component struct {
	key      string
	scale    float64
	inverted bool
	what     string // how texts name it
	percent  bool
	// measure uses the games of a lineup or pair and what its members did. Nil for compatibility, which compares builds.
	measure func([]*Game, func(Member) bool) Metric
}

func team(f func([]*Game) Metric) func([]*Game, func(Member) bool) Metric {
	return func(games []*Game, _ func(Member) bool) Metric { return f(games) }
}

// The scales come from how far lineups of one squad usually differ in full games; docs/analytics.md explains each one.
var components = []component{
	{key: WinRateKey, scale: 0.25, what: "Win rate", percent: true, measure: team(winRate)},
	{key: MarginKey, scale: 10, what: "Scoring margin", measure: team(perGameOf(margin))},
	{key: "offence", scale: 10, what: "Points scored", measure: team(teamFormulas.find("points_scored").compute)},
	{key: "defence", scale: 10, inverted: true, what: "Points conceded", measure: team(teamFormulas.find("points_conceded").compute)},
	{key: "efficiency", scale: 0.08, what: "True shooting of the members", percent: true, measure: efficiency},
	{key: "turnovers", scale: 4, inverted: true, what: "Turnovers", measure: team(teamFormulas.find("turnovers").compute)},
	{key: "rebounding", scale: 8, what: "Rebound margin", measure: team(teamFormulas.find("rebound_margin").compute)},
	{key: "assists", scale: 6, what: "Assists", measure: team(teamFormulas.find("assists").compute)},
	{key: compatibilityKey, scale: 0.25, what: "Adjusted win rate of the build pairs", percent: true},
}

// efficiency is the true shooting of the chosen members together. A game counts when every one of them has the numbers.
func efficiency(games []*Game, in func(Member) bool) Metric {
	var all []Line
	for _, g := range games {
		var members []Line
		for _, m := range g.Members {
			if in(m) {
				members = append(members, m.Line)
			}
		}
		all = append(all, addLines(members))
	}
	return TrueShootingPct(all)
}

func addLines(list []Line) Line {
	var out Line
	for i, v := range out.counts() {
		sum := 0
		for _, l := range list {
			n := *l.counts()[i]
			if n == nil {
				sum = -1
				break
			}
			sum += *n
		}
		if sum >= 0 && len(list) > 0 {
			*v = &sum
		}
	}
	return out
}

// Weights say how much each component counts. They add up to 1.
type Weights map[string]float64

// Presets are the named weights, in percent.
var Presets = map[string]Weights{
	"balanced": {WinRateKey: 20, MarginKey: 15, "offence": 10, "defence": 10, "efficiency": 10, "turnovers": 10, "rebounding": 10, "assists": 5, compatibilityKey: 10},
	"offence":  {WinRateKey: 10, MarginKey: 10, "offence": 30, "defence": 5, "efficiency": 20, "turnovers": 10, "rebounding": 5, "assists": 10, compatibilityKey: 0},
	"defence":  {WinRateKey: 10, MarginKey: 10, "offence": 5, "defence": 40, "efficiency": 5, "turnovers": 5, "rebounding": 20, "assists": 0, compatibilityKey: 5},
}

// ComponentKeys lists the components in the order that responses use.
func ComponentKeys() []string {
	out := make([]string, len(components))
	for i, c := range components {
		out[i] = c.key
	}
	return out
}

// Normalise checks weights from 0 to 100 and makes them add up to 1. A component that is left out weighs nothing. The
// returned key is the one at fault, or empty when all of them are zero.
func Normalise(in Weights) (out Weights, wrong string, ok bool) {
	out = Weights{}
	total := 0.0
	for _, key := range slices.Sorted(maps.Keys(in)) {
		v := in[key]
		if !slices.Contains(ComponentKeys(), key) || math.IsNaN(v) || v < 0 || v > 100 {
			return nil, key, false
		}
		total += v
	}
	if total == 0 {
		return nil, "", false
	}
	for _, key := range ComponentKeys() {
		out[key] = in[key] / total
	}
	return out, "", true
}

// Component is one scored part. Everything needed to calculate the score by hand is in it:
// 50 + 50 × clamp((adjusted − average) / scale, −1, 1), with the sign turned when inverted.
type Component struct {
	Key string `json:"key"`
	// Value is measured. For a projection it is the mean of the six pairs.
	Value *float64 `json:"value"`
	// Games is the sample. For a projection, and for compatibility, it is that of the pair with the fewest games.
	Games    int      `json:"games"`
	Average  *float64 `json:"average"`  // of the squad
	Adjusted *float64 `json:"adjusted"` // value pulled towards the average
	Scale    float64  `json:"scale"`
	Inverted bool     `json:"inverted"`
	Score    *float64 `json:"score"` // null when missing
	Weight   float64  `json:"weight"`
}

// Scores is the rating of one configuration or build.
type Scores struct {
	Overall    *float64    `json:"overall"` // null when less than half of the weight is available
	Components []Component `json:"components"`
	Missing    []string    `json:"missing"`
	// AvailableWeight is the share of the weight that the overall score rests on.
	AvailableWeight float64 `json:"available_weight"`
}

// PairGames is how often two members played together, each with this build and position.
type PairGames struct {
	Members [2]Place `json:"members"`
	Games   int      `json:"games"`
}

// Statement is a strength or weakness with the component that it is about.
type Statement struct {
	Component string `json:"component"`
	Text      string `json:"text"`
}

// Evaluation is what is known about one configuration.
type Evaluation struct {
	Members  []Place `json:"members"`
	Evidence string  `json:"evidence"`
	Games    int     `json:"games"` // of exactly this configuration
	Record   Record  `json:"record"`
	// At most one of these is set, so a projection is never taken for a result.
	Historical  *Scores     `json:"historical"`
	Projection  *Scores     `json:"projection"`
	Pairs       []PairGames `json:"pairs"`
	Strengths   []Statement `json:"strengths"`
	Weaknesses  []Statement `json:"weaknesses"`
	Explanation []string    `json:"explanation"`
}

func (e Evaluation) scores() *Scores {
	if e.Historical != nil {
		return e.Historical
	}
	return e.Projection
}

type measured struct {
	value, adjusted float64
	games           int
	ok              bool
}

// Optimiser scores configurations of one squad's games.
type Optimiser struct {
	games    []*Game
	weights  Weights
	winRate  float64
	averages []Metric
	exact    map[[squadSize]Place][]*Game
	pairs    map[[2]Place][]*Game
	builds   map[[2]string][]*Game
	results  map[[2]Place][]measured
}

// NewOptimiser prepares games. Weights must be normalised.
func NewOptimiser(games []*Game, weights Weights) *Optimiser {
	o := &Optimiser{games: games, weights: weights, winRate: SquadWinRate(games), exact: map[[squadSize]Place][]*Game{},
		pairs: map[[2]Place][]*Game{}, builds: map[[2]string][]*Game{}, results: map[[2]Place][]measured{}}
	for _, c := range components {
		if c.measure != nil {
			o.averages = append(o.averages, c.measure(games, func(Member) bool { return true }))
		} else {
			o.averages = append(o.averages, winRate(games))
		}
	}
	for _, g := range games {
		var places []Place
		for _, m := range g.Members {
			if m.Position != "" && m.BuildID != "" {
				places = append(places, Place{m.PlayerID, m.BuildID, m.Position})
			}
		}
		sortPlaces(places)
		if len(places) == squadSize {
			key := [squadSize]Place(places)
			o.exact[key] = append(o.exact[key], g)
		}
		for _, p := range pairsOf(places) {
			o.pairs[p] = append(o.pairs[p], g)
			b := buildPair(p)
			o.builds[b] = append(o.builds[b], g)
		}
	}
	return o
}

func sortPlaces(list []Place) {
	slices.SortFunc(list, func(a, b Place) int { return strings.Compare(a.PlayerID, b.PlayerID) })
}

func buildPair(p [2]Place) [2]string {
	b := []string{p[0].BuildID, p[1].BuildID}
	slices.Sort(b)
	return [2]string(b)
}

// pairsOf needs sorted places.
func pairsOf(places []Place) (out [][2]Place) {
	for i := range places {
		for _, other := range places[i+1:] {
			out = append(out, [2]Place{places[i], other})
		}
	}
	return out
}

// measure computes every component except compatibility over some games. Fewer than 5 games with a value is missing.
func (o *Optimiser) measure(games []*Game, members []Place) []measured {
	in := func(m Member) bool {
		return slices.ContainsFunc(members, func(p Place) bool { return p.PlayerID == m.PlayerID })
	}
	out := make([]measured, len(components))
	for i, c := range components {
		if c.measure == nil {
			continue
		}
		m := c.measure(games, in)
		out[i].games = m.SampleSize
		if average := o.averages[i].Value; m.Value != nil && m.SampleSize >= lowFrom && average != nil {
			out[i] = measured{*m.Value, Shrink(*m.Value, m.SampleSize, *average), m.SampleSize, true}
		}
	}
	return out
}

// compatibility is the mean adjusted win rate of the six build pairs, at whatever positions they played.
func (o *Optimiser) compatibility(pairs [][2]Place) measured {
	list := make([]measured, len(pairs))
	for i, p := range pairs {
		games := o.builds[buildPair(p)]
		list[i].games = len(games)
		if len(games) >= lowFrom {
			raw := SquadWinRate(games)
			list[i] = measured{raw, Shrink(raw, len(games), o.winRate), len(games), true}
		}
	}
	return meanOf(list)
}

func meanOf(list []measured) measured {
	out := measured{ok: true, games: list[0].games}
	for _, m := range list {
		out.value += m.value / float64(len(list))
		out.adjusted += m.adjusted / float64(len(list))
		out.games = min(out.games, m.games)
		out.ok = out.ok && m.ok
	}
	return out
}

func (o *Optimiser) score(values []measured) *Scores {
	parts := make([]Component, len(components))
	for i, c := range components {
		m := values[i]
		parts[i] = Component{Key: c.key, Games: m.games, Average: o.averages[i].Value, Scale: c.scale, Inverted: c.inverted, Weight: o.weights[c.key]}
		if m.ok {
			parts[i].rate(m.value, m.adjusted)
		}
	}
	return scoresOf(parts)
}

// rate scores a value against the average, which must be known.
func (c *Component) rate(value, adjusted float64) {
	distance := (adjusted - *c.Average) / c.Scale
	if c.Inverted {
		distance = -distance
	}
	score := 50 + 50*max(-1, min(1, distance))
	c.Value, c.Adjusted, c.Score = &value, &adjusted, &score
}

// scoresOf combines parts by weight. The weights of missing ones are shared among the rest.
func scoresOf(parts []Component) *Scores {
	out := &Scores{Components: parts, Missing: []string{}}
	sum := 0.0
	for _, c := range parts {
		if c.Score == nil {
			out.Missing = append(out.Missing, c.Key)
			continue
		}
		sum += *c.Score * c.Weight
		out.AvailableWeight += c.Weight
	}
	if out.AvailableWeight >= 0.5-1e-9 {
		overall := sum / out.AvailableWeight
		out.Overall = &overall
	}
	return out
}

// evidence says what a configuration can be judged by, without judging it.
func (o *Optimiser) evidence(members []Place, pairs [][2]Place) string {
	if len(o.exact[[squadSize]Place(members)]) >= lowFrom {
		return Historical
	}
	for _, p := range pairs {
		if len(o.pairs[p]) < lowFrom {
			return NotEnough
		}
	}
	return Projection
}

// Evaluate rates one configuration of four members.
func (o *Optimiser) Evaluate(members []Place) Evaluation {
	members = slices.Clone(members)
	sortPlaces(members)
	pairs := pairsOf(members)
	games := o.exact[[squadSize]Place(members)]
	out := Evaluation{Evidence: o.evidence(members, pairs), Games: len(games), Record: recordOf(games, o.winRate),
		Strengths: []Statement{}, Weaknesses: []Statement{}}
	for _, p := range pairs {
		out.Pairs = append(out.Pairs, PairGames{p, len(o.pairs[p])})
	}
	last := len(components) - 1 // compatibility
	switch out.Evidence {
	case Historical:
		values := o.measure(games, members)
		values[last] = o.compatibility(pairs)
		out.Historical = o.score(values)
	case Projection:
		values := make([]measured, len(components))
		for i := range components[:last] {
			list := make([]measured, len(pairs))
			for n, p := range pairs {
				if o.results[p] == nil {
					o.results[p] = o.measure(o.pairs[p], p[:])
				}
				list[n] = o.results[p][i]
			}
			values[i] = meanOf(list)
		}
		values[last] = o.compatibility(pairs)
		out.Projection = o.score(values)
	}
	out.explain()
	out.Members = shared(Lineup{Members: members}, "lineup")
	return out
}

// explain fills in the texts. Every number in them is also in the evaluation.
func (e *Evaluation) explain() {
	s := e.scores()
	if s == nil {
		short := 0
		for _, p := range e.Pairs {
			if p.Games < lowFrom {
				short++
			}
		}
		e.Explanation = []string{
			fmt.Sprintf("Unknown: this lineup has %s, and at least %d are needed.", games(e.Games), lowFrom),
			fmt.Sprintf("It can't be projected either, because %d of its 6 pairs have fewer than %d games.", short, lowFrom)}
		return
	}
	for _, c := range s.Components {
		if c.Score == nil || c.Weight == 0 || (*c.Score > weakFrom && *c.Score < strongFrom) {
			continue
		}
		st := Statement{c.Key, statement(c, e.Evidence)}
		if *c.Score >= strongFrom {
			e.Strengths = append(e.Strengths, st)
		} else {
			e.Weaknesses = append(e.Weaknesses, st)
		}
	}
	// The furthest from average first.
	distance := func(st Statement) float64 {
		i := slices.IndexFunc(s.Components, func(c Component) bool { return c.Key == st.Component })
		return math.Abs(*s.Components[i].Score - 50)
	}
	for _, list := range []*[]Statement{&e.Strengths, &e.Weaknesses} {
		slices.SortStableFunc(*list, func(a, b Statement) int { return cmp.Compare(distance(b), distance(a)) })
		*list = (*list)[:min(shownReasons, len(*list))]
	}

	if e.Evidence == Historical {
		e.Explanation = append(e.Explanation, fmt.Sprintf("Based on %s of exactly this lineup: %d won, %d lost.", games(e.Games), e.Record.Wins, e.Record.Losses))
	} else {
		fewest := slices.MinFunc(e.Pairs, func(a, b PairGames) int { return a.Games - b.Games })
		e.Explanation = append(e.Explanation, fmt.Sprintf(
			"An estimate, not a result: this lineup has %s. It is projected from its 6 pairs, which have at least %s each.", games(e.Games), games(fewest.Games)))
	}
	if s.Overall == nil {
		e.Explanation = append(e.Explanation, fmt.Sprintf("There is no overall score, because only %.0f%% of the chosen weight could be measured.", s.AvailableWeight*100))
	} else {
		e.Explanation = append(e.Explanation, fmt.Sprintf("The overall score is %.1f, where 50 is your squad's average.", *s.Overall))
	}
	var unknown []string
	for _, c := range components {
		if slices.Contains(s.Missing, c.key) {
			unknown = append(unknown, strings.ToLower(c.what))
		}
	}
	if unknown != nil {
		e.Explanation = append(e.Explanation, "Unknown, with fewer than 5 games that recorded it: "+strings.Join(unknown, ", ")+".")
	}
}

func games(n int) string {
	if n == 1 {
		return "1 game"
	}
	return fmt.Sprintf("%d games", n)
}

func statement(c Component, evidence string) string {
	def := components[slices.IndexFunc(components, func(d component) bool { return d.key == c.Key })]
	write := func(v float64) string {
		if def.percent {
			return fmt.Sprintf("%.1f%%", v*100)
		}
		return fmt.Sprintf("%.1f", v)
	}
	if evidence == Projection || c.Key == compatibilityKey {
		return fmt.Sprintf("%s: the pairs average %s, the squad %s.", def.what, write(*c.Value), write(*c.Average))
	}
	return fmt.Sprintf("%s: %s in %s, the squad averages %s.", def.what, write(*c.Value), games(c.Games), write(*c.Average))
}

// Option is what one member is willing to play.
type Option struct {
	PlayerID  string
	Builds    []string
	Positions []string
}

// Candidates combines four options. The positions in a candidate all differ. ok is false above CandidateLimit.
func Candidates(options []Option) (out [][]Place, ok bool) {
	total := 0
	// Counting first keeps an excessive request from taking up memory.
	for _, positions := range assignments(options, nil) {
		n := 1
		for i := range positions {
			n *= len(options[i].Builds)
			if n > CandidateLimit {
				return nil, false
			}
		}
		if total += n; total > CandidateLimit {
			return nil, false
		}
	}
	for _, positions := range assignments(options, nil) {
		list := [][]Place{nil}
		for i, o := range options {
			var next [][]Place
			for _, start := range list {
				for _, build := range o.Builds {
					next = append(next, append(slices.Clone(start), Place{o.PlayerID, build, positions[i]}))
				}
			}
			list = next
		}
		out = append(out, list...)
	}
	return out, true
}

func assignments(options []Option, taken []string) [][]string {
	if len(taken) == len(options) {
		return [][]string{taken}
	}
	var out [][]string
	for _, p := range options[len(taken)].Positions {
		if !slices.Contains(taken, p) {
			out = append(out, assignments(options, append(slices.Clone(taken), p))...)
		}
	}
	return out
}

// Recommendation is a ranking of candidates. Results and projections are never in one list.
type Recommendation struct {
	Candidates        int          `json:"candidates"`
	Historical        []Evaluation `json:"historical"`
	HistoricalTotal   int          `json:"historical_total"`
	Projections       []Evaluation `json:"projections"`
	ProjectionTotal   int          `json:"projection_total"`
	InsufficientTotal int          `json:"insufficient_total"`
	// Reason explains why there is no recommendation.
	Reason *string `json:"reason"`
}

// Recommend ranks candidates and keeps the best few of each kind. One without an overall score is not ranked.
func (o *Optimiser) Recommend(candidates [][]Place, limit int) Recommendation {
	out := Recommendation{Candidates: len(candidates), Historical: []Evaluation{}, Projections: []Evaluation{}}
	for _, c := range candidates {
		members := slices.Clone(c)
		sortPlaces(members)
		if o.evidence(members, pairsOf(members)) == NotEnough {
			out.InsufficientTotal++
			continue
		}
		e := o.Evaluate(members)
		switch {
		case e.scores().Overall == nil:
			out.InsufficientTotal++
		case e.Historical != nil:
			out.Historical = append(out.Historical, e)
		default:
			out.Projections = append(out.Projections, e)
		}
	}
	out.HistoricalTotal, out.ProjectionTotal = len(out.Historical), len(out.Projections)
	for _, list := range []*[]Evaluation{&out.Historical, &out.Projections} {
		slices.SortFunc(*list, func(a, b Evaluation) int {
			return cmp.Or(cmp.Compare(*b.scores().Overall, *a.scores().Overall), cmp.Compare(b.Games, a.Games), cmp.Compare(signature(a), signature(b)))
		})
		*list = (*list)[:min(limit, len(*list))]
	}
	if out.HistoricalTotal+out.ProjectionTotal == 0 {
		reason := fmt.Sprintf("None of the %d possible lineups has enough evidence: each needs %d games, or %d games for every pair in it.", len(candidates), lowFrom, lowFrom)
		out.Reason = &reason
	}
	return out
}

func signature(e Evaluation) string {
	var out strings.Builder
	for _, m := range e.Members {
		out.WriteString(m.PlayerID + m.BuildID + m.Position)
	}
	return out.String()
}

// Against keeps the games in which the opponents included these positions, such as two centres. Games in which a
// position of theirs is unknown cannot be judged; unknown counts them.
func Against(games []*Game, positions []string) (out []*Game, unknown int) {
	count := func(list []string, p string) (n int) {
		for _, v := range list {
			if v == p {
				n++
			}
		}
		return n
	}
	for _, g := range games {
		if len(g.OpponentPositions) < teamSize {
			unknown++
			continue
		}
		if !slices.ContainsFunc(positions, func(p string) bool { return count(g.OpponentPositions, p) < count(positions, p) }) {
			out = append(out, g)
		}
	}
	return out, unknown
}
