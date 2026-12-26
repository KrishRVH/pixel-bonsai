package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// bark is glossy cherry bark: plum in the shade, red-brown, and a peach sheen.
	bark = art.Tones{0x24142a, 0x40203a, 0x662f42, 0x8f484c, 0xb96f60, 0xe2a588}
	// bounce is the sky's light on the bark's shaded edge.
	bounce = art.Tones{0x3a3358, 0x575080}
	// deadwood is wood long bare of bark, bleached by the sun.
	deadwood = art.Tones{0x4a3f55, 0x7d6f78, 0xb3a594, 0xe0d5b8, 0xfaf4dc}
	// wireTones are the aluminium wire that sets the boughs.
	wireTones = art.Tones{0x565b78, 0x9aa3ba, 0xe6eef2}
)

// A skin is how the bark wears at an age.
type skin struct {
	flute    float64 // how deep the long flutes along the wood are, in tones
	dashes   float64 // the share of the rings round it that show pale lenticels
	peel     float64 // the share of it where bands of bark curl off
	fissures float64 // how deep the cracks of an old trunk are, in tones
}

// skinAt returns the bark's wear at age g: smooth and glossy when young, then dashed, then peeling, then cracked.
func skinAt(g float64) skin {
	return skin{
		flute:    art.Lerp(g, []art.Step{art.At(art.YoungTree, 0.3), art.At(art.Shaped, 0.8), art.At(art.Venerable, 1.3)}),
		dashes:   art.Steps(g, []art.Step{art.At(art.ThickeningTrunk, 0.16), art.At(art.Refined, 0.36)}),
		peel:     art.Steps(g, []art.Step{art.At(art.Mature, 0.3), art.At(art.Ancient, 0.36)}),
		fissures: art.Steps(g, []art.Step{art.At(art.Old, 1.2), art.At(art.Ancient, 1.7)}),
	}
}

// paintWood paints the boughs, the trunk over their roots, and the roots that grip the soil, and winds the wire. It
// returns the trunk's pixels.
func (t tree) paintWood(c *art.Canvas) []art.StrokeCell {
	k := skinAt(t.g)
	for n, b := range t.boughs {
		if len(b.path) > 0 {
			timber(c, b, k, 20+n)
		}
	}
	trunk := timber(c, t.trunk, k, 9)
	for n, r := range t.roots {
		timber(c, r, k, 40+n)
	}
	if art.During(t.g, art.FirstWiring, art.ThickeningTrunk) {
		for _, s := range append([]stick{t.trunk}, t.boughs...) {
			if len(s.path) > 0 {
				c.Coil(art.Coil{Path: s.path, Width: s.width, Tones: wireTones, Pitch: 1.9, Twist: 0.45, Duty: 0.42})
			}
		}
	}
	return trunk
}

// timber paints a piece of wood: round, with its shade side deep and edged in bounced light, and the bark's wear on it
// where the wood is wide enough to show it. It returns the wood's pixels.
func timber(c *art.Canvas, s stick, k skin, salt int) []art.StrokeCell {
	top := float64(len(bark) - 1)
	cells := c.Trace(s.path, s.width)
	for _, q := range cells {
		if _, y := c.Center(q.I, q.J); y > soilY+0.5 {
			continue
		}
		px := q.Half * c.Scale()
		round := math.Pow(art.Clamp((q.Shade-0.22)/0.68), 1.5)
		if px < 1.2 {
			c.Put(q.I, q.J, bark, 1+2.2*round)
			continue
		}
		if px > 2.5 && q.Shade < 0.42 && math.Abs(q.Across) > 0.8 {
			c.Put(q.I, q.J, bounce, 2.2*(math.Abs(q.Across)-0.8)/0.2*q.Shade)
			continue
		}
		level := 0.88*top*round + 0.5*(art.Grain(float64(q.I)/2.3, float64(q.J)/2.3, salt)-0.5)
		if px > 2 {
			level += k.wear(q, min(1, 0.4+0.12*c.Scale()), salt)
		}
		c.Put(q.I, q.J, bark, max(0, level))
	}
	return cells
}

// wear returns the tones the bark's wear adds at a point. A fine of 1 shows its finest texture, and less makes it
// broader, for a small picture.
func (k skin) wear(q art.StrokeCell, fine float64, salt int) float64 {
	v := (q.Across*q.Half + 0.35*q.U) * fine
	level := 0.0
	switch flute := art.Grain(v*1.25, q.U*0.26, salt); {
	case flute < 0.3:
		level = -1.2 * k.flute
	case flute > 0.7:
		level = 0.7 * k.flute
	}
	round := q.U + 0.3*q.Half*q.Across*q.Across // a ring round the wood sags toward its edges
	ring := math.Floor(round * 1.7)
	within := round*1.7 - ring
	if within < 0.42 && art.Grain(q.Across*q.Half*1.3, ring*7.3, salt+3) > 1-k.dashes {
		level += 1.5
	}
	if k.peel > 0 {
		level += k.curl(q, round, salt)
	}
	if k.fissures > 0 && q.Shade < 0.8 && fine > 0.85 {
		if _, inside := art.Plate(v*0.9, q.U*0.42, salt+7); inside < 0.055 {
			level -= k.fissures
		}
	}
	return level
}

// curl returns the tones a peeling band adds: fresh glossy bark laid bare, over the dark lip of the bark that curled
// off it.
func (k skin) curl(q art.StrokeCell, round float64, salt int) float64 {
	band := math.Floor(round / 1.9)
	if art.Grain(q.Across*q.Half*0.6+band*3.1, band*5.7, salt+11) > k.peel {
		return 0
	}
	switch in := round/1.9 - band; {
	case in < 0.16:
		return -1.6
	case in < 0.62:
		return 0.9
	}
	return 0
}
