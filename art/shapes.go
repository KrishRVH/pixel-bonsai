package art

import (
	"image"
	"math"
)

// NoJitter is the Jitter of a shape shaded with no broken edges between its tones, since a Jitter left at zero takes
// the kit's default.
const NoJitter = -1

// jitterOr returns a shape's jitter: none for [NoJitter], def when left at zero, and v otherwise.
func jitterOr(v, def float64) float64 {
	if v < 0 {
		return 0
	}
	return orDefault(v, def)
}

// orDefault returns v, or def when v is zero: a shape option left out takes the kit's default.
func orDefault(v, def float64) float64 {
	if v == 0 {
		return def
	}
	return v
}

// Cluster returns smooth fixed noise in [0, 1) at pixel (i, j), in the clusters of a few pixels that a drawn edge
// breaks into, whatever the scale.
func Cluster(i, j, salt int) float64 {
	const size = 2.3 // pixels across
	return Grain(float64(i)/size, float64(j)/size, salt)
}

// Level returns the level of tones for a shade at pixel (i, j), moved by up to jitter/2 of the whole run of tones
// either way, so the edge between two tones breaks into clusters as a drawn one does.
func Level(tones Tones, shade, jitter float64, i, j, salt int) float64 {
	n := 0.75*Cluster(i, j, salt) + 0.25*Noise(i, j, salt)
	return tones.Level(shade + (n-0.5)*jitter)
}

// A StrokeCell is one pixel of a stroke: U, how far along the stroke it lies in units, and F, that as a share of the
// stroke's length; Across, where it lies from -1 at one edge to 1 at the other; Half, half the stroke's width there in
// units; and its shade.
type StrokeCell struct {
	I, J                      int
	U, F, Across, Half, Shade float64
}

type segment struct{ ax, ay, dx, dy, n, u0 float64 }

// Trace measures a stroke along a path without painting it, width giving its width in units at each share of its
// length. A stroke is at least a pixel wide, and each pixel appears once, measured from its nearest segment.
func (c *Canvas) Trace(path Path, width func(f float64) float64) []StrokeCell {
	segs, total := segments(path)
	width, widest := tabled(width)
	floor := 0.6 / c.scale
	reach := 1.05 * max(floor, widest/2)
	x0, y0, x1, y1 := bounds(path)
	i0, j0, i1, j1 := c.window(x0-reach, y0-reach, x1+reach, y1+reach)
	if i1 <= i0 || j1 <= j0 {
		return nil
	}
	span := i1 - i0
	near := nearest{index: make([]int32, span*(j1-j0))}
	for _, s := range segs {
		a0, b0, a1, b1 := c.window(min(s.ax, s.ax+s.dx)-reach, min(s.ay, s.ay+s.dy)-reach, max(s.ax, s.ax+s.dx)+reach, max(s.ay, s.ay+s.dy)+reach)
		for j := b0; j < b1; j++ {
			for i := a0; i < a1; i++ {
				if cell, d, ok := s.measure(c, i, j, total, floor, width); ok {
					near.offer((j-j0)*span+i-i0, cell, d)
				}
			}
		}
	}
	return near.cells
}

// tabled returns a width read from a table of 64 even steps, since a trace asks for it many times a pixel, and the
// widest it gets.
func tabled(width func(f float64) float64) (read func(f float64) float64, widest float64) {
	const steps = 64
	var table [steps + 2]float64
	for k := range table {
		table[k] = width(min(1, float64(k)/steps))
		widest = max(widest, table[k])
	}
	return func(f float64) float64 {
		k := int(f * steps)
		return table[k] + (table[k+1]-table[k])*(f*steps-float64(k))
	}, widest
}

// nearest collects a stroke's cells, each pixel's from the segment it lies nearest.
type nearest struct {
	index []int32 // each pixel's place in cells, from 1
	cells []StrokeCell
	dist  []float64
}

// offer keeps a cell for the pixel at an index if it is the pixel's first or its nearest yet.
func (n *nearest) offer(pixel int, cell StrokeCell, d float64) {
	at := &n.index[pixel]
	if *at == 0 {
		n.cells, n.dist = append(n.cells, cell), append(n.dist, d)
		*at = int32(len(n.cells)) //nolint:gosec // A canvas has far fewer pixels than an int32 counts.
	} else if d < n.dist[*at-1] {
		n.cells[*at-1], n.dist[*at-1] = cell, d
	}
}

