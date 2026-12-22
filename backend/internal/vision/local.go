package vision

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // registers the decoder
	_ "image/png"  // registers the decoder
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // registers the decoder
)

// local reads the known NBA 2K27 screens on this computer. Nothing leaves it.
type local struct {
	glyphs alphabet
	ocr    tesseract
}

func newLocal() (Extractor, error) {
	glyphs, err := knownGlyphs()
	if err != nil {
		return nil, fmt.Errorf("read known glyphs: %w", err)
	}
	return local{glyphs, findTesseract()}, nil
}

const (
	screenW, screenH = 1920, 1080
	byHand           = "You can enter the values by hand."
)

// buildScreen says where a screen shows a build, in pixels. Bars are in the order of the edition's attributes.
type buildScreen struct {
	barX        []int
	top, bottom int // of a bar's frame
	// The frame of each bar has its group's colour, or white under the cursor.
	colours     []color.RGBA
	rating      image.Rectangle // around the value, relative to the middle of the bar
	ratingScale float64         // brings the digits to the size of the known ones
	overall     image.Rectangle
	gamertag    image.Rectangle
	iconHeight  int // anything taller before the gamertag is the account icon
	// text reads what is not a rating.
	text func(r *reading, p *BuildPayload)
}

var (
	barCursor = color.RGBA{254, 254, 253, 255}
	// The player's own build.
	attributeUpgrades = &buildScreen{
		barX: []int{113, 192, 271, 349, 428, 535, 614, 692, 798, 878, 956, 1063, 1142, 1220, 1299, 1405, 1485, 1591, 1671, 1749, 1828},
		top:  192, bottom: 943,
		colours: []color.RGBA{{0, 129, 221, 255}, {30, 177, 73, 255}, {217, 103, 25, 255}, {207, 19, 49, 255}, {89, 45, 162, 255}, {213, 168, 135, 255}},
		rating:  image.Rect(-19, 907, 19, 934), ratingScale: enlarge,
		overall:  image.Rect(920, 42, 998, 85),
		gamertag: image.Rect(1575, 44, 1791, 73), iconHeight: 22,
		text: (*reading).upgradesText,
	}
	// Anybody's build, on the first page of their 2K Card.
	playerCard = &buildScreen{
		barX: []int{363, 413, 463, 512, 562, 678, 728, 778, 880, 931, 980, 1083, 1133, 1183, 1233, 1299, 1350, 1426, 1477, 1526, 1576},
		top:  383, bottom: 859,
		colours: []color.RGBA{{38, 75, 150, 255}, {4, 137, 2, 255}, {186, 121, 37, 255}, {158, 11, 15, 255}, {89, 45, 162, 255}, {240, 199, 143, 255}},
		rating:  image.Rect(-12, 832, 13, 856), ratingScale: 4.6,
		overall:  image.Rect(498, 193, 566, 237),
		gamertag: image.Rect(608, 187, 1100, 224), iconHeight: 30,
		text: (*reading).cardText,
	}
	buildScreens = []*buildScreen{attributeUpgrades, playerCard}

	bodyBox     = image.Rect(1262, 48, 1563, 75) // Attribute Upgrades
	nameBox     = image.Rect(1262, 75, 1563, 100)
	cardBodyBox = image.Rect(606, 236, 1100, 266) // 2K Card
	cardNameBox = image.Rect(1416, 158, 1734, 262)
)

