package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The tones of what the tree stands in, shadow to lit.
var (
	clay     = art.Tones{0x26131b, 0x472222, 0x6a342b, 0x8c4836, 0xae6445, 0xcf8d63, 0xeebb8e} // Tokoname clay, warm red-brown
	bloom    = art.Tones{0x5e4246, 0x8f6f69, 0xbb9f92, 0xd9c6b4}                               // the mineral bloom that creeps up old clay
	plain    = art.Tones{0x20222d, 0x32353f, 0x4a4d54, 0x676a69, 0x8f9187}                     // a plain grey nursery pot
	grit     = art.Tones{0x231820, 0x3f2c2a, 0x64483a, 0x8f6c50, 0xb99672}                     // fired-clay soil
	moss     = art.Tones{0x1a3029, 0x2a4a2f, 0x466a34, 0x6f8d3d, 0xa9bb58}
	stone    = art.Tones{0x1f2029, 0x343740, 0x51555d, 0x74787a, 0x9d9d91, 0xcbc7b2} // a weathered stone
	rosewood = art.Tones{0x180e18, 0x2f1a22, 0x4b2a2b, 0x71432f, 0xa06b43}           // the carved stand
)

// The rim of the pots, and the bonsai pot's outline: its left and right edges at the lip, and its foot.
const (
	rim      = 24.2
	potLeft  = 11.9
	potRight = 36.1
	potFoot  = 28.6
)

// bed paints the soil behind the pot's rim, and the stone and the moss on it, for the trunk to stand in front of.
func bed(c *art.Canvas, g float64) {
	if !art.From(g, art.ThickeningTrunk) {
		soilBed(c, 19.4, 28.6)
		return
	}
	soilBed(c, 12.8, 35.2)
	if art.From(g, art.Established) {
		rock(c)
	}
	if art.From(g, art.Refined) {
		for k, x := range []float64{26.2, 28.6, 31.2, 33.4} {
			cushionMoss(c, x, 24, 1.8, 0.9+0.25*float64(k&1), k)
		}
	}
}

// ground paints the pot the trunk stands in and what the pot stands on, over the trunk's foot.
func ground(c *art.Canvas, g float64) {
	if !art.From(g, art.ThickeningTrunk) {
		nursery(c)
		return
	}
	if art.From(g, art.Refined) {
		for k, x := range []float64{13.7, 17.6, 24.4} {
			cushionMoss(c, x, 24.3, 1.5-0.25*float64(k), 0.6, 20+k)
		}
	}
	if art.From(g, art.ShowTree) {
		c.Cast(24.5, 29.5, 22, 1.3)
		stand(c)
	} else {
		c.Cast(24.6, 28.5, 14.5, 1.3)
	}
	pot(c, g)
}

// nursery paints the plain round pot a young tree is raised in.
func nursery(c *art.Canvas) {
	c.Cast(24.5, 28.5, 6.4, 1.1)
	c.Turned(art.Turned{X: middle, Y0: rim, Y1: potFoot, Half: func(v float64) float64 {
		if v < 0.24 {
			return 5.4
		}
		return 4.8 - 1.05*v
	}, Tones: plain, Jitter: art.NoJitter, Glaze: func(u, v, shade float64) float64 {
		level := 0.9 - 2.6*math.Max(0, u+0.15) - plain.Level(shade) + 2.1 // lit from the side in upright bands
		switch {
		case v < 0.08:
			return level + 1.1
		case v < 0.24:
			return level + 0.3
		case v < 0.33:
			return level - 1.5
		}
		return level + 0.5*math.Sin(v*27+0.6*u) // the potter's rings
	}})
}