// measure places pixel (i, j) against the segment and returns how far off its line it lies, squared, in half widths,
// and whether that is within the stroke.
func (s segment) measure(c *Canvas, i, j int, total, floor float64, width func(f float64) float64) (cell StrokeCell, d float64, ok bool) {
	x, y := c.Center(i, j)
	t := Clamp(((x-s.ax)*s.dx + (y-s.ay)*s.dy) / (s.n * s.n))
	f := (s.u0 + t*s.n) / total
	half := max(width(f)/2, floor)
	ox, oy := (x-s.ax-t*s.dx)/half, (y-s.ay-t*s.dy)/half
	if d = ox*ox + oy*oy; d > 1 {
		return cell, d, false
	}
	return StrokeCell{i, j, s.u0 + t*s.n, f, (ox*-s.dy + oy*s.dx) / s.n, half, Lit(ox, oy)}, d, true
}

// segments returns a path's segments, each with its length and its start's distance along the path, and the path's
// length. A path with no length becomes a tiny horizontal segment, so it still marks its pixel.
func segments(path Path) ([]segment, float64) {
	var segs []segment
	total := 0.0
	for k := 1; k < len(path); k++ {
		a, b := path[k-1], path[k]
		if n := math.Hypot(b.X-a.X, b.Y-a.Y); n > 0 {
			segs = append(segs, segment{a.X, a.Y, b.X - a.X, b.Y - a.Y, n, total})
			total += n
		}
	}
	if len(segs) == 0 {
		a := path[0]
		return []segment{{a.X, a.Y, 1e-6, 0, 1e-6, 0}}, 1e-6
	}
	return segs, total
}

// Taper returns a width that runs evenly from w0 at a stroke's start to w1 at its end.
func Taper(w0, w1 float64) func(f float64) float64 {
	return func(f float64) float64 { return w0 + (w1-w0)*f }
}

// A Stroke is a line with body along a path: a trunk, a branch, a twig, or a root, round and lit from the upper left.
type Stroke struct {
	Path   Path
	Width  func(f float64) float64 // width in units at each share of the length; [Taper] for an even one
	Tones  Tones
	Jitter float64 // clusters between tones; 0 takes 0.12, NoJitter none
	Salt   int
	Bark   func(cell StrokeCell) float64 // when set, tones added to each pixel's level: plates, cracks, sheen
}

// Stroke paints a stroke.
func (c *Canvas) Stroke(s Stroke) {
	jitter := jitterOr(s.Jitter, 0.12)
	for _, cell := range c.Trace(s.Path, s.Width) {
		level := Level(s.Tones, cell.Shade, jitter, cell.I, cell.J, s.Salt)
		if s.Bark != nil {
			level += s.Bark(cell)
		}
		c.Put(cell.I, cell.J, s.Tones, max(0, level))
	}
}

// A Coil is wire wound round a stroke: a diagonal stripe every Pitch units along it.
type Coil struct {
	Path  Path
	Width func(f float64) float64 // the width of the stroke it winds round
	Tones Tones
	Pitch float64 // units between turns
	Twist float64 // how far a turn slants across the stroke
	Duty  float64 // the share of each turn the wire covers
}

// Coil paints wire, with its shadow on the bark after each turn.
func (c *Canvas) Coil(w Coil) {
	for _, cell := range c.Trace(w.Path, w.Width) {
		turn := cell.U/w.Pitch + w.Twist*cell.Across
		switch turn -= math.Floor(turn); {
		case turn < w.Duty:
			c.Put(cell.I, cell.J, w.Tones, w.Tones.Level(cell.Shade))
		case turn < w.Duty+0.2:
			c.Dim(cell.I, cell.J, 1)
		}
	}
}

// A Blob is a filled ellipse, shaded as a ball with clusters between its tones: moss, stones, a far tree.
type Blob struct {
	X, Y, RX, RY float64
	Tones        Tones
	Lump         float64                           // 0 to about 0.4 makes the outline uneven
	Salt         int                               // varies the clusters and the lumps
	Where        func(x, y float64) bool           // when set, clips the blob to the points in units where it reports true
	Skin         func(x, y, shade float64) float64 // when set, tones added to each pixel's level: facets, veins, cracks
}

