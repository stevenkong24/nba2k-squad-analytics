package vision

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/draw"
)

// screen is a drawn imitation of a screenshot, built from the shipped characters.
type screen struct {
	*image.RGBA
	t     *testing.T
	known alphabet
}

func newScreen(t *testing.T) screen {
	t.Helper()
	known, err := knownGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	s := screen{image.NewRGBA(image.Rect(0, 0, screenW, screenH)), t, known}
	s.fill(s.Rect, color.Black)
	return s
}

func (s screen) fill(r image.Rectangle, c color.Color) {
	draw.Draw(s, r, image.NewUniform(c), image.Point{}, draw.Src)
}

// write centres text on a point, enlarged like the reader reduces it.
func (s screen) write(at image.Point, set, text string, scale float64, ink color.Color) {
	s.t.Helper()
	var line []example
	width := 0
	size := func(px int) int { return int(float64(px)/scale + 0.5) }
	for _, label := range strings.Split(text, "") {
		// The boldest example survives being drawn and read again best.
		var boldest example
		most := 0
		for _, e := range s.known[set] {
			ink := 0
			for _, v := range e.Pixels {
				ink += int(v)
			}
			if e.Label == label && ink > most {
				boldest, most = e, ink
			}
		}
		if most == 0 {
			s.t.Fatalf("no example of %q in %s", label, set)
		}
		line, width = append(line, boldest), width+size(boldest.Width)+3
	}
	x := at.X - width/2
	for _, e := range line {
		w, h := size(e.Width), size(e.Height)
		mask := image.NewAlpha(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(mask, mask.Rect, &image.Alpha{Pix: e.Pixels, Stride: glyphW, Rect: image.Rect(0, 0, glyphW, glyphH)},
			image.Rect(0, 0, glyphW, glyphH), draw.Src, nil)
		y := at.Y - h/2
		draw.DrawMask(s, image.Rect(x, y, x+w, y+h), image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Over)
		x += w + 3
	}
}

func (s screen) png() []byte {
	s.t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, s); err != nil {
		s.t.Fatal(err)
	}
	return b.Bytes()
}

var boxScore = strings.Fields("A+ 20 0 11 4 5 6 7 10/23 0/0 4/7")

func gameScreen(t *testing.T) screen {
	t.Helper()
	s := newScreen(t)
	for at, c := range gamePins {
		s.fill(image.Rect(490, at.Y-16, 1766, at.Y+16), c)
	}
	s.fill(image.Rect(490, 264, 1766, 298), color.RGBA{255, 240, 0, 255}) // the cursor
	for team := range rowY {
		for q, x := range quarterX {
			s.write(image.Pt(x, quarterY[team]), quarters, []string{"6", "12", "20", "17"}[q], quarterScale, color.White)
		}
		s.write(image.Pt(428, scoreY[team]), quarters, []string{"75", "80"}[team], scoreScale, color.White)
		for x := range []int{6, 8}[team] { // My Team, then Opponent
			left := 616 + x*[]int{16, 13}[team]
			s.fill(image.Rect(left, sideY[team]-6, left+7, sideY[team]+6), color.White)
		}
		for i, y := range rowY[team] {
			for c, x := range columnX {
				set, ink := counts, color.Color(color.White)
				if c == 0 {
					set = grades
				}
				if team == 0 && i == 0 {
					ink = color.RGBA{40, 40, 0, 255}
				} else if i == 5 {
					ink = color.RGBA{250, 220, 20, 255}
				}
				s.write(image.Pt(x, y), set, boxScore[c], enlarge, ink)
			}
		}
	}
	s.fill(image.Rect(597, rowY[0][0]-5, 604, rowY[0][0]+5), color.RGBA{0, 254, 0, 255})
	s.fill(image.Rect(597, rowY[1][3]-5, 604, rowY[1][3]+5), color.RGBA{254, 0, 0, 255})
	return s
}

func buildScreen(t *testing.T) screen {
	t.Helper()
	s := newScreen(t)
	for i, x := range barX {
		frame, back, ink := barColour(i), color.RGBA{20, 22, 23, 255}, color.Color(color.White)
		if i == 3 {
			frame, back, ink = barCursor, barCursor, color.Black
		}
		s.fill(image.Rect(x-24, barTop-2, x+24, barBottom+2), frame)
		s.fill(image.Rect(x-21, barTop+4, x+21, barBottom-2), back)
		s.write(image.Pt(x, 920), ratings, fmt.Sprint(70+i), enlarge, ink)
	}
	s.write(image.Pt(959, 64), ratings, "98", overallScale, color.RGBA{30, 230, 170, 255})
	return s
}