// soilBed paints a mound of gritty soil from x0 to x1 behind a pot's rim.
func soilBed(c *art.Canvas, x0, x1 float64) {
	size := max(1.7, 0.45*c.Scale())
	for _, p := range c.Scan(x0, 23, x1, rim+0.3) {
		u := 2*(p.X-x0)/(x1-x0) - 1
		if p.Y >= 23.3+0.8*u*u*u*u+0.25*art.Grain(p.X*1.7, 0, 21) {
			c.Put(p.I, p.J, grit, grit.Level(0.1+0.75*art.Grain(p.X*size, p.Y*size, 22)))
		}
	}
}

// cushionMoss paints a cushion of moss.
func cushionMoss(c *art.Canvas, x, y, rx, ry float64, salt int) {
	dots := []art.Stamp{art.NewStamp("#"), art.NewStamp("+#"), art.NewStamp("+", "#")}
	c.Clump(art.Clump{X: x, Y: y, RX: rx, RY: ry, Salt: 300 + salt}, art.Foliage{Tones: moss, Leaves: dots, Gap: 2.3, Loose: 0.2, Mottle: 0.5, Fill: 0.75, Body: 0.7})
}

// rock paints a weathered stone on the soil, cut in facets, with moss on its shoulder.
func rock(c *art.Canvas) {
	c.Blob(art.Blob{
		X: 15.2, Y: 23, RX: 2.3, RY: 2.5, Tones: stone, Lump: 0.14, Salt: 6,
		Where: func(_, y float64) bool { return y < rim+0.2 },
		Skin: func(x, y, _ float64) float64 {
			id, inside := art.Plate(x*0.75+0.3*y, y*0.8, 31)
			if inside < 0.35/c.Scale() {
				return -1.5
			}
			return 2 * (art.Noise(id, 3, 31) - 0.6)
		},
	})
	cushionMoss(c, 16, 20.9, 1.2, 0.5, 15)
	cushionMoss(c, 13.6, 24, 1.3, 0.8, 16)
}

// A mark says how a place on the pot is shaped: tones added to the face there, and whether there is clay at all.
type mark func(x, y float64) (lift float64, on bool)

// clayFace paints a face of the pot from its left to its right edge: rounded a little at both ends, streaked by the
// potter's knife, and with bloom over its lowest part once the pot is old.
func clayFace(c *art.Canvas, x0, y0, x1, y1, taper, age float64, m mark) {
	for _, p := range c.Scan(x0, y0, x1, y1) {
		inset := taper * (p.Y - y0) / (y1 - y0)
		u := (p.X - x0 - inset) / (x1 - x0 - 2*inset)
		if u < 0 || u >= 1 || p.Y < y0 || p.Y >= y1 {
			continue
		}
		lift, on := m(p.X, p.Y)
		if !on {
			continue
		}
		level := lift + 3.9 - 1.9*u - 1.6*art.Smooth((u-0.93)*14) + 0.7*art.Smooth((0.03-u)*30)
		level += 0.9 * (art.Grain(p.X*0.8, p.Y*3.2, 501) - 0.5)
		if age > 0 && art.Grain(p.X*1.5, p.Y*1.9, 502) > 1.12-0.5*age*(p.Y-rim)/(potFoot-rim) {
			c.Put(p.I, p.J, bloom, max(0, level-1.2))
			continue
		}
		c.Put(p.I, p.J, clay, max(0, level))
	}
}

// pot paints the Tokoname pot: a rectangle with a rolled lip, a framed panel of carved waves, and cloud feet.
func pot(c *art.Canvas, g float64) {
	line := 1 / c.Scale()
	age := art.Lerp(g, []art.Step{art.At(art.Refined, 0), art.At(art.Mature, 0.7), art.At(art.Venerable, 1.05)})
	feet(c, age)
	clayFace(c, potLeft+0.8, 24.9, potRight-0.8, 27.75, 0.7, age, func(x, y float64) (float64, bool) {
		switch {
		case y < 25.15+line: // the lip's shadow
			return -1.7, true
		case y > 27.75-line:
			return -1.2, true
		}
		return panel(c, x, y), true
	})
	clayFace(c, potLeft, rim, potRight, 25.1, 0, 0, func(_, y float64) (float64, bool) {
		switch {
		case y < rim+max(line, 0.25):
			return 1.3, true
		case y > 25.1-line:
			return -1.2, true
		}
		return 0, true
	})
}

