package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// clay is the plain training pot.
	clay = art.Tones{0x35202a, 0x593434, 0x864f3e, 0xb07452, 0xd6a077}
	// cream is the bonsai pot's glaze, tea brown where it is stained.
	cream = art.Tones{0x4b3230, 0x7f6047, 0xb39a74, 0xd9c79f, 0xf0e5c6, 0xfefae8}
	// iron is the pot's rim, where the glaze burned off.
	iron = art.Tones{0x1f161c, 0x38282a, 0x5c4238, 0x8d6a50}
	// soil is dark akadama.
	soil = art.Tones{0x1e1519, 0x35231f, 0x563a2a, 0x7d583a}
	// rosewood is the carved stand.
	rosewood = art.Tones{0x180d15, 0x2f1819, 0x51291f, 0x7d432a, 0xad6b3e}
)

// vessel paints the shadow on the floor, the stand once there is one, the pot of the tree's age, and its soil.
func vessel(c *art.Canvas, g float64) {
	switch {
	case art.From(g, art.ShowTree):
		c.Cast(24.6, 29.6, 17, 1)
		stand(c)
	case art.From(g, art.ThickeningTrunk):
		c.Cast(24.6, 28.7, 13.5, 1)
	default:
		c.Cast(24.4, 28.7, 7.4, 0.9)
		training(c)
		return
	}
	bonsaiPot(c)
}

// training paints a plain clay pot, lipped and tapering, with a label stuck in its soil.
func training(c *art.Canvas) {
	c.Turned(art.Turned{X: 24, Y0: 23.6, Y1: 28.6, Tones: clay, Half: func(v float64) float64 {
		if v < 0.24 {
			return 6
		}
		return 5.5 - 1.5*v
	}, Glaze: func(u, v, _ float64) float64 {
		tones := 0.5 * (art.Grain(u*4, v*9, 37) - 0.5)
		if v > 0.24 && v < 0.36 {
			tones -= 1.3
		}
		return tones
	}})
	earth(c, 5.5, 0.6)
	c.Block(art.Block{X0: 27.2, Y0: 21, X1: 28.3, Y1: 23.7, Tones: paper})
}

// bonsaiPot paints a shallow oval pot: an iron-dark rim, a cream glaze crazed all over, and a foot stained by tea.
func bonsaiPot(c *art.Canvas) {
	c.Turned(art.Turned{X: 24, Y0: 24.4, Y1: 28.1, Tones: cream, Half: func(v float64) float64 {
		return 12.4 - 3.4*math.Pow(v, 2.4)
	}, Glaze: glaze(c)})
	for _, x := range []float64{17.4, 30.6} {
		c.Block(art.Block{X0: x - 1.7, Y0: 27.9, X1: x + 1.7, Y1: 28.7, Tones: cream[:3], Taper: 0.5})
	}
	c.Turned(art.Turned{X: 24, Y0: 23.8, Y1: 24.7, Tones: iron, Half: func(v float64) float64 { return 13 - 0.5*v }, Glaze: func(u, v, _ float64) float64 {
		return 0.9 - 1.6*v + 1.3*(art.Grain(u*11, v*2, 38)-0.5)
	}})
	earth(c, 12.4, 0.9)
}

// glaze returns the pot's glaze: a shadow under the rim, the window's reflection, the stain at the foot, and on a
// larger canvas a fine net of cracks that tea has darkened.
func glaze(c *art.Canvas) func(u, v, shade float64) float64 {
	return func(u, v, _ float64) float64 {
		tones := -0.9
		if v < 0.16 {
			tones -= 1.4
		}
		tones -= 2.2 * art.Smooth((v-0.6+0.22*(art.Grain(u*8, 1, 31)-0.5))*2.4)
		if pane := u + 0.62 + 0.12*v; v > 0.27 && v < 0.56 && (math.Abs(pane) < 0.045 || math.Abs(pane-0.09) < 0.02) {
			tones += 1.6
		}
		if c.Scale() >= 2.5 {
			if _, in := art.Plate(math.Asin(u)*4+0.6*art.Grain(u*7, v*4, 32), v*2.1, 33); in < 0.028 && art.Grain(u*9, v*6, 36) > 0.4 {
				tones -= 0.8
			}
		}
		return tones
	}
}

// earth paints the soil, half units wide either side and mounded high units over the rim.
func earth(c *art.Canvas, half, high float64) {
	for _, s := range c.Scan(24-half, 22.4, 24+half, rimY) {
		nx := (s.X - 24) / half
		if s.Y > 23.9-high*(1-nx*nx) {
			c.Put(s.I, s.J, soil, soil.Level(0.3+0.6*art.Grain(s.X*1.4, s.Y*2, 35)-0.15*nx))
		}
	}
}

// stand paints a carved rosewood stand: a slab with a lit edge, an apron cut through with scrolls, and curled feet.
func stand(c *art.Canvas) {
	for _, x := range []float64{11, 37} {
		out := math.Copysign(0.9, x-24)
		c.Stroke(art.Stroke{Path: art.Spline([]art.Point{{X: x - out*0.6, Y: 28.8}, {X: x - out*0.2, Y: 29.3}, {X: x + out, Y: 29.7}}, 4), Width: art.Taper(1.3, 0.6), Tones: rosewood})
	}
	c.Block(art.Block{X0: 11.4, Y0: 28.8, X1: 36.6, Y1: 29.5, Tones: rosewood[:4], Face: func(x, y, _ float64) float64 {
		wave := math.Abs(x-24) - 4*math.Floor(math.Abs(x-24)/4)
		switch under := y - 29.05 - 0.25*math.Abs(wave-2); {
		case math.Abs(wave-2) < 0.9 && under > 0.1:
			return -9
		case math.Abs(wave-2) < 1.1 && under > -0.12:
			return 1.8
		}
		return 0.2
	}})
	c.Block(art.Block{X0: 9.6, Y0: 28.1, X1: 38.4, Y1: 28.9, Tones: rosewood[1:], Rounding: 0.2, Face: func(x, y, _ float64) float64 {
		if y < 28.1+1/c.Scale() {
			return 0.9
		}
		return 1.2 * (art.Grain(x*0.5, y*3, 39) - 0.55)
	}})
}
