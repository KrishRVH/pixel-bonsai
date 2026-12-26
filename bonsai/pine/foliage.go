package pine

import (
	"cmp"
	"math"
	"slices"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// A fan is a tuft of needles drawn by hand, spreading up from the point it is placed at, its bottom middle. Its rows
// hold one character a pixel: 'a' two tones under the tuft's own, 'b' one under, 'c' its own, 'd' one over, and '.'
// no pixel.
type fan []spine

type spine struct {
	di, dj int
	lift   float64
}

func newFan(rows ...string) fan {
	var f fan
	for j, row := range rows {
		for i, r := range row {
			if r != '.' {
				f = append(f, spine{i - len(row)/2, j - len(rows) + 1, float64(r - 'c')})
			}
		}
	}
	return f
}

// A brush is the fans needles are painted with at a scale: those that lean left, stand up, and lean right, and the
// pixels between them across and down.
type brush struct {
	left, up, right []fan
	across, down    float64
}

// The brushes, from single pixels for the smallest pictures to fans of 5 pixel needles.
var brushes = []struct {
	scale float64
	brush
}{
	{0, brush{
		left: []fan{newFan("d", "c"), newFan("dc")}, up: []fan{newFan("d", "c"), newFan("dc"), newFan("c")}, right: []fan{newFan("c", "b"), newFan("cb")},
		across: 1.7, down: 1.4,
	}},
	{1.6, brush{
		left:   []fan{newFan("d..", ".cb"), newFan("dc.", ".cb")},
		up:     []fan{newFan("d.c", ".cb"), newFan(".d.", "cb.")},
		right:  []fan{newFan("..c", "cb."), newFan(".cb", "cb.")},
		across: 2.2, down: 1.9,
	}},
	{2.4, brush{
		left:   []fan{newFan("d....", ".d.c.", "dccb.", "..bab")},
		up:     []fan{newFan("..d..", "d.c.c", ".dcb.", "..ab."), newFan(".d..c", "..dc.", "c.cb.", ".bab.")},
		right:  []fan{newFan("....c", ".c.c.", ".cccb", "bab..")},
		across: 3.1, down: 2.3,
	}},
	{3.6, brush{
		left: []fan{
			newFan("..d......", "...d.d...", "dd..dd..c", "..dddcd.c", ".ddcccbc.", "..bccbbb.", "...aba..."),
			newFan(".d..d..", "..d.dd.", "dd.dc.c", "..dcccb", ".ccbbb.", "...aa.."),
		},
		up: []fan{
			newFan("...d.....", "d..d..d..", ".d.dd.d.c", ".dddcdc.c", "..dcccbc.", "..bccbbb.", "...abba.."),
			newFan("...d...", ".d.d..c", ".dddcc.", "d.dcccb", ".dccbb.", "..bba.."),
		},
		right: []fan{
			newFan("......c..", "...c.c...", "c..cc..cc", "c.cdcccb.", ".cccbbbb.", ".bbbbb...", "..aaa...."),
			newFan("..c..c.", ".cc.c..", "c.cc.cc", "bcccbb.", ".bbbbcb", "..aa..."),
		},
		across: 5, down: 3.4,
	}},
}

// brushFor returns the brush for a scale.
func brushFor(scale float64) brush {
	b := brushes[0].brush
	for _, step := range brushes {
		if scale >= step.scale {
			b = step.brush
		}
	}
	return b
}

// fan picks a tuft's fan by where on its clump it stands, -1 at the left edge to 1 at the right.
func (b brush) fan(nx, n float64) fan {
	set := b.up
	switch lean := nx + 0.5*(n-0.5); {
	case lean < -0.42:
		set = b.left
	case lean > 0.42:
		set = b.right
	}
	return set[int(n*97)%len(set)]
}

// A cloud is a pad of needles at one age: clumps over a flat underside.
type cloud struct {
	art.Pad
	foot    float64 // the height of its underside
	candles float64 // the share of its upper clumps that carry a candle
}

// cloudAt returns a cushion's pad for a place on the canvas.
func (t *tree) cloudAt(at art.Point, q cushion, salt int) cloud {
	flat := 0.35 + 0.65*art.Since(t.g, art.FirstStyling, 0.004)
	rx, ry := q.rx*t.size, q.ry*t.size
	if !art.From(t.g, art.FirstStyling) { // not yet pinched back flat
		rx, ry = 0.85*rx+0.4, ry+0.35
	}
	lift := -0.5 * (1 - art.Since(t.g, art.Shaped, 0.004))
	clump := 1.25 + 0.55*art.Since(t.g, art.Shaped, 0.004) - 0.3*art.Since(t.g, art.Ramified, 0.004)
	return cloud{
		Pad:  art.Pad{X: at.X, Y: at.Y, RX: rx, RY: ry, Clump: clump, Flat: flat, Lift: lift, Salt: salt},
		foot: at.Y + ry*(1.05-0.5*flat), candles: t.candles(),
	}
}

// candles returns the share of a pad's upper clumps that carry a spring candle, for the stages when the tree is let grow
// out between prunings.
func (t *tree) candles() float64 {
	switch {
	case art.During(t.g, art.Shaped, art.LayeredPads):
		return 0.5
	case art.During(t.g, art.Refined, art.Mature):
		return 0.45
	case art.From(t.g, art.Venerable):
		return 0.35
	}
	return 0
}

// clumps returns the pad's clumps from the back of its top to the front of its underside, so the light tips of each
// row lie against the dark feet of the row behind it.
func (q cloud) clumps() []art.Clump {
	out := q.Clumps()
	slices.SortStableFunc(out, func(a, b art.Clump) int { return cmp.Compare(a.Y*2-a.X*0.35, b.Y*2-b.X*0.35) })
	return out
}

// backPads paints the pads on the limbs behind the trunk, in shade.
func (t *tree) backPads(c *art.Canvas) {
	for k, q := range behind {
		if art.From(t.g, q.born) {
			p := t.cloudAt(t.place(0.55, art.Point{X: q.x, Y: q.y}), q, 60+k)
			p.Lift = -1.3
			p.paint(c)
		}
	}
}

// sprays paints a young tree's foliage: a spray of long needles at the end of each branch and at its top, and on a whip
// a whorl partway up.
func (t *tree) sprays(c *art.Canvas) {
	for _, l := range limbs {
		if !art.From(t.g, l.born) {
			continue
		}
		path := t.limbPath(l)
		at := path[len(path)-1]
		spray(c, art.Point{X: at.X, Y: at.Y - 0.2}, 4.4*t.size)
	}
	if !art.From(t.g, art.YoungTree) {
		star(c, t.path.Along(0.62), 1.9, 9, 1.9, needles[1:5])
	}
	top := t.path[len(t.path)-1]
	spray(c, top, 5.2*t.size)
	di, dj := c.Sway(top.X, top.Y, 5)
	i, j := c.Cell(top.X, top.Y-3.6*t.size)
	shoot(c, i+di, j+dj, 1.2)
}

// spray paints a tuft of needles r units long: stars of them from three shoots, the lit one on the left in front.
func spray(c *art.Canvas, at art.Point, r float64) {
	star(c, art.Point{X: at.X + 0.55*r, Y: at.Y - 0.1*r}, 0.85*r, 11, 1.9, needles[1:5])
	star(c, art.Point{X: at.X, Y: at.Y - 0.45*r}, r, 13, 1.8, needles[2:6])
	star(c, art.Point{X: at.X - 0.5*r, Y: at.Y}, 0.9*r, 13, 1.9, needles[2:7])
}

// pads paints the pads in front, the lowest first and the crown last.
func (t *tree) pads(c *art.Canvas) {
	if !art.From(t.g, art.ThickeningTrunk) {
		t.sprays(c)
		return
	}
	for k, l := range limbs {
		for m, q := range l.cushions {
			if art.From(t.g, max(q.born, l.born)) {
				p := t.cloudAt(t.place(l.from, art.Point{X: q.x, Y: q.y}), q, 10*k+m+1)
				c.Shadow(p.X+0.4, p.foot+0.6, p.RX, 1.1, 1.3, 10*k+m)
				t.twigs(c, p)
				p.paint(c)
			}
		}
	}
	for k, q := range crown {
		if art.From(t.g, q.born) {
			t.cloudAt(t.place(1, art.Point{X: q.x, Y: q.y}), q, 90+k).paint(c)
		}
	}
	if art.From(t.g, deadTop.born) {
		deadTop.paint(c, 84)
		t.cloudAt(art.Point{X: ruff.x, Y: ruff.y}, ruff, 95).paint(c) // the needles its root stands in
	}
}

// twigs paints the fine branches that hold a pad up, which show along its underside.
func (t *tree) twigs(c *art.Canvas, p cloud) {
	if !art.From(t.g, art.Ramified) {
		return
	}
	count := int(p.RX)
	for k := range count {
		x := p.X + p.RX*(1.5*(float64(k)+art.Noise(p.Salt, k, 62))/float64(count)-0.8)
		for _, q := range c.Line(p.X+(x-p.X)*0.5, p.foot+0.7, x, p.foot-0.3) {
			c.Put(q.X, q.Y, bark, 1.6)
		}
	}
}

// paint paints the pad, and the candles that stand on it.
func (q cloud) paint(c *art.Canvas) {
	b := brushFor(c.Scale())
	for _, k := range q.clumps() {
		q.body(c, k)
		q.tufts(c, k, b)
		if art.Noise(k.Salt, 8, 61) < q.candles && k.Y < q.Y-0.4*q.RY {
			q.candle(c, k)
		}
	}
}

// candle paints a new shoot on top of a clump, and a shorter one beside it.
func (q cloud) candle(c *art.Canvas, k art.Clump) {
	di, dj := c.Sway(k.X, k.Y, k.Salt)
	i, j := c.Cell(k.X+0.6*k.RX*(art.Noise(k.Salt, 9, 61)-0.5), k.Y-0.95*k.RY)
	tall := 0.8 + 0.5*art.Noise(k.Salt, 10, 61)
	shoot(c, i+di, j+dj, tall)
	if c.Scale() > 2.5 {
		shoot(c, i+di+2, j+dj+1, 0.6*tall)
	}
}

// shoot paints a candle standing on pixel (i, j), tall units high: pale, with a rust tip.
func shoot(c *art.Canvas, i, j int, tall float64) {
	long := max(1, int(math.RoundToEven(tall*c.Scale())))
	for n := range long {
		tones, level := candle, 2.0
		switch {
		case long > 2 && n == long-1:
			tones, level = rust, 2
		case n == 0 && long > 1, c.Scale() < 1:
			level = 0
		}
		c.Put(i, j-n, tones, level)
	}
}

// bearing is where the cones hang: a limb, one of its cushions, and how far along it from its middle.
var bearing = []struct {
	limb, cushion int
	along         float64
}{{2, 0, -0.45}, {2, 0, -0.2}, {1, 1, 0.3}, {3, 0, 0.4}, {4, 0, 0.35}}

// cones paints the cones that hang under the pads of a tree old enough to bear them.
func (t *tree) cones(c *art.Canvas) {
	if !art.From(t.g, art.Mature) {
		return
	}
	for _, at := range bearing {
		l := limbs[at.limb]
		q := l.cushions[at.cushion]
		p := t.cloudAt(t.place(l.from, art.Point{X: q.x, Y: q.y}), q, 0)
		cone(c, p.X+p.RX*at.along, p.foot+0.55)
	}
}

// cone paints a ripe cone hanging at (x, y): an egg of overlapping scales, narrow at its foot.
func cone(c *art.Canvas, x, y float64) {
	const wide, tall = 0.55, 0.7
	i0, j0 := c.Cell(x, y)
	for _, p := range c.Scan(x-wide, y-tall, x+wide, y+tall) {
		v := (p.Y - y) / tall
		half := wide * math.Sqrt(max(0, 1-v*v)) * (1 - 0.3*v)
		u := (p.X - x) / half
		if u <= -1 || u >= 1 {
			continue
		}
		level := 2.8*art.Lit(u, v) - 0.5
		if c.Scale() > 2 && (p.J-j0+((p.I-i0)>>1&1))%2 == 0 { // the dark under each scale
			level--
		}
		c.Put(p.I, p.J, conescale, max(0, level))
	}
}

// body paints the dark mass under a clump's needles, cut off flat at the pad's underside.
func (q cloud) body(c *art.Canvas, k art.Clump) {
	di, dj := c.Sway(k.X, k.Y, k.Salt)
	for _, s := range c.Scan(k.X-k.RX, k.Y-k.RY, k.X+k.RX, k.Y+k.RY) {
		nx, ny := (s.X-k.X)/k.RX, (s.Y-k.Y)/k.RY
		rag := art.Grain(float64(s.I)/2.3, float64(s.J)/2.3, k.Salt)
		if edge := 0.8 + 0.3*rag; nx*nx+ny*ny > edge*edge || s.Y > q.foot+0.35*rag {
			continue
		}
		c.Put(s.I+di, s.J+dj, needles, max(0, 1.7*art.Smooth(1.25*art.Lit(nx, ny)-0.2)+0.5*k.Lift-0.1))
	}
}

// tufts paints a clump's needles, row over row from the back.
func (q cloud) tufts(c *art.Canvas, k art.Clump, b brush) {
	di, dj := c.Sway(k.X, k.Y, k.Salt)
	rx, ry := max(0.8, k.RX*c.Scale()), max(0.8, k.RY*c.Scale())
	rows, cols := int(math.Ceil(ry/b.down)), int(math.Ceil(rx/b.across))
	top := float64(len(needles) - 1)
	for row := -rows; row <= rows; row++ {
		for col := -cols; col <= cols; col++ {
			n := func(salt int) float64 { return art.Noise(col, row, k.Salt*31+salt) }
			x := (float64(col) + 0.5*float64(row&1) + 0.7*(n(1)-0.5)) * b.across
			y := (float64(row) + 0.6*(n(2)-0.5)) * b.down
			nx, ny := x/rx, y/ry
			foot := (q.foot - k.Y) * c.Scale()
			if nx*nx+ny*ny > 1 || y > foot-0.3*b.down {
				continue
			}
			lit := art.Lit(nx, ny)
			level := 0.1 + top*0.71*art.Smooth(1.25*lit-0.18) + 0.8*(n(4)-0.5) + k.Lift
			i, j := int(math.Floor(k.X*c.Scale()+x)), int(math.Floor(k.Y*c.Scale()+y))
			for _, s := range b.fan(nx, n(5)) {
				c.Put(i+s.di+di, j+s.dj+dj, needles, max(0, level+s.lift))
			}
		}
	}
}
