package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The heights a stem stands at in units: a sprout, a seedling, and a sapling.
var stemHeight = []art.Step{art.At(art.Sprout, 1.9), art.At(art.Seedling, 4.2), art.At(art.Sapling, 7.6)}

// infant paints the tree in its nursery pot before it has a trunk: a winged seed on the soil, a sprout with the seed
// still on its tip, a seedling's first star of needles, and a sapling with a second whorl under its bud.
func infant(c *art.Canvas, g float64) {
	bed(c, g)
	if !art.From(g, art.Sprout) {
		seed(c)
		nursery(c)
		return
	}
	tall := art.Steps(g, stemHeight)
	top := art.Point{X: middle + 0.12*tall, Y: 23.6 - tall}
	path := art.Spline([]art.Point{{X: middle, Y: rim}, {X: middle - 0.1*tall, Y: 23.6 - 0.45*tall}, top}, 5)
	stem := greenStem
	if art.From(g, art.Sapling) {
		stem = bark[1:5]
	}
	c.Stroke(art.Stroke{Path: path, Width: art.Taper(0.35+0.05*tall, 0.3), Tones: stem, Salt: 3})
	switch {
	case !art.From(g, art.Seedling):
		star(c, top, 1.7, 5, 0.55, fresh)
		c.Blob(art.Blob{X: top.X + 0.3, Y: top.Y - 1.4, RX: 0.6, RY: 0.75, Tones: rust})
	case !art.From(g, art.Sapling):
		star(c, top, 2.8, 11, 1.5, fresh)
	default:
		star(c, path.Along(0.55), 2.4, 9, 1.75, needles[1:5])
		star(c, top, 3, 13, 1.7, needles[2:6])
		di, dj := c.Sway(top.X, top.Y, 5)
		i, j := c.Cell(top.X, top.Y)
		shoot(c, i+di, j+dj, 1.3)
		label(c)
	}
	nursery(c)
}

// seed paints a pine seed with its papery wing, lying in a furrow.
func seed(c *art.Canvas) {
	paper := art.Tones{0x8d7450, 0xc4a878, 0xe8d5a6}
	c.Polygon(art.Polygon{Points: []art.Point{{X: 23.6, Y: 23.1}, {X: 25.2, Y: 21.5}, {X: 27, Y: 21.1}, {X: 27.2, Y: 21.9}, {X: 25.6, Y: 23.2}}, Tones: paper})
	for _, p := range c.Line(24.4, 22.8, 26.8, 21.5) {
		c.Dim(p.X, p.Y, 1)
	}
	c.Blob(art.Blob{X: 23.2, Y: 23, RX: 1, RY: 0.72, Tones: art.Tones{0x2a1a20, 0x553629, 0x8a5c38, 0xc59358}, Skin: func(x, y, _ float64) float64 {
		return 1.2 * (art.Grain(x*3, y*3, 9) - 0.5)
	}})
}

// star paints a whorl of long needles that spread from a point, count of them, to wide radians either side of
// upright.
func star(c *art.Canvas, at art.Point, long float64, count int, wide float64, tones art.Tones) {
	top := float64(len(tones) - 1)
	di, dj := c.Sway(at.X, at.Y, 5)
	for _, order := range []int{1, 0} { // every second needle lies behind and is darker
		for k := range count {
			if k&1 != order {
				continue
			}
			a := wide * (2*float64(k)/float64(count-1) - 1)
			reach := long * (0.85 + 0.25*art.Noise(k, count, 12))
			line := c.Line(at.X, at.Y, at.X+reach*math.Sin(a), at.Y-reach*math.Cos(a)+0.12*reach*math.Abs(a))
			for n, p := range line {
				level := top*(0.45+0.4*float64(n)/float64(len(line))-0.16*math.Sin(a)) - 1.2*float64(order)
				if len(line) > 5 && n == len(line)-1 {
					level++
				}
				c.Put(p.X+di, p.Y+dj, tones, max(0, level))
			}
		}
	}
}

// label paints the nursery's wooden tag, stuck in the soil.
func label(c *art.Canvas) {
	c.Block(art.Block{X0: 26.9, Y0: 21.2, X1: 28, Y1: rim, Tones: art.Tones{0x6b5138, 0xa88a5e, 0xd9c394, 0xf0e2ba}, Face: func(_, y, _ float64) float64 {
		if y > 21.7 && y < 23 && math.Mod(y*2.2, 1) < 0.5 {
			return -1.6 // writing
		}
		return 0.4
	}})
}

// stake paints the bamboo cane a whip is tied to.
func (t *tree) stake(c *art.Canvas) {
	cane := art.Tones{0x4f4a2e, 0x87804a, 0xbfb56c, 0xe6dd9c}
	c.Stroke(art.Stroke{Path: art.Path{{X: 25.5, Y: rim}, {X: 25.2, Y: 11.6}}, Width: art.Taper(0.55, 0.45), Tones: cane, Bark: func(q art.StrokeCell) float64 {
		if math.Mod(q.U+0.6, 2.7) < 0.35 {
			return -1.5
		}
		return 0
	}})
	for _, f := range []float64{0.3, 0.62} {
		p := t.path.Along(f)
		for _, q := range c.Line(p.X-0.4, p.Y+0.2, 25.6, p.Y-0.2) {
			c.Put(q.X, q.Y, dead, 3)
		}
	}
}
