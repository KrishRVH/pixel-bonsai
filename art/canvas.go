package art

import (
	"maps"
	"math"
	"slices"
)

// painted marks a set pixel in a frame, above the 24 bits of its color.
const painted = 1 << 24

// levelUnit is how finely a pixel keeps its level: in 1/levelUnit of a tone.
const levelUnit = 64

// glazeSteps is how finely a pixel keeps its glaze: few enough steps that a glow falls off in bands, as drawn ones do.
const glazeSteps = 16

// shines marks a dot that gives its own light, above its glaze.
const shines = 1 << 31

// A dot is one pixel of a canvas: which of the canvas's tones it draws from, counting from 1 so that 0 is unset, its
// level among them, and the glaze over it, the glaze's strength above the 24 bits of its color.
type dot struct {
	tones uint16
	level int16
	glaze uint32
}

// A Canvas is a drawing in progress at a scale. Shapes take units and paint pixels; a pixel outside the canvas is
// never set. Later drawing paints over earlier. Pixel (0, 0) is the top left of the tree's canvas, and a scene's
// canvas has pixels left of it and above it too.
type Canvas struct {
	scale  float64
	w, h   int
	ox, oy int // where pixel (0, 0) lies on the canvas
	px     []dot
	tones  []Tones
	plain  map[Color]Tones
	moment Moment
}

// NewCanvas returns an empty canvas for a tree alone, of [Size](scale).
func NewCanvas(scale float64) *Canvas {
	w, h := Size(scale)
	return NewScene(w, h, 0, 0, scale)
}

// NewScene returns an empty canvas w by h pixels with the tree's canvas at pixel (ox, oy) of it.
func NewScene(w, h, ox, oy int, scale float64) *Canvas {
	return &Canvas{scale: scale, w: w, h: h, ox: ox, oy: oy, px: make([]dot, w*h), plain: map[Color]Tones{}}
}

// At sets the moment the canvas draws and returns the canvas.
func (c *Canvas) At(m Moment) *Canvas {
	c.moment = m
	return c
}

// Scale returns the pixels per unit.
func (c *Canvas) Scale() float64 { return c.scale }

// Bounds returns the canvas's edges in units. A tree's canvas runs from 0, 0 to W, H; a scene's reaches past it.
func (c *Canvas) Bounds() (x0, y0, x1, y1 float64) {
	return float64(-c.ox) / c.scale, float64(-c.oy) / c.scale, float64(c.w-c.ox) / c.scale, float64(c.h-c.oy) / c.scale
}

// at returns the index of pixel (i, j), or -1 when it is off the canvas.
func (c *Canvas) at(i, j int) int {
	i, j = i+c.ox, j+c.oy
	if i < 0 || i >= c.w || j < 0 || j >= c.h {
		return -1
	}
	return j*c.w + i
}

// register returns the number the canvas knows tones by. Tones are the same when they share their first tone's
// address, so a variety's tones are registered once however often they paint.
func (c *Canvas) register(t Tones) uint16 {
	for k := len(c.tones) - 1; k >= 0; k-- {
		if &c.tones[k][0] == &t[0] && len(c.tones[k]) == len(t) {
			return uint16(k + 1) // #nosec G115 -- A drawing uses some dozens of tones.
		}
	}
	c.tones = append(c.tones, t)
	return uint16(len(c.tones)) // #nosec G115 -- A drawing uses some dozens of tones.
}

// Put sets pixel (i, j) to a level of tones, 0 for the darkest and len(tones)-1 for the lightest. A level between two
// tones takes the nearer, and one past either end takes the end.
func (c *Canvas) Put(i, j int, tones Tones, level float64) {
	if k := c.at(i, j); k >= 0 {
		c.px[k] = dot{tones: c.register(tones), level: toLevel(level)}
	}
}

// Dab sets pixel (i, j) to one color, outside any tones: a bud, a glint, a petal.
func (c *Canvas) Dab(i, j int, col Color) {
	t, ok := c.plain[col]
	if !ok {
		t = Tones{col}
		c.plain[col] = t
	}
	c.Put(i, j, t, 0)
}

func toLevel(level float64) int16 {
	return int16(max(-99, min(99, level)) * levelUnit)
}

// Dim lowers pixel (i, j) by a number of tones when it is set: a shadow. A negative number lights it.
func (c *Canvas) Dim(i, j int, tones float64) {
	if k := c.at(i, j); k >= 0 && c.px[k].tones != 0 {
		c.px[k].level -= toLevel(tones)
	}
}

// Glaze lays a color over pixel (i, j) at a strength from 0 to 1, for light, haze, and mist. The strongest glaze wins
// where two meet. Over an unset pixel it tints what the drawing is laid on, and shows nothing where that is nothing.
func (c *Canvas) Glaze(i, j int, col Color, strength float64) {
	k := c.at(i, j)
	s := uint32(math.RoundToEven(Clamp(strength) * glazeSteps))
	if k >= 0 && s > c.px[k].strength() {
		c.px[k].glaze = c.px[k].glaze&shines | s<<24 | uint32(col)
	}
}

