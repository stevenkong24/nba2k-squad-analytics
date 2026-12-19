package vision

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/image/draw"
)

// expected is one entry of expected.json, which a person filled in by eye. It names real players, so it stays in data/.
type expected struct {
	Kind     Kind       `json:"kind"`
	Sides    []string   `json:"sides"`
	Rows     [][]string `json:"rows"` // name, grade, seven counts, three pairs
	Quarters [][]string `json:"quarters"`
	Arrows   []int      `json:"arrows"` // our row and the opponent's, from 1
	Ratings  []string   `json:"ratings"`
	Overall  string     `json:"overall"`
	Gamertag string     `json:"gamertag"`
	Height   int        `json:"height"`
	Weight   int        `json:"weight"`
	Wingspan int        `json:"wingspan"` // 0 when the screen does not show it
	Position string     `json:"position"`
	Name     string     `json:"name"`
}

// verdict is what became of one value. A missing one is asked from a person; a wrong one can slip through.
type verdict string

const (
	right   verdict = "right"
	missing verdict = "missing"
	wrong   verdict = "wrong"
)

// judge compares a value that was read with the one a person saw. A person writes ? for what nobody can read.
func judge(want, got string, c Confidence) verdict {
	switch {
	case want == got || want == "?" && c == Low:
		return right
	case got == "":
		return missing
	}
	return wrong
}

type tally map[verdict]map[Confidence]int

func (t tally) add(v verdict, c Confidence) {
	if t[v] == nil {
		t[v] = map[Confidence]int{}
	}
	t[v][c]++
}

// unmarked counts the values that look reliable and are not right.
func (t tally) unmarked() (n int) {
	for _, v := range []verdict{missing, wrong} {
		n += t[v][High] + t[v][Medium]
	}
	return n
}

func (t tally) String() string {
	all := func(v verdict) int { return t[v][High] + t[v][Medium] + t[v][Low] }
	return fmt.Sprintf("right %d of %d, missing %d, wrong %d (confidence high %d, medium %d, low %d)", all(right),
		all(right)+all(missing)+all(wrong), all(missing), all(wrong), t[wrong][High], t[wrong][Medium], t[wrong][Low])
}

func TestJudge(t *testing.T) {
	for _, tc := range []struct {
		want, got string
		c         Confidence
		verdict   verdict
	}{
		{"12", "12", High, right}, {"0", "0", Low, right}, {"?", "", Low, right}, {"?", "7", High, wrong},
		{"0", "", Low, missing}, {"12", "", Low, missing}, {"12", "1", Low, wrong}, {"", "3", High, wrong},
	} {
		if got := judge(tc.want, tc.got, tc.c); got != tc.verdict {
			t.Errorf("%q read as %q with %s confidence: %s", tc.want, tc.got, tc.c, got)
		}
	}
	sum := tally{}
	for _, c := range []Confidence{High, Low, Low} {
		sum.add(wrong, c)
	}
	sum.add(missing, Low)
	sum.add(right, High)
	if got := sum.String(); got != "right 1 of 5, missing 1, wrong 3 (confidence high 1, medium 0, low 2)" || sum.unmarked() != 1 {
		t.Errorf("got %s, %d unmarked", got, sum.unmarked())
	}
}