func readLocal(t *testing.T, kind Kind, screenshots ...[]byte) (Response, error) {
	t.Helper()
	known, err := knownGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, len(barX))
	for i := range keys {
		keys[i] = fmt.Sprint("a", i)
	}
	req := Request{Kind: kind, AttributeKeys: keys}
	for _, data := range screenshots {
		req.Images = append(req.Images, Image{Data: data})
	}
	return local{known, tesseract{}}.Extract(t.Context(), req)
}

func decodeLocal[T any](t *testing.T, kind Kind, screens ...screen) T {
	t.Helper()
	var screenshots [][]byte
	for _, s := range screens {
		screenshots = append(screenshots, s.png())
	}
	res, err := readLocal(t, kind, screenshots...)
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(kind, res.Payload); err != nil {
		t.Fatal(err)
	}
	p, err := Decode[T](res.Payload)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func show[T any](f Field[T]) string {
	if f.Value == nil {
		return "null " + string(f.Confidence)
	}
	return fmt.Sprint(*f.Value, " ", f.Confidence)
}

func TestLocalReadsABoxScoreWithoutTesseract(t *testing.T) {
	t.Parallel()
	p := decodeLocal[GamePayload](t, Game, gameScreen(t))
	if len(p.Teams) != 2 || show(p.Teams[0].Side) != "ours high" || show(p.Teams[1].Side) != "opponent high" {
		t.Fatalf("got %+v", p.Teams)
	}
	if len(p.Matchups) != 1 || p.Matchups[0] != (Matchup{Ours: 1, Opponent: 4}) {
		t.Errorf("matchups %v", p.Matchups)
	}
	if show(p.Teams[0].Score) != "75 high" || show(p.Teams[1].Score) != "80 high" {
		t.Errorf("scores %s and %s", show(p.Teams[0].Score), show(p.Teams[1].Score))
	}
	for _, team := range p.Teams {
		got := ""
		for _, q := range team.Quarters {
			got += show(q) + ","
		}
		if got != "6 high,12 high,20 high,17 high," {
			t.Errorf("quarters %s", got)
		}
		if len(team.Players) != 5 {
			t.Fatalf("got %d players", len(team.Players))
		}
		for i, r := range append(team.Players, team.Total) {
			got := show(r.Grade)
			for _, f := range []Field[int]{r.Pts, r.Reb, r.Ast, r.Stl, r.Blk, r.Pf, r.Tov, r.Fgm, r.Fga, r.Tpm, r.Tpa, r.Ftm, r.Fta} {
				got += "," + show(f)
			}
			if want := "A+ high,20 high,0 high,11 high,4 high,5 high,6 high,7 high,10 high,23 high,0 high,0 high,4 high,7 high"; got != want {
				t.Errorf("row %d: got %s", i+1, got)
			}
			if show(r.Gamertag) != "null low" {
				t.Errorf("a gamertag was read without Tesseract: %s", show(r.Gamertag))
			}
		}
	}
	if len(p.Notes) != 1 || !strings.Contains(p.Notes[0], "Tesseract is not installed") {
		t.Errorf("notes: %v", p.Notes)
	}
}

func TestLocalReadsABuildWithoutTesseract(t *testing.T) {
	t.Parallel()
	p := decodeLocal[BuildPayload](t, Build, buildScreen(t))
	for i := range barX {
		if got := show(p.Attributes[fmt.Sprint("a", i)]); got != fmt.Sprint(70+i, " high") {
			t.Errorf("attribute %d: got %s", i, got)
		}
	}
	if len(p.Attributes) != 21 || show(p.Overall) != "98 high" || show(p.HeightIn) != "null low" || show(p.Position) != "null low" || len(p.Notes) != 1 {
		t.Errorf("got %d attributes, overall %s, height %s, notes %v", len(p.Attributes), show(p.Overall), show(p.HeightIn), p.Notes)
	}
}

func TestLocalCombinesBuildScreenshots(t *testing.T) {
	t.Parallel()
	back := color.RGBA{20, 22, 23, 255}
	one, two := buildScreen(t), buildScreen(t)
	one.fill(image.Rect(barX[0]-20, 905, barX[0]+20, 936), back)
	two.fill(image.Rect(barX[20]-20, 905, barX[20]+20, 936), back)
	two.fill(image.Rect(barX[5]-20, 905, barX[5]+20, 936), back)
	two.write(image.Pt(barX[5], 920), ratings, "85", enlarge, color.White)

	p := decodeLocal[BuildPayload](t, Build, one, two)
	if show(p.Attributes["a0"]) != "70 high" || show(p.Attributes["a20"]) != "90 high" || show(p.Attributes["a1"]) != "71 high" {
		t.Errorf("got %v", p.Attributes)
	}
	if got := show(p.Attributes["a5"]); got != "null low" {
		t.Errorf("a conflict became %s", got)
	}
	if len(p.Conflicts) != 1 || p.Conflicts[0].Field != "attributes.a5" || strings.Join(p.Conflicts[0].Values, ",") != "75,85" {
		t.Errorf("conflicts: %+v", p.Conflicts)
	}
	if len(p.Notes) != 1 {
		t.Errorf("a note was repeated: %v", p.Notes)
	}

	if _, err := readLocal(t, Build, one.png(), newScreen(t).png()); err == nil || IsTemporary(err) || !strings.Contains(err.Error(), "screenshot 2") {
		t.Errorf("the second screenshot is wrong: %v", err)
	}
}

func TestLocalCombinesBoxScores(t *testing.T) {
	t.Parallel()
	one, two := gameScreen(t), gameScreen(t)
	x, y := columnX[1], rowY[0][1]
	one.fill(image.Rect(x-40, y-16, x+40, y+16), color.Black)
	p := decodeLocal[GamePayload](t, Game, one, two)
	if got := show(p.Teams[0].Players[1].Pts); got != "20 high" || len(p.Conflicts) != 0 || len(p.Matchups) != 1 {
		t.Errorf("points %s, conflicts %v, matchups %v", got, p.Conflicts, p.Matchups)
	}
}

func TestLocalDoubtsCoveredValues(t *testing.T) {
	t.Parallel()
	grey := color.RGBA{120, 120, 120, 255}

	s := gameScreen(t)
	x, y := columnX[1], rowY[0][1]
	s.fill(image.Rect(x-40, y-16, x+40, y+16), color.Black)                              // empty
	s.fill(image.Rect(columnX[3]+1, y-20, columnX[3]+50, y+20), grey)                    // half of 11
	s.fill(image.Rect(columnX[8]+2, y-20, columnX[8]+80, y+20), color.Black)             // the end of 10/23
	s.fill(image.Rect(columnX[9]-60, y-20, columnX[9]+60, y+2), grey)                    // the top of 0/0
	s.fill(image.Rect(600, sideY[1]-16, 650, sideY[1]+16), gamePins[image.Pt(560, 545)]) // the start of Opponent
	p := decodeLocal[GamePayload](t, Game, s)
	r := p.Teams[0].Players[1]
	if show(r.Pts) != "null low" {
		t.Errorf("an empty cell became %s", show(r.Pts))
	}
	for what, f := range map[string]Field[int]{"half": r.Ast, "cut off made": r.Fgm, "cut off attempted": r.Fga, "top": r.Tpm} {
		if f.Confidence != Low {
			t.Errorf("%s is %s", what, show(f))
		}
	}
	if show(r.Reb) != "0 high" || show(p.Teams[1].Side) != "null low" {
		t.Errorf("neighbour %s, covered side %s", show(r.Reb), show(p.Teams[1].Side))
	}

	b := buildScreen(t)
	b.fill(image.Rect(barX[19]-40, 915, barX[19]+30, 1000), grey)                             // a logo
	b.fill(image.Rect(barX[0]+1, 905, barX[0]+20, 936), color.RGBA{20, 22, 23, 255})          // one of two digits
	b.fill(image.Rect(barX[7]-10, barBottom-1, barX[7]+10, barBottom+20), color.RGBA{A: 255}) // only the frame
	q := decodeLocal[BuildPayload](t, Build, b)
	for _, key := range []string{"a0", "a7", "a19"} {
		if f := q.Attributes[key]; f.Confidence != Low {
			t.Errorf("covered %s is %s", key, show(f))
		}
	}
}

func TestLocalRefusesOtherScreens(t *testing.T) {
	t.Parallel()
	small := newScreen(t)
	small.RGBA = image.NewRGBA(image.Rect(0, 0, 1280, 720))
	for want, c := range map[string]struct {
		kind Kind
		data []byte
	}{
		"1280 × 720 pixels":                {Game, small.png()},
		"was not recognised":               {Game, newScreen(t).png()},
		"not a box score":                  {Game, buildScreen(t).png()},
		"not an Attribute Upgrades screen": {Build, gameScreen(t).png()},
		"decode screenshot":                {Build, []byte("no image")},
	} {
		if _, err := readLocal(t, c.kind, c.data); err == nil || IsTemporary(err) || !strings.Contains(err.Error(), want) {
			t.Errorf("want a permanent error with %q, got %v", want, err)
		}
	}
	if _, err := (local{}).Extract(t.Context(), Request{Kind: Game}); err == nil || IsTemporary(err) {
		t.Errorf("no image: %v", err)
	}
}

func TestTextLines(t *testing.T) {
	t.Parallel()
	line := func(s string) Field[string] { return Field[string]{&s, Medium} }
	for in, want := range map[string]string{
		`HT: 6'9" | WT: 235 lbs | WS: 7'0"`:  "81 medium,235 medium,84 medium",
		`HT:6°11" | WT:241lbs | WS:7’5”`:     "83 medium,241 medium,89 medium",
		`HT: 6'13" | WT: 235 lbs | WS: 7'0"`: "null low,235 medium,84 medium",
		`HT: 6'9" | WT: lbs | WS: 7'0"`:      "null low,null low,null low",
		`HT: 69 | WT: 235 lbs | WS: 70`:      "null low,null low,null low",
		``:                                   "null low,null low,null low",
	} {
		h, w, ws := body(line(in))
		if got := show(h) + "," + show(w) + "," + show(ws); got != want {
			t.Errorf("%s: got %s", in, got)
		}
	}
	for in, want := range map[string]string{
		"SF | The Specialist": "SF medium,The Specialist medium",
		"C | 3-Level Threat":  "C medium,3-Level Threat medium",
		"Center | From Deep":  "null low,null low",
		"SF":                  "null low,null low",
	} {
		p, n := positionAndName(line(in))
		if got := show(p) + "," + show(n); got != want {
			t.Errorf("%s: got %s", in, got)
		}
	}
	if made, attempted := madeOf("8/6", true); made.Confidence != Low || attempted.Confidence != Low {
		t.Error("more made than attempted was believed")
	}
}

// program writes a stand-in for Tesseract.
func program(t *testing.T, script string) tesseract {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tesseract")
	if err := os.WriteFile(path, []byte("#!/bin/sh\ncat > /dev/null\n"+script), 0o700); err != nil { //nolint:gosec // must be executable
		t.Fatal(err)
	}
	return tesseract{path}
}

func TestTesseractOutput(t *testing.T) {
	t.Parallel()
	c := cell{img: image.NewGray(image.Rect(0, 0, 9, 9)), clean: true}
	word := func(score, text string) string {
		return `printf '5\t1\t1\t1\t1\t1\t0\t0\t9\t9\t` + score + `\t` + text + `\n'` + "\n"
	}
	text, score, err := program(t, `printf 'level\tpage_num\n4\t1\t1\t1\t1\t0\t0\t0\t9\t9\t-1\t\n'`+"\n"+
		word("91.5", "SF")+word("3", "|")+word("88", "Two")).line(t.Context(), c)
	if err != nil || text != "SF | Two" || score != 88 {
		t.Errorf("got %q, %v, %v", text, score, err)
	}

	r := &reading{ctx: t.Context(), local: local{ocr: program(t, word("60", "Guess"))}}
	if got := show(r.text("x", c)); got != "Guess low" {
		t.Errorf("a poor score gave %s", got)
	}

	// Broken once means broken for every text, so it is explained once and not tried again.
	r = &reading{ctx: t.Context(), local: local{ocr: program(t, "echo 'no language data' >&2; exit 1")}}
	for range 2 {
		if got := show(r.text("x", c)); got != "null low" {
			t.Errorf("got %s", got)
		}
	}
	if len(r.notes) != 1 || !strings.Contains(r.notes[0], "no language data") {
		t.Errorf("notes: %v", r.notes)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := program(t, "").line(ctx, c); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}
