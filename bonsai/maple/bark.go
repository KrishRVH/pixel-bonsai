package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// bark is silver gray: blue-violet in the shade and warm cream in the light.
	bark = art.Tones{0x1d162b, 0x322a46, 0x4a4260, 0x6b6277, 0x92878a, 0xbbac9d, 0xe3d6ba}
	// twig is the wine-dark wood of the finest branches.
	twig = art.Tones{0x2a1728, 0x452836, 0x6a4648, 0x957068}
	// copper is the wire.
	copper = art.Tones{0x3e1a1e, 0x82381f, 0xc46c2c, 0xffbe72}
	// heartwood is a fresh cut.
	heartwood = art.Tones{0x7a5038, 0xb88a5a, 0xe2bd84, 0xf6e2b4}
	// lichen is the pale crust on old bark.
	lichen = art.Tones{0x7d8462, 0xaab084, 0xd3d6ac}
	// rot is the dark inside the hollow, warm where light gets in.
	rot = art.Tones{0x120a14, 0x24131c, 0x3f2426, 0x623a30}
)

// skin returns the bark of a trunk, limb, or root: flutes that run along it and flare with it, faint streaks, and a
// band of cool light bounced onto its shaded side. fluted is how deep the flutes are, 0 for none.
func skin(c *art.Canvas, fluted float64, salt int) func(q art.StrokeCell) float64 {
	fine := art.Clamp(c.Scale() - 1)
	return func(q art.StrokeCell) float64 {
		px := q.Half * c.Scale() // half the width in pixels
		if px < 1.6 {
			return 0
		}
		tones := -0.35
		if fluted > 0 {
			run := q.Across*1.7 + 0.4*art.Wobble(q.U*0.45, salt) + 0.06*q.U + 10.42
			tones += fluted * flute(run-math.Floor(run))
		}
		switch streak := art.Grain(q.Across*q.Half*2.2+9, q.U*0.4, salt+4); {
		case streak < 0.3:
			tones -= 0.9 * fine
		case streak > 0.7:
			tones += 0.8 * fine
		}
		if q.Across > 0.5 && px > 3 {
			tones += bounce(q.Across)
		}
		return tones
	}
}

// bounce returns the tones the shaded side adds: a dark core, then a rim of cool light at the edge.
func bounce(across float64) float64 {
	if across > 0.8 {
		return 1.3
	}
	return -0.7
}

// flute returns the tones a point adds r of the way across a flute: a dark crease, a lit face, and a face turned away.
func flute(r float64) float64 {
	switch {
	case r < 0.14:
		return -2.1
	case r < 0.5:
		return 0.8
	case r > 0.76:
		return -0.8
	}
	return 0
}

// wood paints the twigs, limbs, trunk, and roots, and what marks them.
func (t tree) wood(c *art.Canvas) {
	for k := range tiers {
		t.twigs(c, k)
	}
	for k := len(limbs) - 1; k >= 0; k-- {
		if t.limbs[k] != nil {
			c.Stroke(art.Stroke{Path: t.limbs[k], Width: t.limbWidth(k), Tones: bark, Salt: 20 + k, Bark: skin(c, 0, 20+k)})
		}
	}
	fluted := 0.35*art.Since(t.g, art.ThickeningTrunk, 0.3) + 0.55*art.Since(t.g, art.Mature, 0.004)
	c.Stroke(art.Stroke{Path: t.spine, Width: t.width(), Tones: bark, Salt: 5, Bark: skin(c, fluted, 5)})
	t.roots(c)
	t.lichens(c)
	t.cuts(c)
	t.wire(c)
}

// shade casts the shadow of each front tier on the wood behind it.
func (t tree) shade(c *art.Canvas) {
	for k := range tiers {
		if l, ok := t.layer(k); ok && !l.back {
			c.Shadow(l.x+1, l.y+l.ry*0.9, l.rx*0.85, l.ry*0.95, 1.6, k)
		}
	}
}

