package analytics

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

var quartet = []Place{{"a", "a1", "PG"}, {"b", "b1", "SG"}, {"c", "c1", "PF"}, {"d", "d1", "C"}}

// played returns n games of a lineup, all with the same result. Every member scores 10 points on 10 attempts.
func played(lineup []Place, n, scored, conceded int) (out []*Game) {
	for range n {
		g := &Game{ID: fmt.Sprint(len(out)), Won: scored > conceded, Scored: scored, Conceded: conceded,
			Ours: Line{Tov: ptr(10), Reb: ptr(20), Ast: ptr(15)}, Opponent: Line{Reb: ptr(20)}, OpponentPositions: Positions}
		for _, p := range lineup {
			g.Members = append(g.Members, Member{PlayerID: p.PlayerID, BuildID: p.BuildID, Position: p.Position,
				Line: Line{Pts: ptr(10), FGA: ptr(10), FTA: ptr(0)}})
		}
		out = append(out, g)
	}
	return out
}

func ptr(v int) *int { return &v }

func preset(name string) Weights {
	w, _, _ := Normalise(Presets[name])
	return w
}

func part(t *testing.T, s *Scores, key string) Component {
	t.Helper()
	if s == nil {
		t.Fatalf("no scores for %s", key)
	}
	i := slices.IndexFunc(s.Components, func(c Component) bool { return c.Key == key })
	return s.Components[i]
}

func TestAnAverageLineupScoresFifty(t *testing.T) {
	games := append(played(quartet, 5, 60, 50), played(quartet, 5, 50, 60)...)
	s := NewOptimiser(games, preset("balanced")).Evaluate(quartet).Historical
	for _, c := range s.Components {
		if c.Score == nil || math.Abs(*c.Score-50) > 1e-9 {
			t.Errorf("%s: %v", c.Key, c.Score)
		}
	}
	if math.Abs(*s.Overall-50) > 1e-9 || len(s.Missing) != 0 {
		t.Errorf("overall %v, missing %v", *s.Overall, s.Missing)
	}
}

func TestScoresByHand(t *testing.T) {
	other := []Place{{"a", "a1", "C"}, {"b", "b1", "PG"}, {"c", "c1", "SF"}, {"d", "d1", "PF"}}
	games := append(played(quartet, 10, 70, 50), played(other, 10, 50, 60)...)
	for _, g := range games[10:] {
		g.Ours.Tov = ptr(16)
	}
	s := NewOptimiser(games, preset("balanced")).Evaluate(quartet).Historical
	for key, want := range map[string]float64{
		WinRateKey:  100,                      // (1×10 + .5×10)/20 = .75, which is .25 above the average
		MarginKey:   50 + 50*7.5/10,           // 20 against 5, halfway is 12.5
		"offence":   50 + 50*5.0/10,           // 70 against 60, halfway is 65
		"defence":   50 + 50*2.5/10,           // 50 against 55, halfway is 52.5, and less is better
		"turnovers": 50 + 50*1.5/4,            // 10 against 13, halfway is 11.5, and less is better
		"assists":   50, compatibilityKey: 50, // the builds also played the lost games
	} {
		if got := *part(t, s, key).Score; math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %v instead of %v", key, got, want)
		}
	}
	// The response is enough to calculate every score and the total again.
	sum, weight := 0.0, 0.0
	for _, c := range s.Components {
		d := (*c.Adjusted - *c.Average) / c.Scale
		if c.Inverted {
			d = -d
		}
		if again := 50 + 50*max(-1, min(1, d)); math.Abs(again-*c.Score) > 1e-9 {
			t.Errorf("%s: %v again is %v", c.Key, *c.Score, again)
		}
		sum, weight = sum+*c.Score*c.Weight, weight+c.Weight
	}
	if math.Abs(sum/weight-*s.Overall) > 1e-9 || math.Abs(weight-1) > 1e-9 {
		t.Errorf("overall %v, again %v of %v", *s.Overall, sum/weight, weight)
	}
}

func TestMissingComponents(t *testing.T) {
	games := played(quartet, 6, 60, 50)
	for _, g := range games {
		g.Ours = Line{}
	}
	games[0].Members[0].Line.Pts, games[1].Members[1].Line.FGA = nil, nil // only four games with everybody's shooting
	weights, _, _ := Normalise(Weights{"turnovers": 60, MarginKey: 40})
	e := NewOptimiser(games, weights).Evaluate(quartet)
	s := e.Historical
	if got := strings.Join(s.Missing, " "); got != "efficiency turnovers rebounding assists" {
		t.Errorf("missing %s", got)
	}
	if s.Overall != nil || math.Abs(s.AvailableWeight-0.4) > 1e-9 {
		t.Errorf("overall %v with %v of the weight", s.Overall, s.AvailableWeight)
	}
	all := strings.Join(e.Explanation, " ")
	if !strings.Contains(all, "no overall score") || !strings.Contains(all, "Unknown") || !strings.Contains(all, "turnovers") {
		t.Errorf("explained as %s", all)
	}
	for _, w := range e.Weaknesses {
		if slices.Contains(s.Missing, w.Component) {
			t.Errorf("%s is missing, not weak", w.Component)
		}
	}
	weights, _, _ = Normalise(Weights{"turnovers": 50, MarginKey: 50})
	if s := NewOptimiser(games, weights).Evaluate(quartet).Historical; s.Overall == nil || math.Abs(*s.Overall-50) > 1e-9 {
		t.Errorf("half of the weight gives %v", s.Overall)
	}
}