// Positions on the Game Stats screen, in pixels.
var (
	rowY     = [2][6]int{{281, 321, 362, 402, 443, 489}, {594, 636, 678, 719, 760, 806}} // the last is the total
	sideY    = [2]int{233, 545}
	columnX  = []int{877, 952, 1032, 1105, 1181, 1254, 1328, 1400, 1493, 1608, 1712} // grade to free throws
	columnW  = []int{30, 32, 32, 32, 32, 32, 32, 32, 55, 52, 45}                     // half of the width
	quarterX = []int{180, 234, 288, 342}
	quarterY = [2]int{427, 593}
	scoreY   = [2]int{430, 590}
	arrowX   = 599
	tagLeft  = 612
	tagRight = 845
	gamePins = map[image.Point]color.RGBA{
		{560, 489}: {116, 116, 115, 255}, {560, 805}: {116, 116, 115, 255}, // total rows
		{560, 233}: {52, 52, 52, 255}, {560, 545}: {52, 52, 52, 255}, // table headings
		{700, 848}: {70, 70, 70, 255}, {1000, 893}: {242, 233, 73, 255}, // the bottom edge
	}
)

// look is one thing the reader saw, kept as raw output.
type look struct {
	At   string `json:"at"`
	Text string `json:"text"`
	Sure bool   `json:"sure"`
}

type reading struct {
	local
	ctx   context.Context //nolint:containedctx // lives for one Extract call
	gray  *image.Gray
	looks []look
	notes []string
}

func (l local) Extract(ctx context.Context, req Request) (Response, error) {
	res := Response{Provider: "local", Model: "glyphs", PromptVersion: "nba2k27-1080p-3"}
	if l.ocr.path != "" {
		res.Model += "+tesseract-" + l.ocr.version(ctx)
	}
	var (
		looks  []look
		builds []BuildPayload
		games  []GamePayload
	)
	for i, screenshot := range req.Images {
		at := ""
		if len(req.Images) > 1 {
			at = fmt.Sprintf("screenshot %d: ", i+1)
		}
		r, img, err := l.open(ctx, req, screenshot)
		if err != nil {
			return res, fmt.Errorf("%s%w", at, err)
		}
		if req.Kind == Build {
			builds = append(builds, r.build(img, req.AttributeKeys))
		} else {
			games = append(games, r.game(img))
		}
		for _, seen := range r.looks {
			seen.At = at + seen.At
			looks = append(looks, seen)
		}
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	if len(req.Images) == 0 {
		return res, errors.New("there is no screenshot to read")
	}
	var payload any
	if req.Kind == Build {
		payload = combineBuilds(builds)
	} else {
		payload = combineGames(games)
	}
	var err error
	if res.Raw, err = json.Marshal(looks); err != nil {
		return res, fmt.Errorf("encode raw output: %w", err)
	}
	if res.Payload, err = json.Marshal(payload); err != nil {
		return res, fmt.Errorf("encode payload: %w", err)
	}
	return res, nil
}

// open decodes one screenshot and checks that it shows the requested screen.
func (l local) open(ctx context.Context, req Request, screenshot Image) (*reading, image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(screenshot.Data))
	if err != nil {
		return nil, nil, fmt.Errorf("decode screenshot: %w", err)
	}
	if size := img.Bounds().Size(); size != image.Pt(screenW, screenH) {
		return nil, nil, fmt.Errorf("the screenshot is %d × %d pixels, and only %d × %d can be read. %s", size.X, size.Y, screenW, screenH, byHand)
	}
	if shown := recognise(img); shown != req.Kind {
		switch shown {
		case Build:
			return nil, nil, errors.New("this is a build, not a box score")
		case Game:
			return nil, nil, errors.New("this is a box score, not a build")
		}
		want := map[Kind]string{Build: "Attribute Upgrades or 2K Card", Game: "Game Stats"}[req.Kind]
		return nil, nil, fmt.Errorf("the %s screen was not recognised in this screenshot. %s", want, byHand)
	}
	if req.Kind == Build && len(req.AttributeKeys) != len(attributeUpgrades.barX) {
		return nil, nil, fmt.Errorf("this reader knows %d attributes, not %d", len(attributeUpgrades.barX), len(req.AttributeKeys))
	}

	gray := image.NewGray(image.Rect(0, 0, screenW, screenH))
	draw.Copy(gray, image.Point{}, img, img.Bounds(), draw.Src, nil)
	r := &reading{local: l, ctx: ctx, gray: gray}
	if l.ocr.path == "" {
		r.notes = append(r.notes, "Text was not read, because Tesseract is not installed. See the README.")
	}
	return r, img, nil
}