// Blob paints a blob.
func (c *Canvas) Blob(b Blob) {
	p, q := Noise(b.Salt, 3, 0)*2*math.Pi, Noise(b.Salt, 4, 0)*2*math.Pi
	reach := 1 + b.Lump
	for _, s := range c.Scan(b.X-b.RX*reach, b.Y-b.RY*reach, b.X+b.RX*reach, b.Y+b.RY*reach) {
		nx, ny := (s.X-b.X)/b.RX, (s.Y-b.Y)/b.RY
		edge := 1.0
		if b.Lump != 0 {
			a := math.Atan2(ny, nx)
			edge += b.Lump * (0.6*math.Sin(3*a+p) + 0.4*math.Sin(5*a+q))
		}
		if nx*nx+ny*ny > edge*edge || (b.Where != nil && !b.Where(s.X, s.Y)) {
			continue
		}
		shade := Lit(nx/edge, ny/edge)
		level := Level(b.Tones, shade, 0.2, s.I, s.J, b.Salt)
		if b.Skin != nil {
			level += b.Skin(s.X, s.Y, shade)
		}
		c.Put(s.I, s.J, b.Tones, max(0, level))
	}
}

// A Turned shape is one made on a wheel: a pot, a bowl, a lantern, round from side to side and any outline from top
// to bottom.
type Turned struct {
	X, Y0, Y1 float64
	Half      func(v float64) float64 // half the width in units at each share of the height, from 0 at the top
	Tones     Tones
	Jitter    float64                           // clusters between tones; 0 takes 0.08, NoJitter none
	Glaze     func(u, v, shade float64) float64 // when set, tones added at u across, -1 to 1, and v down, 0 to 1
}

// Turned paints a turned shape.
func (c *Canvas) Turned(t Turned) {
	jitter := jitterOr(t.Jitter, 0.08)
	widest := 0.0
	for k := range 17 {
		widest = max(widest, t.Half(float64(k)/16))
	}
	for _, s := range c.Scan(t.X-widest*1.05, t.Y0, t.X+widest*1.05, t.Y1) {
		v := (s.Y - t.Y0) / (t.Y1 - t.Y0)
		if v < 0 || v >= 1 {
			continue
		}
		u := (s.X - t.X) / t.Half(v)
		if u <= -1 || u >= 1 {
			continue
		}
		shade := Lit(u*0.96, 0.25*(2*v-1))
		level := Level(t.Tones, shade, jitter, s.I, s.J, 0)
		if t.Glaze != nil {
			level += t.Glaze(u, v, shade)
		}
		c.Put(s.I, s.J, t.Tones, max(0, level))
	}
}

// A Block is a flat-sided box lit toward its upper left: a stand, a board, a tray, a label.
type Block struct {
	X0, Y0, X1, Y1 float64
	Tones          Tones
	Taper          float64                           // narrows the foot by this many units on each side
	Rounding       float64                           // rounds the corners, from 0 for a box to 1 for an ellipse
	Face           func(x, y, shade float64) float64 // when set, tones added to each pixel's level: wood, bevels, wear
}

// Block paints a block.
func (c *Canvas) Block(b Block) {
	for _, s := range c.Scan(b.X0, b.Y0, b.X1, b.Y1) {
		if s.Y < b.Y0 || s.Y >= b.Y1 {
			continue
		}
		inset := b.Taper * (s.Y - b.Y0) / (b.Y1 - b.Y0)
		left, right := b.X0+inset, b.X1-inset
		if s.X < left || s.X >= right {
			continue
		}
		nx, ny := 2*(s.X-left)/(right-left)-1, 2*(s.Y-b.Y0)/(b.Y1-b.Y0)-1
		if b.Rounding != 0 && superellipse(nx, ny, 2+8*(1-b.Rounding)) > 1 {
			continue
		}
		shade := slant(nx, ny)
		level := b.Tones.Level(shade)
		if b.Face != nil {
			level += b.Face(s.X, s.Y, shade)
		}
		c.Put(s.I, s.J, b.Tones, max(0, level))
	}
}

func superellipse(nx, ny, e float64) float64 {
	return math.Pow(math.Abs(nx), e) + math.Pow(math.Abs(ny), e)
}

// A Polygon is a filled shape through points in units, lit toward its upper left across its extent: a jin, a roof, a
// leaf.
type Polygon struct {
	Points []Point
	Tones  Tones
	Jitter float64 // clusters between tones; 0 takes 0.12, NoJitter none
}