// TestRealScreenshots measures the reader on real screenshots and never prints a name:
//
//	SCREENSHOTS=../../../data go test ./internal/vision -run Real -v
//
// Each screenshot is read with examples from the others only. LEARN=1 then writes glyphs.json from all of them.
func TestRealScreenshots(t *testing.T) {
	dir := os.Getenv("SCREENSHOTS")
	if dir == "" {
		t.Skip("set SCREENSHOTS to the folder with real screenshots and expected.json")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]expected{}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for name := range want {
		if files[name], err = os.ReadFile(filepath.Join(dir, name)); err != nil { //nolint:gosec // a local test file
			t.Fatal(err)
		}
	}
	learnFrom := func(skip string) alphabet {
		a := alphabet{}
		for _, name := range slices.Sorted(maps.Keys(want)) {
			if name != skip {
				learnScreenshot(t, a, files[name], want[name])
			}
		}
		a.addSingle()
		return a
	}
	if os.Getenv("LEARN") != "" {
		all := learnFrom("")
		var b bytes.Buffer
		b.WriteString("{")
		for i, set := range []string{counts, grades, ratings, quarters} {
			fmt.Fprintf(&b, "%s\n%q: [", []string{"", ","}[min(i, 1)], set)
			for j, e := range all[set] {
				line, _ := json.Marshal(e) //nolint:errchkjson // plain values
				fmt.Fprintf(&b, "%s\n%s", []string{"", ","}[min(j, 1)], line)
			}
			b.WriteString("]")
			t.Logf("%s: %d examples", set, len(all[set]))
		}
		b.WriteString("}\n")
		if err := os.WriteFile("glyphs.json", b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}

	embedded, err := knownGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	for _, round := range []string{"examples from the other screenshots", "shipped examples"} {
		results := map[string]tally{}
		for name, w := range want {
			glyphs := embedded
			if round != "shipped examples" {
				glyphs = learnFrom(name)
			}
			l := local{glyphs, findTesseract()}
			keys := make([]string, len(attributeUpgrades.barX))
			for i := range keys {
				keys[i] = strconv.Itoa(i)
			}
			res, err := l.Extract(t.Context(), Request{Kind: w.Kind, Images: []Image{{Data: files[name]}}, AttributeKeys: keys})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			compare(t, results, name, res, w)
		}
		for _, what := range slices.Sorted(maps.Keys(results)) {
			t.Logf("%s, %-10s %s", round, what, results[what])
			if n := results[what].unmarked(); n > 0 && what != "gamertag" {
				t.Errorf("%s: %d misread %s values have no mark", round, n, what)
			}
		}
	}
}

func learnScreenshot(t *testing.T, a alphabet, data []byte, w expected) {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	gray := image.NewGray(img.Bounds())
	draw.Copy(gray, image.Point{}, img, img.Bounds(), draw.Src, nil)
	if s := findBuildScreen(img); s != nil {
		for i, v := range w.Ratings {
			if v != "?" {
				a.learn(ratings, s.ratingCell(gray, i), v)
			}
		}
		a.learn(ratings, cut(gray, s.overall, overallScale), w.Overall)
	}
	for team, scores := range w.Quarters {
		for q, v := range scores {
			a.learn(quarters, cut(gray, quarterBox(team, q), quarterScale), v)
		}
		a.learn(quarters, cut(gray, scoreBox(team), scoreScale), w.Rows[team*6+5][2])
	}
	for i, row := range w.Rows {
		for c, x := range columnX {
			set := counts
			if c == 0 {
				set = grades
			}
			a.learn(set, gameCell(gray, c, x, rowY[i/6][i%6]), row[c+1])
		}
	}
}

func compare(t *testing.T, results map[string]tally, name string, res Response, w expected) {
	t.Helper()
	var seen []look
	if err := json.Unmarshal(res.Raw, &seen); err != nil {
		t.Fatal(err)
	}
	count := func(what, at, want, got string, c Confidence) {
		if results[what] == nil {
			results[what] = tally{}
		}
		v := judge(want, got, c)
		results[what].add(v, c)
		if v != right && what != "gamertag" { // a gamertag is never printed
			t.Logf("  %s with %s confidence: %s %s %s: want %q, got %q", v, c, name, what, at, want, got)
			for _, l := range seen {
				if l.At == at {
					t.Logf("    saw %q", l.Text)
				}
			}
		}
		if want == got && c == Low && what != "gamertag" && os.Getenv("DETAIL") != "" {
			t.Logf("  right but marked: %s %s %s: %q", name, what, at, got)
		}
	}
	number := func(f Field[int]) string {
		if f.Value == nil {
			return ""
		}
		return strconv.Itoa(*f.Value)
	}
	text := func(f Field[string]) string {
		if f.Value == nil {
			return ""
		}
		return *f.Value
	}
	if w.Kind == Build {
		p, err := Decode[BuildPayload](res.Payload)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range w.Ratings {
			f := p.Attributes[strconv.Itoa(i)]
			count("rating", strconv.Itoa(i), v, number(f), f.Confidence)
		}
		count("overall", "", w.Overall, number(p.Overall), p.Overall.Confidence)
		count("body", "height", strconv.Itoa(w.Height), number(p.HeightIn), p.HeightIn.Confidence)
		count("body", "weight", strconv.Itoa(w.Weight), number(p.WeightLb), p.WeightLb.Confidence)
		count("body", "wingspan", strings.TrimPrefix(strconv.Itoa(w.Wingspan), "0"), number(p.WingspanIn), p.WingspanIn.Confidence)
		count("position", "", w.Position, text(p.Position), p.Position.Confidence)
		count("build name", "", w.Name, text(p.Name), p.Name.Confidence)
		count("gamertag", "", w.Gamertag, text(p.Gamertag), p.Gamertag.Confidence)
		return
	}
	p, err := Decode[GamePayload](res.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Matchups) != 1 || p.Matchups[0] != (Matchup{w.Arrows[0], w.Arrows[1]}) {
		t.Errorf("%s: the arrows mark %v, not %v", name, p.Matchups, w.Arrows)
	}
	for i, team := range p.Teams {
		count("score", strconv.Itoa(i), w.Rows[i*6+5][2], number(team.Score), team.Score.Confidence)
		for q, f := range team.Quarters {
			count("quarter", fmt.Sprintf("team %d quarter %d", i+1, q+1), w.Quarters[i][q], number(f), f.Confidence)
		}
		count("side", strconv.Itoa(i), w.Sides[i], text(team.Side), team.Side.Confidence)
		for j, r := range append(team.Players, team.Total) {
			row, at := w.Rows[i*6+j], fmt.Sprintf("team %d row %d", i+1, j+1)
			if j < 5 {
				count("gamertag", at, row[0], text(r.Gamertag), r.Gamertag.Confidence)
			}
			count("grade", at, row[1], text(r.Grade), r.Grade.Confidence)
			for k, f := range []Field[int]{r.Pts, r.Reb, r.Ast, r.Stl, r.Blk, r.Pf, r.Tov} {
				count("count", fmt.Sprintf("%s column %d", at, k+2), row[k+2], number(f), f.Confidence)
			}
			for k, f := range [][2]Field[int]{{r.Fgm, r.Fga}, {r.Tpm, r.Tpa}, {r.Ftm, r.Fta}} {
				pair := strings.Trim(number(f[0])+"/"+number(f[1]), "/")
				count("count", fmt.Sprintf("%s column %d", at, k+9), row[k+9], pair, f[0].Confidence)
			}
		}
	}
}