// recognise compares fixed points of the screen's frame, which the game always draws in the same colours.
func recognise(img image.Image) Kind {
	game := true
	for at, want := range gamePins {
		game = game && similar(img, at.X, at.Y, want)
	}
	if game {
		return Game
	}
	if findBuildScreen(img) != nil {
		return Build
	}
	return ""
}

// findBuildScreen returns the build screen in a screenshot, or nil.
func findBuildScreen(img image.Image) *buildScreen {
	for _, s := range buildScreens {
		bars := 0
		for i, x := range s.barX {
			if similar(img, x, s.top, s.colour(i)) || similar(img, x, s.top, barCursor) {
				bars++
			}
		}
		if bars >= len(s.barX)-2 { // something small may cover one or two
			return s
		}
	}
	return nil
}

func (s *buildScreen) colour(bar int) color.RGBA {
	for group, last := range []int{4, 7, 10, 14, 16} {
		if bar <= last {
			return s.colours[group]
		}
	}
	return s.colours[len(s.colours)-1]
}

func (s *buildScreen) ratingCell(gray *image.Gray, bar int) cell {
	return cut(gray, s.rating.Add(image.Pt(s.barX[bar], 0)), s.ratingScale)
}

func similar(img image.Image, x, y int, want color.RGBA) bool {
	got := color.RGBAModel.Convert(img.At(img.Bounds().Min.X+x, img.Bounds().Min.Y+y)).(color.RGBA)
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 16 }
	return near(got.R, want.R) && near(got.G, want.G) && near(got.B, want.B)
}

func (r *reading) build(img image.Image, keys []string) BuildPayload {
	p := BuildPayload{Attributes: map[string]Field[int]{}}
	s := findBuildScreen(img)
	for i, x := range s.barX {
		f := r.rating(keys[i], s.ratingCell(r.gray, i))
		if !similar(img, x, s.bottom, s.colour(i)) && !similar(img, x, s.bottom, barCursor) {
			f.Confidence = Low // something lies over the bottom of the bar
		}
		p.Attributes[keys[i]] = f
	}
	p.Overall = r.rating("overall", cut(r.gray, s.overall, overallScale))
	p.Gamertag = r.text("gamertag", withoutIcon(r.gray, s.gamertag, s.iconHeight))
	s.text(r, &p)
	p.Notes = r.notes
	return p
}

func (r *reading) upgradesText(p *BuildPayload) {
	p.HeightIn, p.WeightLb, p.WingspanIn = body(r.text("body", cut(r.gray, bodyBox, enlarge)))
	p.Position, p.Name = positionAndName(r.text("position and name", cut(r.gray, nameBox, enlarge)))
}

func (r *reading) cardText(p *BuildPayload) {
	p.Position, p.HeightIn, p.WeightLb = cardBody(r.text("body", cut(r.gray, cardBodyBox, enlarge)))
	p.WingspanIn.Confidence = Low
	r.notes = append(r.notes, "A 2K Card does not show the wingspan.")
	p.Name = r.lines("name", cardNameBox)
}

// lines reads text that may be broken into several lines, and joins them. The least certain line decides the confidence.
func (r *reading) lines(at string, box image.Rectangle) Field[string] {
	var words []string
	out := Field[string]{Confidence: Low}
	for i, line := range textLines(r.gray, box) {
		f := r.text(fmt.Sprintf("%s line %d", at, i+1), cut(r.gray, line, enlarge))
		if f.Value == nil {
			return Field[string]{Confidence: Low}
		}
		words = append(words, *f.Value)
		if i == 0 || f.Confidence == Low {
			out.Confidence = f.Confidence
		}
	}
	if text := strings.Join(words, " "); text != "" {
		out.Value = &text
	}
	return out
}

