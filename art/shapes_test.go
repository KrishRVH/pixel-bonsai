package art_test

import (
	"image"
	"math"
	"testing"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// tones hold their own place in their run: tones[k] is 0x100000 times k+1.
var tones = art.Tones{0x100000, 0x200000, 0x300000, 0x400000, 0x500000}

// tone returns how far up the tones the pixel that holds (x, y) in units stands, from 1, or 0 when it is not set.
func tone(c *art.Canvas, x, y float64) int {
	col, _ := c.Get(c.Cell(x, y))
	return int(col >> 20)
}

// rows counts the set pixels in each row of a canvas.
func rows(c *art.Canvas) map[int]int {
	out := map[int]int{}
	for _, p := range c.Frame().Pixels() {
		out[p.Y]++
	}
	return out
}

func TestAStrokeTapersAndIsLitOnItsUpperLeftEdge(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(2)
	c.Stroke(art.Stroke{Path: art.Path{{X: 24, Y: -10}, {X: 24, Y: 40}}, Width: art.Taper(8, 2), Tones: tones, Jitter: art.NoJitter})
	if n := rows(c); n[4] <= n[54] {
		t.Errorf("width near the start %d is not wider than near the end %d", n[4], n[54])
	}
	if left, right := tone(c, 21.8, 10), tone(c, 26.2, 10); left <= right || right == 0 {
		t.Errorf("left edge tone %d is not brighter than right %d", left, right)
	}
}

func TestATraceMeasuresEachPixelOnceFromItsNearestSegment(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(2)
	seen := map[image.Point]bool{}
	for _, cell := range c.Trace(art.Path{{X: 5, Y: 15}, {X: 20, Y: 15}, {X: 20, Y: 25}}, art.Taper(4, 4)) {
		p := image.Point{X: cell.I, Y: cell.J}
		if seen[p] {
			t.Fatalf("pixel %v appears twice", p)
		}
		seen[p] = true
		if x, _ := c.Center(cell.I, cell.J); x > 5 && x < 17 && math.Abs(cell.U-(x-5)) > 1e-9 {
			t.Fatalf("pixel %v is %v units along, want %v", p, cell.U, x-5)
		}
		if math.Abs(cell.F-cell.U/25) > 1e-9 || cell.Across < -1 || cell.Across > 1 || cell.Half != 2 {
			t.Fatalf("cell %+v does not fit a stroke 25 units long and 4 wide", cell)
		}
	}
	if len(seen) < 380 {
		t.Errorf("the stroke has %d pixels, want about 400", len(seen))
	}
}

func TestAThinStrokeIsUnbrokenAtAnyAngle(t *testing.T) {
	t.Parallel()
	for angle := 0.0; angle < math.Pi; angle += math.Pi / 12 {
		c := art.NewCanvas(1)
		dx, dy := math.Cos(angle)*15, math.Sin(angle)*15
		c.Stroke(art.Stroke{Path: art.Path{{X: 24 - dx, Y: 15 - dy}, {X: 24 + dx, Y: 15 + dy}}, Width: art.Taper(0.1, 0.1), Tones: tones})
		if !connected(c) {
			t.Errorf("a hairline at %.0f° breaks apart", angle*180/math.Pi)
		}
	}
}

// connected reports whether a canvas's set pixels touch each other, diagonals included, as one piece.
func connected(c *art.Canvas) bool {
	cells := c.Frame().Pixels()
	if len(cells) == 0 {
		return false
	}
	first := image.Point{X: cells[0].X, Y: cells[0].Y}
	seen := map[image.Point]bool{first: true}
	queue := []image.Point{first}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				q := image.Point{X: p.X + dx, Y: p.Y + dy}
				if !seen[q] && c.Has(q.X, q.Y) {
					seen[q] = true
					queue = append(queue, q)
				}
			}
		}
	}
	return len(seen) == len(cells)
}