// swap returns the quartet with one member at another position.
func swap(i int, position string) []Place {
	out := slices.Clone(quartet)
	out[i].Position = position
	return out
}

func TestEvidence(t *testing.T) {
	w := preset("balanced")
	for n, want := range map[int]string{4: NotEnough, 5: Historical} {
		if e := NewOptimiser(played(quartet, n, 60, 50), w).Evaluate(quartet); e.Evidence != want || e.Games != n {
			t.Errorf("%d games are %s", n, e.Evidence)
		}
	}
	if e := NewOptimiser(played(quartet, 2, 60, 50), w).Evaluate(quartet); e.Evidence != NotEnough || e.scores() != nil || e.Record.Wins != 2 {
		t.Errorf("2–0 is %+v", e)
	}

	// Never played like this, but each pair of it did, five times: one at a time sits in another spot.
	var games []*Game
	for i := range quartet {
		games = append(games, played(swap(i, "SF"), 3, 60, 50)...)
	}
	e := NewOptimiser(games, w).Evaluate(quartet)
	if e.Evidence != Projection || e.Historical != nil || e.Games != 0 || len(e.Pairs) != 6 || e.Pairs[0].Games != 6 {
		t.Errorf("projection %+v", e)
	}
	if c := part(t, e.Projection, MarginKey); *c.Value != 10 || c.Games != 6 {
		t.Errorf("projected margin %v over %d", *c.Value, c.Games)
	}
	if !strings.HasPrefix(e.Explanation[0], "An estimate, not a result") {
		t.Errorf("explained as %s", e.Explanation[0])
	}
	// Without some games of c and d, one pair has four games and the projection is gone.
	games = slices.DeleteFunc(games, func(g *Game) bool { return g.ID == "0" && g.Members[0].Position == "SF" })
	games = slices.DeleteFunc(games, func(g *Game) bool { return g.ID == "1" && g.Members[0].Position == "SF" })
	e = NewOptimiser(games, w).Evaluate(quartet)
	if e.Evidence != NotEnough || e.Projection != nil {
		t.Errorf("a pair with four games gives %s", e.Evidence)
	}
	if !strings.Contains(strings.Join(e.Explanation, " "), "3 of its 6 pairs have fewer than 5 games") {
		t.Errorf("explained as %v", e.Explanation)
	}
}

func TestStrengthsAndWeaknesses(t *testing.T) {
	other := swap(0, "SF")
	games := append(played(quartet, 10, 90, 85), played(other, 10, 50, 49)...)
	e := NewOptimiser(games, preset("balanced")).Evaluate(quartet)
	if len(e.Strengths) != 1 || e.Strengths[0].Component != "offence" || e.Strengths[0].Text != "Points scored: 90.0 in 10 games, the squad averages 70.0." {
		t.Errorf("strengths %+v", e.Strengths)
	}
	if len(e.Weaknesses) != 1 || e.Weaknesses[0].Text != "Points conceded: 85.0 in 10 games, the squad averages 67.0." {
		t.Errorf("weaknesses %+v", e.Weaknesses)
	}
	for _, text := range append(e.Explanation, e.Strengths[0].Text) {
		for _, promise := range []string{"will", "because of", "best", "guarantee"} {
			if strings.Contains(text, promise) {
				t.Errorf("%q promises too much", text)
			}
		}
	}
}

