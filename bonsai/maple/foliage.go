package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The leaves turn in patches: every kind runs from the same wine shade to its own light.
var (
	crimson = art.Tones{0x2f0b28, 0x54102f, 0x861730, 0xb3222f, 0xd63a2a, 0xee6530, 0xfa9a48}
	scarlet = art.Tones{0x330c28, 0x5f122c, 0x99202a, 0xcf3524, 0xf05f22, 0xfc9630, 0xffcb52}
	amber   = art.Tones{0x3d1028, 0x742026, 0xb53f1f, 0xe0681f, 0xf6922a, 0xffba40, 0xffdf74}
	// turning leaves are still green in the shade and gold where the sun has reached them.
	turning = art.Tones{0x202a1c, 0x37451c, 0x5f6a1f, 0x958c26, 0xd0a52e, 0xf6b93c, 0xffe070}
	green   = art.Tones{0x1c2a1e, 0x2b4a20, 0x477026, 0x74962c, 0xa9ba3c, 0xdcd95e}
)

// The leaf stamps, from specks to small five-lobed stars.
var (
	specks = []art.Stamp{art.NewStamp("#"), art.NewStamp("##"), art.NewStamp("#", "#")}
	flecks = []art.Stamp{art.NewStamp("##"), art.NewStamp(".#", "#."), art.NewStamp("#.", "##"), art.NewStamp("+#", ".#")}
	mites  = []art.Stamp{art.NewStamp("#.#", ".#."), art.NewStamp(".+.", "###", ".#."), art.NewStamp("+..", "##.", ".#."), art.NewStamp(".#", "##", "#.")}
	stars  = []art.Stamp{
		art.NewStamp("..+..", "#.#.#", ".###.", ".#.#."),
		art.NewStamp(".+..", "####", ".##.", "#..#"),
		art.NewStamp("#..+.", ".##.#", "####.", ".#.#."),
		art.NewStamp("..#.", "+##.", ".###", "#.#."),
	}
)

// leafage returns how the leaves mass at the canvas's scale, in the given tones.
func leafage(c *art.Canvas, tones art.Tones) art.Foliage {
	f := art.Foliage{Tones: tones, Leaves: stars, Gap: 4, Mottle: 0.8, Loose: 1, Body: 0.5}
	switch s := c.Scale(); {
	case s < 1.4:
		f.Leaves, f.Gap, f.Mottle, f.Loose = specks, 1.6, 0.2, 0.3
	case s < 2.3:
		f.Leaves, f.Gap, f.Mottle = flecks, 2.2, 0.6
	case s < 3.6:
		f.Leaves, f.Gap, f.Mottle = mites, 3, 0.7
	}
	return f
}

// hue returns the tones of the clump at k: patches of the crown turn together, the crown's top and sunlit side
// first, and a young tree keeps some green.
func (t tree) hue(k art.Clump) art.Tones {
	if young := 1 - art.Since(t.g, art.YoungTree, art.Shaped.Start()-art.YoungTree.Start()); young > 0 {
		switch late := art.Grain(k.X/2.6+5, k.Y/2.2, 79) + 0.1*k.Lift; {
		case late < 0.42*young:
			return green
		case late < 0.2+0.42*young:
			return turning
		}
	}
	ripe := art.Grain(k.X/4.4, k.Y/2.6, 77) + 0.13*k.Lift + 0.1*(art.Noise(k.Salt, 3, 78)-0.5)
	ripe += 0.1 * art.Since(t.g, art.Refined, 0.37)
	switch {
	case ripe < 0.42:
		return crimson
	case ripe < 0.76:
		return scarlet
	}
	return amber
}

// foliage paints the tiers behind the trunk, or those in front of it.
func (t tree) foliage(c *art.Canvas, back bool) {
	for k := range tiers {
		if l, ok := t.layer(k); ok && l.back == back {
			t.tier(c, l, k)
		}
	}
	if !back && art.From(t.g, art.Ramified) && c.Scale() >= 1.4 {
		t.lace(c)
	}
}

// tier paints one layer of the crown as three mounds, the middle one highest, lit along its top.
func (t tree) tier(c *art.Canvas, l tier, salt int) {
	r := 1.8
	if c.Scale() < 1.75 {
		r = 1.5
		l.rx, l.ry = l.rx*0.94, l.ry*0.78 // whole pixels take up the air between the layers
	}
	for m, d := range [3][4]float64{{0.55, 0.25, 0.45, 0.75}, {-0.52, 0.15, 0.48, 0.8}, {0.02, -0.12, 0.6, 0.95}} {
		pad := art.Pad{X: l.x + d[0]*l.rx, Y: l.y + d[1]*l.ry, RX: d[2] * l.rx, RY: d[3] * l.ry, Clump: r * (0.7 + 0.3*t.size), Flat: 0.85, Salt: salt*5 + m}
		for _, k := range pad.Clumps() {
			k.Lift = 0.1 - 1.5*(k.Y-l.y)/l.ry - 0.75*(k.X-l.x)/l.rx + 0.8*(art.Noise(k.Salt, 1, 80)-0.5)
			if l.back {
				k.Lift = 0.3*k.Lift - 1.4
			}
			c.Clump(k, leafage(c, t.hue(k)))
		}
	}
}

// lace paints single leaves on fine twigs past the edge of each front tier, which make the crown's outline airy.
func (t tree) lace(c *art.Canvas) {
	leaves := leafage(c, nil).Leaves
	for k := range tiers {
		l, ok := t.layer(k)
		if !ok || l.back {
			continue
		}
		for m := range 11 {
			sin, cos := math.Sincos(-math.Pi * (1.12 - 1.24*(float64(m)+0.7*art.Noise(k, m, 81))/11))
			out := 0.5 + 1.5*art.Noise(k, m, 82)
			x, y := l.x+cos*(l.rx+out), l.y+sin*(l.ry+out*0.8)
			di, dj := c.Sway(x, y, k*31+m)
			for _, p := range c.Line(l.x+cos*l.rx*0.9, l.y+sin*l.ry*0.9, x, y) {
				if !c.Has(p.X+di, p.Y+dj) {
					c.Put(p.X+di, p.Y+dj, twig, 2)
				}
			}
			i, j := c.Cell(x, y)
			lit := 3.4 - 1.6*cos - 1.6*sin
			c.Stamp(leaves[m%len(leaves)], i+di, j+dj, t.hue(art.Clump{X: x, Y: y, Lift: -sin, Salt: k*31 + m}), nil, lit)
		}
	}
}