func TestABlobFillsItsEllipseLitFromTheUpperLeft(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(1)
	c.Blob(art.Blob{X: 24, Y: 15, RX: 10, RY: 5, Tones: tones})
	px := c.Frame().Pixels()
	if n := float64(len(px)); math.Abs(n-math.Pi*50) > 15 {
		t.Errorf("filled %v pixels, want about %.0f", n, math.Pi*50)
	}
	if ul, lr := tone(c, 18, 12.5), tone(c, 30, 17.5); ul <= lr {
		t.Errorf("upper left tone %d is not lit more than lower right %d", ul, lr)
	}
	for _, p := range px {
		x, y := c.Center(p.X, p.Y)
		if ((x-24)/10)*((x-24)/10)+((y-15)/5)*((y-15)/5) > 1 {
			t.Fatalf("pixel (%d, %d) is outside the ellipse", p.X, p.Y)
		}
	}
}

func TestABlobCanBeLumpyAndClipped(t *testing.T) {
	t.Parallel()
	draw := func(b art.Blob) *art.Canvas {
		b.X, b.Y, b.RX, b.RY, b.Tones = 24, 15, 10, 6, tones
		c := art.NewCanvas(1)
		c.Blob(b)
		return c
	}
	plain, lumpy, moved := draw(art.Blob{}), draw(art.Blob{Lump: 0.3}), 0
	for j := range art.H {
		for i := range art.W {
			if plain.Has(i, j) != lumpy.Has(i, j) {
				moved++
			}
		}
	}
	if moved < 10 {
		t.Errorf("lump moves the outline by %d pixels", moved)
	}
	for _, p := range draw(art.Blob{Where: func(x, _ float64) bool { return x < 24 }}).Frame().Pixels() {
		if p.X >= 24 {
			t.Fatalf("clipped blob has pixel (%d, %d) right of the clip", p.X, p.Y)
		}
	}
}

func TestABlockAPolygonAndALineStayInTheirShapes(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(1)
	c.Block(art.Block{X0: 10, Y0: 10, X1: 20, Y1: 14, Tones: tones, Taper: 2})
	for _, p := range c.Frame().Pixels() {
		x, y := c.Center(p.X, p.Y)
		inset := 2 * (y - 10) / 4
		if x < 10+inset || x >= 20-inset || y < 10 || y >= 14 {
			t.Fatalf("block pixel (%d, %d) is outside its tapered box", p.X, p.Y)
		}
	}
	rounded := art.NewCanvas(1)
	rounded.Block(art.Block{X0: 10, Y0: 10, X1: 20, Y1: 14, Tones: tones, Rounding: 1})
	if rounded.Has(10, 10) || !rounded.Has(15, 12) {
		t.Error("a rounded block keeps its corner, or loses its middle")
	}
	c.Polygon(art.Polygon{Points: []art.Point{{X: 30, Y: 5}, {X: 40, Y: 5}, {X: 30, Y: 15}}, Tones: tones})
	if !c.Has(31, 6) || c.Has(39, 14) {
		t.Error("the polygon does not fill its triangle alone")
	}
	line := c.Line(0, 0, 10, 5)
	if len(line) != 11 || line[0] != (image.Point{}) || line[10] != (image.Point{X: 10, Y: 5}) {
		t.Errorf("the line runs %v, want 11 pixels from (0, 0) to (10, 5)", line)
	}
}

func TestATurnedShapeFollowsItsOutline(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(2)
	c.Turned(art.Turned{X: 24, Y0: 10, Y1: 20, Half: func(v float64) float64 { return 10 - 6*v }, Tones: tones})
	if n := rows(c); n[20] <= n[38] || n[38] == 0 || n[19] != 0 || n[40] != 0 {
		t.Errorf("rows are %d wide at the rim and %d at the foot, with %d and %d outside: want a bowl", n[20], n[38], n[19], n[40])
	}
}

func TestWireWindsRoundAStrokeInStripes(t *testing.T) {
	t.Parallel()
	path, width := art.Path{{X: 24, Y: 3}, {X: 24, Y: 27}}, art.Taper(5, 5)
	c := art.NewCanvas(2)
	c.Coil(art.Coil{Path: path, Width: width, Tones: tones, Pitch: 3, Twist: 0.35, Duty: 0.45})
	wound, all := c.Frame().Len(), len(c.Trace(path, width))
	if wound < all/5 || wound > all*7/10 {
		t.Errorf("wire covers %d of %d pixels: stripes with gaps, not a solid wrap", wound, all)
	}
}