// textLines finds the lines of white text in a box, each with a little space around it.
func textLines(gray *image.Gray, box image.Rectangle) (out []image.Rectangle) {
	const white, smallest, space = 150, 10, 4
	start := -1
	for y := box.Min.Y; y <= box.Max.Y; y++ {
		ink := false
		for x := box.Min.X; y < box.Max.Y && x < box.Max.X; x++ {
			ink = ink || gray.GrayAt(x, y).Y > white
		}
		if ink && start < 0 {
			start = y
		} else if !ink && start >= 0 {
			if y-start >= smallest {
				out = append(out, image.Rect(box.Min.X, start-space, box.Max.X, y+space))
			}
			start = -1
		}
	}
	return out
}

// overallScale brings the larger digits of the overall rating to the size of the known ones.
const overallScale = 1.83

func (r *reading) rating(at string, c cell) Field[int] {
	text, sure := r.shapes(at, c, ratings)
	f := number(text, sure)
	if f.Value != nil && (*f.Value < 25 || *f.Value > 99) {
		f.Confidence = Low // a digit is probably hidden
	}
	return f
}

func (r *reading) game(img image.Image) GamePayload {
	p := GamePayload{Teams: make([]Team, 2)}
	for t := range p.Teams {
		team := &p.Teams[t]
		team.Side = r.side(t)
		team.Score = number(r.shapes(fmt.Sprintf("team %d score", t+1), cut(r.gray, scoreBox(t), scoreScale), quarters))
		for q := range quarterX {
			at := fmt.Sprintf("team %d quarter %d", t+1, q+1)
			team.Quarters = append(team.Quarters, number(r.shapes(at, cut(r.gray, quarterBox(t, q), quarterScale), quarters)))
		}
		for i, y := range rowY[t] {
			at := fmt.Sprintf("team %d row %d", t+1, i+1)
			row := r.row(at, y)
			if i == len(rowY[t])-1 {
				row.Gamertag.Confidence = Low
				team.Total = row
				continue
			}
			row.Gamertag = r.text(at+" gamertag", withoutIcon(r.gray, image.Rect(tagLeft, y-17, tagRight, y+16), 22))
			if v := row.Gamertag.Value; v != nil && aiLabel.MatchString(*v) {
				*v = AIPlayer
			}
			team.Players = append(team.Players, row)
		}
	}
	if you, matchup := arrows(img); you > 0 && matchup > 0 {
		p.Matchups = []Matchup{{Ours: you, Opponent: matchup}}
	}
	p.Notes = r.notes
	return p
}

// arrows returns the rows, counted from 1, that the green and the red arrow mark, or 0. They are always on different teams.
func arrows(img image.Image) (you, matchup int) {
	for t := range rowY {
		for i, y := range rowY[t][:5] {
			if similar(img, arrowX, y, color.RGBA{0, 254, 0, 255}) {
				you = i + 1
			} else if similar(img, arrowX, y, color.RGBA{254, 0, 0, 255}) {
				matchup = i + 1
			}
		}
	}
	return you, matchup
}

// Tesseract cannot tell a capital I from a small l in this font.
var aiLabel = regexp.MustCompile(`^A[Il1|] ?Player$`)

// side tells "My Team" from "Opponent" by the number of letters and the width of the whole label.
func (r *reading) side(team int) Field[string] {
	c := cut(r.gray, image.Rect(tagLeft, sideY[team]-15, tagRight, sideY[team]+15), enlarge)
	side, letters := "", c.shapes()
	for name, want := range map[string]struct{ letters, width int }{Ours: {6, 86}, Opponent: {8, 98}} {
		if len(letters) != want.letters {
			continue
		}
		last := letters[len(letters)-1]
		width := (last.x + last.w - letters[0].x) / enlarge
		if letters[0].x-margin < 8*enlarge && max(width, want.width)-min(width, want.width) <= 5 {
			side = name
		}
	}
	sure := side != "" && c.clean
	r.looks = append(r.looks, look{fmt.Sprintf("team %d side", team+1), side, sure})
	if side == "" {
		return Field[string]{Confidence: Low}
	}
	return Field[string]{&side, confidence(sure)}
}