// Polygon paints a polygon.
func (c *Canvas) Polygon(p Polygon) {
	jitter := jitterOr(p.Jitter, 0.12)
	x0, y0, x1, y1 := bounds(p.Points)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hw, hh := orDefault((x1-x0)/2, 1), orDefault((y1-y0)/2, 1)
	for _, s := range c.Scan(x0, y0, x1, y1) {
		if !insidePolygon(p.Points, s.X, s.Y) {
			continue
		}
		shade := slant((s.X-cx)/hw, (s.Y-cy)/hh)
		c.Put(s.I, s.J, p.Tones, max(0, Level(p.Tones, shade, jitter, s.I, s.J, 0)))
	}
}

func bounds(points []Point) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = points[0].X, points[0].Y, points[0].X, points[0].Y
	for _, p := range points[1:] {
		x0, y0, x1, y1 = min(x0, p.X), min(y0, p.Y), max(x1, p.X), max(y1, p.Y)
	}
	return x0, y0, x1, y1
}

// insidePolygon reports whether (x, y) is inside the polygon, by the even-odd rule.
func insidePolygon(points []Point, x, y float64) bool {
	inside := false
	for k := range points {
		a, b := points[k], points[(k+1)%len(points)]
		if (a.Y > y) != (b.Y > y) && x < a.X+(y-a.Y)*(b.X-a.X)/(b.Y-a.Y) {
			inside = !inside
		}
	}
	return inside
}

// Line returns the pixels of a one-pixel line between two points in units, in order from the first: a needle, a crack,
// a blade of grass, for the caller to paint.
func (c *Canvas) Line(x0, y0, x1, y1 float64) []image.Point {
	i0, j0 := c.Cell(x0, y0)
	i1, j1 := c.Cell(x1, y1)
	steps := max(abs(i1-i0), abs(j1-j0), 1)
	out := make([]image.Point, 0, steps+1)
	for k := 0; k <= steps; k++ {
		t := float64(k) / float64(steps)
		p := image.Point{
			X: int(math.RoundToEven(float64(i0) + float64(i1-i0)*t)),
			Y: int(math.RoundToEven(float64(j0) + float64(j1-j0)*t)),
		}
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Shadow darkens the pixels already painted under an ellipse in units by a number of tones, fading out over its outer
// third in clusters: what a pad casts on the trunk behind it, or a pot on its stand.
func (c *Canvas) Shadow(x, y, rx, ry, tones float64, salt int) {
	i0, j0, i1, j1 := c.window(x-rx, y-ry, x+rx, y+ry)
	for j := j0; j < j1; j++ {
		for i := i0; i < i1; i++ {
			px, py := c.Center(i, j)
			r := math.Hypot((px-x)/rx, (py-y)/ry)
			if r < 0.67+0.33*Cluster(i, j, salt) {
				c.Dim(i, j, tones)
			}
		}
	}
}

// Cast darkens the unpainted pixels under an ellipse in units: the shadow a pot or a stand casts on whatever the tree
// stands on, which shows only in a scene.
func (c *Canvas) Cast(x, y, rx, ry float64) {
	i0, j0, i1, j1 := c.window(x-rx, y-ry, x+rx, y+ry)
	for j := j0; j < j1; j++ {
		for i := i0; i < i1; i++ {
			px, py := c.Center(i, j)
			r := math.Hypot((px-x)/rx, (py-y)/ry)
			if r < 1 && !c.Has(i, j) {
				c.Glaze(i, j, 0x140c26, 0.6*math.Ceil(3*(1-r)+0.7*(Checker(i, j)-0.5))/3)
			}
		}
	}
}

// Glow lays light of a color over an ellipse in units, strongest at its center, in bands with broken edges.
func (c *Canvas) Glow(x, y, rx, ry float64, col Color, strength float64) {
	const bands = 5
	i0, j0, i1, j1 := c.window(x-rx, y-ry, x+rx, y+ry)
	for j := j0; j < j1; j++ {
		for i := i0; i < i1; i++ {
			px, py := c.Center(i, j)
			r := math.Hypot((px-x)/rx, (py-y)/ry)
			band := math.Ceil((1-r)*bands + 0.6*(Checker(i, j)-0.5))
			if r < 1 && band > 0 {
				c.Glaze(i, j, col, strength*min(1, band/bands))
			}
		}
	}
}

// Checker returns the threshold of pixel (i, j) in an ordered dither, a 4 by 4 Bayer matrix: from 0 up to 1. Skies and
// glows blend their bands with it.
func Checker(i, j int) float64 {
	matrix := [16]float64{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}
	return (matrix[(j&3)*4+(i&3)] + 0.5) / 16
}