// The carved panel on the pot's face.
const (
	panelLeft  = 15
	panelRight = 33
	panelTop   = 25.6
	panelFoot  = 27.35
)

// Waves are one length of the running scroll carved in the panel, drawn by hand for large and middling pictures: '+' for
// a ridge that catches the light, '-' for a cut, and '.' for the ground between.
var (
	largeWaves = []string{
		"...+++......",
		".++---++....",
		"+--.++--+..+",
		"+-.+--+-+-+-",
		"+-.+-.-+-+-.",
		"-+--+++-+-..",
		"--+++---....",
	}
	smallWaves = []string{
		".++...",
		"+--+.+",
		"+-+-+-",
		"-++--.",
	}
)

// panel returns the relief of the pot's face: a sunken frame round a running scroll of waves. A small picture has none.
func panel(c *art.Canvas, x, y float64) float64 {
	line := 1 / c.Scale()
	if x < panelLeft || x > panelRight || y < panelTop || y > panelFoot || c.Scale() < 1.75 {
		return 0
	}
	switch {
	case y < panelTop+line || x < panelLeft+line:
		return -1.6
	case y > panelFoot-line || x > panelRight-line:
		return 1.1
	}
	waves := smallWaves
	if c.Scale() >= 3.8 {
		waves = largeWaves
	}
	i, j := c.Cell(x-panelLeft, y-panelTop)
	if j < 1 || j > len(waves) {
		return -0.5
	}
	switch row := waves[j-1]; row[max(0, i-1)%len(row)] {
	case '+':
		return 0.9
	case '-':
		return -1.4
	}
	return -0.4
}

// feet paints the pot's cloud feet, each a scroll that steps up toward the middle.
func feet(c *art.Canvas, age float64) {
	const wide = 4.0
	line := 1 / c.Scale()
	for _, left := range []float64{potLeft + 1.6, potRight - 1.6 - wide} {
		clayFace(c, left, 27.6, left+wide, potFoot, 0, age, func(x, y float64) (float64, bool) {
			in := x - left
			dim := 0.0
			if left > middle {
				in, dim = left+wide-x, -1.3
			}
			drop := footDrop(in)
			switch {
			case y > drop:
				return 0, false
			case y > drop-line || (in > 1.9 && in < 1.9+line):
				return dim - 1.4, true
			}
			return dim, true
		})
	}
}

// footDrop returns how low a cloud foot hangs at a distance in from its outer edge.
func footDrop(in float64) float64 {
	switch {
	case in < 1.9:
		return potFoot
	case in < 2.9:
		return potFoot - 0.35
	}
	return potFoot - 0.65
}

// stand paints the carved display stand: a slab with a lit edge, an apron cut through with a row of slots, and
// feet that curl in under it.
func stand(c *art.Canvas) {
	line := 1 / c.Scale()
	for _, p := range c.Scan(4.4, potFoot-0.1, 44.6, 30) {
		in := min(p.X-4.4, 44.6-p.X)
		level := 2.4 - 0.03*(p.X-4.4) + 1.3*(art.Grain(p.X*0.5, p.Y*5, 511)-0.5)
		switch {
		case in < 0:
			continue
		case p.Y < potFoot-0.1+line:
			level += 1.4
		case p.Y < 29:
		case p.Y < 29+line:
			level = 0
		case p.Y < 29.45 && in > 1:
			if lace := math.Mod(p.X+40, 1.6); lace > 0.5 && lace < 1.1 && c.Scale() > 2 {
				level = 0
			}
		case in > 0.6+0.9*(p.Y-29.4)/0.6 && in < 3.9-0.9*(p.Y-29.4)/0.6:
			level--
		default:
			continue
		}
		c.Put(p.I, p.J, rosewood, max(0, level))
	}
}