func (r *reading) row(at string, y int) (row Row) {
	texts, sure := make([]string, len(columnX)), make([]bool, len(columnX))
	for c, x := range columnX {
		set := counts
		if c == 0 {
			set = grades
		}
		if c >= 1 && c <= 7 {
			set = single
		}
		texts[c], sure[c] = r.shapes(fmt.Sprintf("%s column %d", at, c+1), gameCell(r.gray, c, x, y), set)
	}
	row.Grade = Field[string]{Confidence: Low}
	if grade.MatchString(texts[0]) {
		row.Grade = Field[string]{&texts[0], confidence(sure[0])}
	}
	for i, f := range []*Field[int]{&row.Pts, &row.Reb, &row.Ast, &row.Stl, &row.Blk, &row.Pf, &row.Tov} {
		*f = number(texts[i+1], sure[i+1])
	}
	for i, f := range [][2]*Field[int]{{&row.Fgm, &row.Fga}, {&row.Tpm, &row.Tpa}, {&row.Ftm, &row.Fta}} {
		*f[0], *f[1] = madeOf(texts[i+8], sure[i+8])
	}
	return row
}

var grade = regexp.MustCompile(`^[A-F][+-]?$`)

func gameCell(gray *image.Gray, column, x, y int) cell {
	c := cut(gray, image.Rect(x-columnW[column], y-15, x+columnW[column], y+15), enlarge)
	c.faint = c.light && column >= firstPair
	return c
}

// firstPair is the column of field goals, the first of three made/attempted pairs.
const firstPair = 8

// The scores by quarter and the final score use the same font in two sizes. The scales bring them to one.
const quarterScale, scoreScale = 2, 0.94

func quarterBox(team, quarter int) image.Rectangle {
	x, y := quarterX[quarter], quarterY[team]
	return image.Rect(x-21, y-30, x+21, y+30)
}

func scoreBox(team int) image.Rectangle {
	return image.Rect(428-46, scoreY[team]-42, 428+46, scoreY[team]+42)
}

func (r *reading) shapes(at string, c cell, set string) (string, bool) {
	text, sure := c.read(r.glyphs[set])
	r.looks = append(r.looks, look{at, text, sure})
	return text, sure
}

// text reads words. It is never more than medium, because similar letters cannot always be told apart.
func (r *reading) text(at string, c cell) Field[string] {
	unread := Field[string]{Confidence: Low}
	if r.ocr.path == "" || r.ctx.Err() != nil {
		return unread
	}
	text, score, err := r.ocr.line(r.ctx, c)
	if err != nil {
		r.ocr.path = "" // it would fail for every other text too
		r.notes = append(r.notes, "Text was not read, because Tesseract failed: "+err.Error())
		return unread
	}
	sure := c.clean && score >= 80
	r.looks = append(r.looks, look{at, text, sure})
	if text == "" {
		return unread
	}
	if sure {
		return Field[string]{&text, Medium}
	}
	return Field[string]{&text, Low}
}

// withoutIcon cuts out a name and leaves out the round account icon before it, if there is one. The icon is the first
// unbroken piece from the left, counting faint ink, and is taller than any text.
func withoutIcon(gray *image.Gray, box image.Rectangle, iconHeight int) cell {
	const faint = 40
	whole := cut(gray, box, enlarge)
	w, h, back := whole.img.Rect.Dx(), whole.img.Rect.Dy(), int(whole.img.Pix[0])
	top, bottom := h, 0
	for x := range w {
		blank := true
		for y := range h {
			if back-int(whole.img.GrayAt(x, y).Y) > faint {
				blank, top, bottom = false, min(top, y), max(bottom, y)
			}
		}
		if !blank || bottom == 0 {
			continue
		}
		if bottom-top < iconHeight*enlarge || x > w/2 { // too wide: the shading of the row, not an icon
			break
		}
		box.Min.X += (x - margin) / enlarge
		return cut(gray, box, enlarge)
	}
	return whole
}