// twigs paints the fan of fine wood that carries tier k, denser from Ramified on.
func (t tree) twigs(c *art.Canvas, k int) {
	l, ok := t.layer(k)
	if !ok || l.back {
		return
	}
	line, first := t.spine, 0.76
	if l.limb >= 0 {
		line, first = t.limbs[l.limb], 0.68
	}
	n := 4
	if art.From(t.g, art.Ramified) {
		n = 8
	}
	for m := range n {
		share := (float64(m) + 0.5) / float64(n)
		side := 1.0
		if m%2 == 0 {
			side = -1
		}
		from := line.Along(first + (1-first)*share*0.9)
		end := art.Point{X: l.x + side*l.rx*(0.92-0.75*share), Y: l.y + l.ry*(0.35-0.5*art.Noise(k, m, 41))}
		mid := art.Point{X: from.X + 0.55*(end.X-from.X), Y: from.Y + 0.62*(end.Y-from.Y)}
		c.Stroke(art.Stroke{Path: art.Spline([]art.Point{from, mid, end}, 5), Width: art.Taper(0.1*t.girth, 0.15), Tones: twig, Salt: k*7 + m})
	}
}

// lichens paints crusts of lichen on the lit side of an old trunk, where a pixel is fine enough to show them.
func (t tree) lichens(c *art.Canvas) {
	if !art.From(t.g, art.Established) || c.Scale() < 1.75 {
		return
	}
	for _, q := range c.Trace(t.spine, t.width()) {
		if crust := art.Grain(q.U*1.1, q.Across*q.Half*1.7, 71); q.Across < 0.45 && q.F < 0.75 && crust > 0.8 {
			c.Put(q.I, q.J, lichen, 2.2*q.Shade+5*(crust-0.8)-0.4)
		}
	}
}

// A root is one of the nebari's: where it ends from the trunk's middle, where it leaves the trunk as a share of half
// its width, how high, its width as a share of the trunk's, and the stage it shows at.
type root struct {
	x, y, from, rise, w float64
	born                art.Stage
}

var nebari = []root{
	{-9.4, 22.9, -0.75, 3.6, 0.38, art.Mature},
	{9.6, 22.9, 0.8, 3.2, 0.34, art.Mature},
	{-6.2, 23.8, -0.6, 3.6, 0.36, art.FirstStyling},
	{5.8, 23.8, 0.6, 3.2, 0.34, art.FirstStyling},
	{-3, 24.6, -0.3, 3.4, 0.36, art.Established},
	{2.6, 24.6, 0.25, 3, 0.34, art.Established},
}

// roots paints the nebari: each root swells out of the trunk as a buttress and runs out over the soil.
func (t tree) roots(c *art.Canvas) {
	reach := 0.72 + 0.28*art.Since(t.g, art.FirstStyling, 0.45)
	foot := t.spine[0].X
	for k, r := range nebari {
		if !art.From(t.g, r.born) {
			continue
		}
		top := art.Point{X: foot + r.from*t.girth*0.36 - 0.3, Y: soilY - r.rise*t.girth/6}
		knee := art.Point{X: foot + r.from*t.girth*0.42 + r.x*0.2*reach, Y: r.y - 1.5*t.girth/6}
		end := art.Point{X: foot + r.x*reach, Y: r.y}
		wide := t.girth * r.w
		laid(c, art.Spline([]art.Point{top, knee, end}, 6), func(f float64) float64 {
			return max(0.3, wide*(0.25+0.95*math.Sin(math.Pi*math.Pow(f, 0.62))*(1-0.45*f)))
		}, 60+k)
	}
}

// laid paints a root lying over what is already painted, with its shadow along its lower side.
func laid(c *art.Canvas, line art.Path, width func(f float64) float64, salt int) {
	under := make(art.Path, len(line))
	for k, p := range line {
		under[k] = art.Point{X: p.X + 0.25, Y: p.Y + 0.4}
	}
	for _, q := range c.Trace(under, width) {
		c.Dim(q.I, q.J, 1.7)
	}
	c.Stroke(art.Stroke{Path: line, Width: width, Tones: bark, Salt: salt, Bark: skin(c, 0, salt)})
}