func (d dot) strength() uint32 {
	return d.glaze &^ shines >> 24
}

// Shine sets pixel (i, j) to one color that gives its own light, so the hour does not darken it: a firefly, a lamp.
func (c *Canvas) Shine(i, j int, col Color) {
	c.Dab(i, j, col)
	if k := c.at(i, j); k >= 0 {
		c.px[k].glaze = shines
	}
}

// color returns what a dot shows over a base color.
func (c *Canvas) color(d dot, base Color) Color {
	col := base
	if d.tones != 0 {
		t := c.tones[d.tones-1]
		col = t[max(0, min(len(t)-1, int(math.RoundToEven(float64(d.level)/levelUnit))))]
	}
	if s := d.strength(); s > 0 {
		col = Mix(col, Color(d.glaze&0xffffff), float64(s)/glazeSteps)
	}
	return col
}

// Get returns pixel (i, j) and whether it is set.
func (c *Canvas) Get(i, j int) (Color, bool) {
	k := c.at(i, j)
	if k < 0 || c.px[k].tones == 0 {
		return 0, false
	}
	return c.color(c.px[k], 0), true
}

// Has reports whether pixel (i, j) is set.
func (c *Canvas) Has(i, j int) bool {
	k := c.at(i, j)
	return k >= 0 && c.px[k].tones != 0
}

// Clone returns a copy of the canvas, to go on drawing on while this one keeps what it has.
func (c *Canvas) Clone() *Canvas {
	out := *c
	out.px, out.tones, out.plain = slices.Clone(c.px), slices.Clone(c.tones), maps.Clone(c.plain)
	return &out
}

// Layer returns an empty canvas of the same size, place, and moment, to draw on aside.
func (c *Canvas) Layer() *Canvas {
	return NewScene(c.w, c.h, c.ox, c.oy, c.scale).At(c.moment)
}

// Overlay paints the set pixels of src, a [Canvas.Layer] of this canvas, over this one where keep reports true. A nil
// keep takes them all.
func (c *Canvas) Overlay(src *Canvas, keep func(i, j int) bool) {
	number := make([]uint16, len(src.tones)+1)
	for k, t := range src.tones {
		number[k+1] = c.register(t)
	}
	for k, d := range src.px {
		if d.tones != 0 && (keep == nil || keep(k%c.w-c.ox, k/c.w-c.oy)) {
			d.tones = number[d.tones]
			c.px[k] = d
		}
	}
}

// Cell returns the pixel that holds the point (x, y) in units.
func (c *Canvas) Cell(x, y float64) (i, j int) {
	return int(math.Floor(x * c.scale)), int(math.Floor(y * c.scale))
}

// Center returns the center of pixel (i, j) in units.
func (c *Canvas) Center(i, j int) (x, y float64) {
	return (float64(i) + 0.5) / c.scale, (float64(j) + 0.5) / c.scale
}

// window returns the pixels on the canvas that overlap a box in units: columns i0 to i1 and rows j0 to j1, the ends
// left out.
func (c *Canvas) window(x0, y0, x1, y1 float64) (i0, j0, i1, j1 int) {
	s := c.scale
	return max(-c.ox, int(math.Floor(x0*s))), max(-c.oy, int(math.Floor(y0*s))),
		min(c.w-c.ox, int(math.Ceil(x1*s))), min(c.h-c.oy, int(math.Ceil(y1*s)))
}

// A Sample is a pixel and its center in units.
type Sample struct {
	I, J int
	X, Y float64
}

// Scan returns the pixels on the canvas that overlap a box in units, row by row.
func (c *Canvas) Scan(x0, y0, x1, y1 float64) []Sample {
	i0, j0, i1, j1 := c.window(x0, y0, x1, y1)
	if i1 <= i0 || j1 <= j0 {
		return nil
	}
	out := make([]Sample, 0, (i1-i0)*(j1-j0))
	for j := j0; j < j1; j++ {
		for i := i0; i < i1; i++ {
			x, y := c.Center(i, j)
			out = append(out, Sample{i, j, x, y})
		}
	}
	return out
}

// Frame returns the finished drawing on a transparent background.
func (c *Canvas) Frame() *Frame {
	return c.Develop(nil, nil)
}

// Develop returns the finished drawing laid over base, a frame of the canvas's size, or over nothing when base is nil.
// When light is set, it gives the color of each pixel the drawing set from the color the drawing gave it.
func (c *Canvas) Develop(base *Frame, light func(i, j int, col Color) Color) *Frame {
	f := &Frame{w: c.w, h: c.h, px: make([]uint32, len(c.px))}
	if base != nil {
		copy(f.px, base.px)
	}
	for k, d := range c.px {
		if d.tones == 0 && (d.glaze == 0 || f.px[k] == 0) {
			continue
		}
		col := c.color(d, Color(f.px[k]&^painted))
		if light != nil && d.tones != 0 && d.glaze&shines == 0 {
			col = light(k%c.w-c.ox, k/c.w-c.oy, col)
		}
		f.px[k] = painted | uint32(col)
	}
	return f
}