func confidence(sure bool) Confidence {
	if sure {
		return High
	}
	return Low
}

func number(text string, sure bool) Field[int] {
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 || len(text) > 3 {
		return Field[int]{Confidence: Low}
	}
	return Field[int]{&n, confidence(sure)}
}

// madeOf reads "7/12". More made than attempted is impossible, so neither is trusted.
func madeOf(text string, sure bool) (made, attempted Field[int]) {
	a, b, ok := strings.Cut(text, "/")
	if !ok {
		return Field[int]{Confidence: Low}, Field[int]{Confidence: Low}
	}
	made, attempted = number(a, sure), number(b, sure)
	if made.Value == nil || attempted.Value == nil || *made.Value > *attempted.Value {
		made.Confidence, attempted.Confidence = Low, Low
	}
	return made, attempted
}

var (
	bodyLine = regexp.MustCompile(`HT\W*(\d)\D{1,3}(\d{1,2})\D.*WT\W*(\d{2,3})\s*[l1I|]bs.*WS\W*(\d)\D{1,3}(\d{1,2})(?:\D|$)`)
	cardLine = regexp.MustCompile(`^(\w+ \w+|\w+)\W+(\d)\D{1,3}(\d{1,2})\D.*?(\d{2,3})\s*[l1I|]bs`)
	roleLine = regexp.MustCompile(`^(PG|SG|SF|PF|C)\b\W+(\w.*)$`)
)

// body reads a line such as: HT: 6'9" | WT: 235 lbs | WS: 7'0"
func body(line Field[string]) (height, weight, wingspan Field[int]) {
	unread := Field[int]{Confidence: Low}
	if line.Value == nil {
		return unread, unread, unread
	}
	m := bodyLine.FindStringSubmatch(*line.Value)
	if m == nil {
		return unread, unread, unread
	}
	lb, _ := strconv.Atoi(m[3]) // the pattern allows digits only
	return inches(m[1], m[2], line.Confidence), Field[int]{&lb, line.Confidence}, inches(m[4], m[5], line.Confidence)
}

func inches(feet, rest string, c Confidence) Field[int] {
	f, _ := strconv.Atoi(feet) // both are digits
	i, _ := strconv.Atoi(rest)
	if i > 11 {
		return Field[int]{Confidence: Low}
	}
	n := f*12 + i
	return Field[int]{&n, c}
}

var positionNames = map[string]string{
	"Point Guard": "PG", "Shooting Guard": "SG", "Small Forward": "SF", "Power Forward": "PF", "Center": "C",
}

// cardBody reads a line such as: Point Guard / 6'2" / 165 lbs
func cardBody(line Field[string]) (position Field[string], height, weight Field[int]) {
	position, height, weight = Field[string]{Confidence: Low}, Field[int]{Confidence: Low}, Field[int]{Confidence: Low}
	if line.Value == nil {
		return position, height, weight
	}
	m := cardLine.FindStringSubmatch(*line.Value)
	if m == nil {
		return position, height, weight
	}
	if short, ok := positionNames[m[1]]; ok {
		position = Field[string]{&short, line.Confidence}
	}
	lb, _ := strconv.Atoi(m[4]) // digits
	return position, inches(m[2], m[3], line.Confidence), Field[int]{&lb, line.Confidence}
}

// positionAndName reads a line such as: SF | The Specialist
func positionAndName(line Field[string]) (position, name Field[string]) {
	unread := Field[string]{Confidence: Low}
	if line.Value == nil {
		return unread, unread
	}
	m := roleLine.FindStringSubmatch(*line.Value)
	if m == nil {
		return unread, unread
	}
	return Field[string]{&m[1], line.Confidence}, Field[string]{&m[2], line.Confidence}
}
