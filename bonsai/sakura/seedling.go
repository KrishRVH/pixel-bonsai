package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// stone is the cherry stone the tree grows from.
	stone = art.Tones{0x5c3a34, 0x946a4a, 0xc79c68, 0xecd09a}
	// shoot is a seedling's stem, red with the spring.
	shoot = art.Tones{0x6a2440, 0xa5405a, 0xd97a80, 0xf5b3a4}
	// seedLeaf is the fresh green of the two leaves folded in the stone.
	seedLeaf = art.Tones{0x3f5a34, 0x6d8c3e, 0xa4bf55, 0xdce890}
	// cane is the bamboo a whip is tied to.
	cane = art.Tones{0x4d4a34, 0x847a48, 0xbcaa62, 0xe8dc9a}
)

// seedling paints the plant from the stone in the soil to a whip tied to its cane.
func seedling(c *art.Canvas, g float64) {
	if !art.From(g, art.Sprout) {
		c.Blob(art.Blob{X: 24.2, Y: 23, RX: 1.5, RY: 1.15, Tones: stone, Salt: 3, Skin: func(x, y, _ float64) float64 {
			if math.Abs(y-23.2+0.25*(x-24.2)) < 0.5/c.Scale() {
				return -1.6 // the seam it will split along
			}
			return 0
		}})
		soilLip(c, 21, 27.4, 5)
		return
	}
	tall := art.Lerp(g, []art.Step{
		art.At(art.Sprout, 3), art.At(art.Seedling, 5.4), art.At(art.Sapling, 9), art.At(art.Whip, 13.4), art.At(art.YoungTree, 15),
	})
	stem := art.Spline([]art.Point{
		{X: 24.3, Y: soilY - 0.3}, {X: 24.5, Y: soilY - 0.35*tall}, {X: 23.9, Y: soilY - 0.7*tall}, {X: 24.2, Y: soilY - tall},
	}, 8)
	if art.From(g, art.Whip) {
		staked(c, tall)
	}
	tones := shoot
	if art.From(g, art.Whip) {
		tones = bark[1:]
	}
	c.Stroke(art.Stroke{Path: stem, Width: art.Taper(0.5+0.04*tall, 0.35), Tones: tones, Salt: 2})
	if art.From(g, art.Whip) {
		ties(c, stem)
	}
	soilLip(c, 22.4, 26.4, 5)
	seedLeaves(c, g, stem)
	stemLeaves(c, g, stem, tall)
}

// seedLeaves paints the pair of round leaves that open from the stone, and lets them go as the whip hardens.
func seedLeaves(c *art.Canvas, g float64, stem art.Path) {
	if art.From(g, art.Whip) {
		return
	}
	at := stem.Along(1)
	if art.From(g, art.Seedling) {
		at = stem.Along(0.42)
	}
	broad := 1.8 + 0.4*art.Since(g, art.Seedling, 0.01)
	blade(c, at, 0.35, broad, 0.62, seedLeaf)
	blade(c, at, math.Pi-0.5, broad, 0.62, seedLeaf)
}

// stemLeaves paints the true leaves, bronze and pointed, up both sides of the stem in turn.
func stemLeaves(c *art.Canvas, g float64, stem art.Path, tall float64) {
	if !art.From(g, art.Seedling) {
		return
	}
	n := int(math.RoundToEven(tall * 0.62))
	for k := range n {
		up := 1 - 0.62*float64(k)/float64(n)
		long := 2.2 + 0.8*math.Sin(3*(1-up)+0.4) + 0.7*(art.Noise(k, 2, 77)-0.5)
		angle := -0.55 + 1.1*art.Noise(k, 1, 77)
		if k < 2 {
			angle = -0.8 // the youngest still point up
		}
		if k%2 == 1 {
			angle = math.Pi - angle
		}
		blade(c, stem.Along(up), angle, long, 0.5, youngLeaf[1:])
	}
}

// blade paints one leaf from its stalk at a point, at an angle, long units long and broad times that wide: a lit upper
// half, a shaded lower half, and a rib between them where there is room.
func blade(c *art.Canvas, at art.Point, angle, long, broad float64, tones art.Tones) {
	di, dj := c.Sway(at.X, at.Y, int(angle*9))
	ux, uy := math.Cos(angle), math.Sin(angle)
	top := float64(len(tones) - 1)
	half := long * broad / 2
	for _, p := range c.Scan(at.X-long, at.Y-long, at.X+long, at.Y+long) {
		dx, dy := p.X-at.X, p.Y-at.Y
		along, off := (dx*ux+dy*uy)/long, dx*-uy+dy*ux
		if ux < 0 {
			off = -off
		}
		off += 0.35 * long * along * along * -0.6 // the tip hangs
		wide := half * math.Sin(math.Pi*math.Pow(art.Clamp(along), 0.75))
		if along < 0 || along > 1 || math.Abs(off) > max(wide, 0.5/c.Scale()) {
			continue
		}
		level := top * (0.72 - 0.42*off/half)
		if off > 0 {
			level -= 0.6
		}
		if math.Abs(off) < 0.4/c.Scale() && c.Scale() > 2.5 && along < 0.85 {
			level = top
		}
		c.Put(p.I+di, p.J+dj, tones, max(0, level))
	}
}

// staked paints the bamboo cane behind the whip, jointed every few units.
func staked(c *art.Canvas, tall float64) {
	c.Block(art.Block{X0: 25.2, Y0: soilY - tall - 0.6, X1: 25.2 + max(0.5, 1/c.Scale()), Y1: soilY + 0.4, Tones: cane, Face: func(_, y, _ float64) float64 {
		if math.Mod(y+40, 3.4) < 1/c.Scale() {
			return -1.4
		}
		return 0.4
	}})
}

// ties paints the twine that holds the whip to its cane.
func ties(c *art.Canvas, stem art.Path) {
	for _, share := range []float64{0.3, 0.68} {
		at := stem.Along(share)
		c.Block(art.Block{X0: at.X - 0.5, Y0: at.Y, X1: 26, Y1: at.Y + max(0.4, 1/c.Scale()), Tones: rope[1:]})
	}
}
