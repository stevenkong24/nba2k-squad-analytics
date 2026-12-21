package vision

import (
	_ "embed" // for glyphs.json
	"encoding/json"
	"image"
	"math"
	"slices"
	"strings"

	"golang.org/x/image/draw"
)

// The game draws a character the same way every time, so a shape is read by finding the most similar known example.
const (
	glyphW, glyphH = 16, 24
	enlarge        = 3   // cells are enlarged before they are split into shapes
	margin         = 30  // empty pixels around an enlarged cell
	inkLevel       = 145 // how far from the background a pixel must be to count as ink
	// faintInk still joins a shape that has ink, where a cell asks for it. On the cursor's yellow row the slash of
	// "7/12" is one thin, pale pixel wide, and without this it breaks into dust.
	faintInk      = 80
	smallestShape = 60 // in pixels; anything smaller is dust
	sameShape     = 4  // an example this close to another adds nothing
)

// example is a known shape. Its label is two characters when they touch, such as "2/".
type example struct {
	Label  string `json:"label"`
	Width  int    `json:"w"`
	Height int    `json:"h"`
	Pixels []byte `json:"px"`
}

// The character sets. They are separate, because B in a grade looks like 8 in a count.
const (
	counts   = "counts"
	grades   = "grades"
	ratings  = "ratings"
	quarters = "quarters" // also the final score
)

type alphabet map[string][]example

// single is counts without "/", for the columns that hold one number.
const single = "single"

// Cut from real screenshots by TestRealScreenshots. It holds single characters only, never a name.
//
//go:embed glyphs.json
var glyphFile []byte

// shape is one connected piece of ink in an enlarged cell.
type shape struct {
	x, w, h int
	px      []byte
}

// cell is a small part of a screenshot, prepared for reading: dark ink on a light background, with full contrast.
type cell struct {
	img *image.Gray
	// clean is false when something crosses the edge, so the value may be covered or cut off.
	clean bool
	light bool // the background was lighter than the ink, like the cursor's yellow row
	faint bool // grow shapes through faint ink
}

func cut(src *image.Gray, r image.Rectangle, scale float64) cell {
	w, h := r.Dx(), r.Dy()
	small := image.NewGray(image.Rect(0, 0, w, h))
	draw.Copy(small, image.Point{}, src, r, draw.Src, nil)
	sorted := slices.Sorted(slices.Values(small.Pix))
	lowest, highest, median := sorted[0], sorted[len(sorted)-1], sorted[len(sorted)/2]

	clean := true
	for y := range h {
		for x := range w {
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				clean = clean && math.Abs(float64(small.GrayAt(x, y).Y)-float64(median)) < 40
			}
		}
	}
	span := max(1, float64(highest)-float64(lowest))
	for i, v := range small.Pix {
		light := (float64(v) - float64(lowest)) * 255 / span
		if median < 128 {
			light = 255 - light
		}
		small.Pix[i] = byte(light)
	}

	bw, bh := int(float64(w)*scale), int(float64(h)*scale)
	big := image.NewGray(image.Rect(0, 0, bw+2*margin, bh+2*margin))
	inner := image.Rect(margin, margin, margin+bw, margin+bh)
	draw.CatmullRom.Scale(big, inner, small, small.Bounds(), draw.Src, nil)
	back := big.GrayAt(margin+1, margin+1)
	for y := range big.Rect.Dy() {
		for x := range big.Rect.Dx() {
			if !(image.Point{X: x, Y: y}).In(inner) {
				big.SetGray(x, y, back)
			}
		}
	}
	return cell{img: big, clean: clean, light: median >= 128}
}

// shapes splits a cell into its connected pieces of ink, from left to right.
func (c cell) shapes() []shape {
	w, h := c.img.Rect.Dx(), c.img.Rect.Dy()
	back := int(c.img.Pix[0])
	ink := func(i int) int { return max(back-int(c.img.Pix[i]), int(c.img.Pix[i])-back) }
	grow := inkLevel
	if c.faint {
		grow = faintInk
	}
	seen := make([]bool, w*h)
	var out []shape
	for start := range c.img.Pix {
		if seen[start] || ink(start) <= inkLevel {
			continue
		}
		seen[start] = true
		todo, size := []int{start}, 0
		box := image.Rectangle{}
		piece := image.NewGray(c.img.Rect)
		for len(todo) > 0 {
			i := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			x, y := i%w, i/w
			size++
			box = box.Union(image.Rect(x, y, x+1, y+1))
			piece.Pix[i] = byte(ink(i))
			for ny := max(0, y-1); ny <= min(h-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(w-1, x+1); nx++ {
					if n := ny*w + nx; !seen[n] && ink(n) > grow {
						seen[n] = true
						todo = append(todo, n)
					}
				}
			}
		}
		if size < smallestShape {
			continue
		}
		g := image.NewGray(image.Rect(0, 0, glyphW, glyphH))
		draw.CatmullRom.Scale(g, g.Rect, piece, box, draw.Src, nil)
		strongest := max(1, int(slices.Max(g.Pix)))
		for i, v := range g.Pix {
			g.Pix[i] = byte(int(v) * 255 / strongest)
		}
		out = append(out, shape{box.Min.X, box.Dx(), box.Dy(), g.Pix})
	}
	slices.SortFunc(out, func(a, b shape) int { return a.x - b.x })
	return out
}

// distance is small for shapes that look alike and have about the same size.
func distance(w, h int, px []byte, e example) float64 {
	dw, dh := float64(w-e.Width)/6, float64(h-e.Height)/6
	d := dw*dw + dh*dh
	for i, v := range px {
		p := (float64(v) - float64(e.Pixels[i])) / 255
		d += p * p
	}
	return d
}

// read returns the characters in a cell, and whether every one of them clearly beats the runner-up.
func (c cell) read(known []example) (text string, sure bool) {
	var b strings.Builder
	sure = c.clean
	for _, s := range c.shapes() {
		label, best, second := "", math.Inf(1), math.Inf(1)
		for _, e := range known {
			switch d := distance(s.w, s.h, s.px, e); {
			case e.Label == label:
				best = min(best, d)
			case d < best:
				label, best, second = e.Label, d, best
			default:
				second = min(second, d)
			}
		}
		b.WriteString(label)
		sure = sure && best < 25 && second > 1.5*best+3
	}
	return b.String(), sure && b.Len() > 0
}

// learn adds the shapes of a cell whose text is known, unless it cannot be split or an equal example exists.
func (a alphabet) learn(set string, c cell, text string) {
	found := c.shapes()
	labels := strings.Split(text, "")
	if len(found) == len(labels)-1 && strings.Contains(text, "/") {
		widest := 0
		for i, s := range found {
			if s.w > found[widest].w {
				widest = i
			}
		}
		labels = slices.Replace(labels, widest, widest+2, labels[widest]+labels[widest+1])
	}
	if !c.clean || len(found) != len(labels) {
		return
	}
	for i, s := range found {
		if !slices.ContainsFunc(a[set], func(e example) bool {
			return e.Label == labels[i] && distance(s.w, s.h, s.px, e) < sameShape
		}) {
			a[set] = append(a[set], example{labels[i], s.w, s.h, s.px})
		}
	}
}

func knownGlyphs() (a alphabet, err error) {
	err = json.Unmarshal(glyphFile, &a)
	a.addSingle()
	return a, err
}

func (a alphabet) addSingle() {
	for _, e := range a[counts] {
		if !strings.Contains(e.Label, "/") {
			a[single] = append(a[single], e)
		}
	}
}