// cuts paints the marks of the tree's making: the pale cut where its first leader came off, which closes to a ringed
// scar, two more scars with age, and at last the hollow.
func (t tree) cuts(c *art.Canvas) {
	switch {
	case art.During(t.g, art.FirstStyling, art.Ramified):
		t.scar(c, heartwood, 0.46, -0.1, 0.7)
	case art.From(t.g, art.Ramified):
		t.scar(c, bark, 0.46, -0.1, 0.8)
	}
	if art.From(t.g, art.Mature) {
		t.scar(c, bark, 0.64, 0, 0.5)
	}
	if art.From(t.g, art.Old) {
		p := t.spine.Along(0.15)
		hollow(c, p.X+0.1*t.girth, p.Y)
	}
}

// hollow paints an old hollow at (x, y): a drop-shaped hole in a thick lip of bark. Light reaches only its far lower
// side.
func hollow(c *art.Canvas, x, y float64) {
	for _, s := range c.Scan(x-1.6, y-2.2, x+1.6, y+2.2) {
		nx, ny := (s.X-x)/1.05, (s.Y-y)/1.55
		d := math.Hypot(nx/(0.72+0.28*art.Clamp(ny+0.8)), ny) + 0.12*(art.Grain(s.X*2.2, s.Y*2.2, 6)-0.5)
		switch {
		case d < 1:
			c.Put(s.I, s.J, rot, 0.4+1.5*nx+1.3*ny)
		case d < 1.36:
			c.Put(s.I, s.J, bark, 3.6-1.5*nx-1.3*ny)
		}
	}
}

// scar paints a pruning cut, or the scar it closed to: rings of the tones round a dark eye.
func (t tree) scar(c *art.Canvas, tones art.Tones, share, across, r float64) {
	p := t.spine.Along(share)
	x, y := p.X+across*t.girth, p.Y
	c.Blob(art.Blob{X: x, Y: y, RX: r, RY: r * 1.25, Tones: tones, Salt: 9, Skin: func(px, py, _ float64) float64 {
		d := math.Hypot((px-x)/r, (py-y)/(r*1.25))
		switch {
		case d < 0.3:
			return -2.5
		case d < 0.6:
			return 0.4
		case d < 0.78:
			return -1.2
		}
		return 0.6
	}})
}

// wire paints copper wire: on the trunk and the limbs at FirstWiring, then on the limbs alone until FirstStyling.
func (t tree) wire(c *art.Canvas) {
	if !art.During(t.g, art.FirstWiring, art.FirstStyling) {
		return
	}
	for k, line := range t.limbs {
		if line != nil {
			w := t.limbWidth(k)
			c.Coil(art.Coil{Path: line, Width: func(f float64) float64 { return w(f) + 0.35 }, Tones: copper, Pitch: 1.7, Twist: 0.6, Duty: 0.4})
		}
	}
	if !art.From(t.g, art.ThickeningTrunk) {
		w := t.width()
		c.Coil(art.Coil{Path: t.spine, Width: func(f float64) float64 { return w(f) + 0.4 }, Tones: copper, Pitch: 2, Twist: 0.6, Duty: 0.4})
	}
}

// prop paints the bamboo crutch that holds up the oldest, lowest bough, with straw bound round its head.
func (t tree) prop(c *art.Canvas) {
	if !art.From(t.g, art.Ancient) {
		return
	}
	top := t.limbs[5].Along(0.62)
	line := art.Path{{X: top.X, Y: top.Y + 0.3}, {X: top.X + 0.3, Y: 28.3}}
	c.Stroke(art.Stroke{Path: line, Width: art.Taper(0.7, 0.75), Tones: bamboo, Jitter: art.NoJitter, Bark: func(q art.StrokeCell) float64 {
		if joint := q.U - 2.3*math.Floor(q.U/2.3); joint < 1.1/c.Scale() {
			return -1.6
		}
		return 0
	}})
	c.Stroke(art.Stroke{Path: art.Path{{X: top.X - 0.9, Y: top.Y + 0.25}, {X: top.X + 0.9, Y: top.Y + 0.35}}, Width: art.Taper(0.9, 0.9), Tones: straw, Salt: 4})
}