func TestWeights(t *testing.T) {
	for _, w := range []Weights{{}, {MarginKey: 0}, {MarginKey: -1}, {MarginKey: 101}, {"luck": 1}, {MarginKey: math.NaN()}} {
		if _, _, ok := Normalise(w); ok {
			t.Errorf("%v was accepted", w)
		}
	}
	games := append(played(quartet, 10, 90, 80), played(swap(0, "SF"), 10, 50, 45)...)
	score := func(w Weights) float64 {
		n, _, _ := Normalise(w)
		return *NewOptimiser(games, n).Evaluate(quartet).Historical.Overall
	}
	if a, b := score(Weights{"offence": 10, "defence": 5}), score(Weights{"offence": 40, "defence": 20}); math.Abs(a-b) > 1e-9 {
		t.Errorf("%v and %v", a, b)
	}
	if a, b := score(Weights{"offence": 10}), score(Weights{"offence": 10, "defence": 0}); a != b || a < 90 {
		t.Errorf("a weight of 0 changed %v to %v", a, b)
	}
	for name, p := range Presets {
		total := 0.0
		for _, key := range ComponentKeys() {
			if _, ok := p[key]; !ok {
				t.Errorf("%s does not mention %s", name, key)
			}
			total += p[key]
		}
		if total != 100 || len(p) != len(components) {
			t.Errorf("%s adds up to %v", name, total)
		}
	}
	// One lineup scores and concedes a lot, the other little.
	slow := swap(0, "SF")
	for name, want := range map[string]string{"offence": "PG", "defence": "SF"} {
		r := NewOptimiser(games, preset(name)).Recommend([][]Place{quartet, slow}, 5)
		if got := r.Historical[0].Members; !slices.ContainsFunc(got, func(p Place) bool { return p.PlayerID == "a" && p.Position == want }) {
			t.Errorf("%s prefers %v", name, got)
		}
	}
}

func TestCandidates(t *testing.T) {
	list, ok := Candidates([]Option{{"a", []string{"a1", "a2"}, []string{"PG", "SG"}}, {"b", []string{"b1"}, []string{"PG", "SG"}},
		{"c", []string{"c1", "c2", "c3"}, []string{"PF"}}, {"d", []string{"d1"}, []string{"C", "PF"}}})
	if !ok || len(list) != 2*2*3 { // two ways to place a and b, then builds
		t.Errorf("%d candidates", len(list))
	}
	for _, c := range list {
		seen := map[string]bool{}
		for _, p := range c {
			if seen[p.Position] || p.BuildID[:1] != p.PlayerID {
				t.Errorf("%v", c)
			}
			seen[p.Position] = true
		}
	}
	same := []Option{{"a", []string{"x"}, []string{"C"}}, {"b", []string{"x"}, []string{"C"}}, {"c", []string{"x"}, Positions}, {"d", []string{"x"}, Positions}}
	if list, ok := Candidates(same); !ok || len(list) != 0 {
		t.Errorf("two centres gave %v", list)
	}
	many := make([]string, 5)
	for i := range same {
		same[i].Builds, same[i].Positions = many, Positions
	}
	if list, ok := Candidates(same); ok || list != nil { // 120 × 625
		t.Error("75 000 candidates were accepted")
	}
}

func TestRecommend(t *testing.T) {
	games := played(quartet, 5, 50, 60)
	for i := range quartet {
		games = append(games, played(swap(i, "SF"), 4, 80, 50)...)
	}
	projected, unknown := []Place{{"a", "a1", "SF"}, quartet[1], quartet[2], quartet[3]}, swap(1, "PG")
	unknown[0].Position = "SG"
	o := NewOptimiser(games, preset("balanced"))
	r := o.Recommend([][]Place{unknown, projected, quartet}, 5)
	if r.Candidates != 3 || r.HistoricalTotal != 1 || len(r.Historical) != 1 || r.InsufficientTotal != 2 || r.Reason != nil {
		t.Errorf("got %+v", r)
	}
	for _, e := range r.Historical {
		if e.Projection != nil {
			t.Error("a projection is among the results")
		}
	}
	if r := o.Recommend([][]Place{unknown}, 5); r.Reason == nil || len(r.Historical)+len(r.Projections) != 0 {
		t.Errorf("no evidence gave %+v", r)
	}
	// Equal lineups keep one order, whichever comes first.
	slow := swap(0, "SF")
	games = append(played(quartet, 5, 60, 50), played(slow, 5, 60, 50)...)
	o = NewOptimiser(games, preset("balanced"))
	a, b := o.Recommend([][]Place{quartet, slow}, 1), o.Recommend([][]Place{slow, quartet}, 1)
	if signature(a.Historical[0]) != signature(b.Historical[0]) || len(a.Historical) != 1 || a.HistoricalTotal != 2 {
		t.Error("a tie depends on the order of candidates")
	}
}

func TestAgainst(t *testing.T) {
	game := func(positions ...string) *Game { return &Game{OpponentPositions: positions} }
	list := []*Game{game("PG", "SG", "SF", "C", "C"), game("PG", "SG", "SF", "PF", "C"), game("C", "C")}
	for want, positions := range map[int][]string{1: {"C", "C"}, 2: {"C"}, 0: {"PG", "PG"}} {
		got, unknown := Against(list, positions)
		if len(got) != want || unknown != 1 {
			t.Errorf("%v: %d games, %d unknown", positions, len(got), unknown)
		}
	}
}
