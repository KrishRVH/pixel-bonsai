package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// moss is a warm olive green.
	moss = art.Tones{0x26301c, 0x3d5220, 0x627c28, 0x93a836, 0xc9cf5c}
	// stone is a blue-gray river rock.
	stone = art.Tones{0x1f2136, 0x343a52, 0x515a70, 0x7a8390, 0xa9aeae, 0xd6d3c4}
	// bamboo and straw make the prop, and straw the rope.
	bamboo = art.Tones{0x4a4020, 0x7a6a2c, 0xb09a48, 0xddcb7c}
	straw  = art.Tones{0x5e4322, 0x95702f, 0xcaa24c, 0xf0d58c}
	// paper is the white of the rope's streamers and the pot's label.
	paper = art.Tones{0x9a94a8, 0xd9d2cc, 0xfffdf2}
)

// ground paints what lies on the soil round the trunk: the rock and the roots that grip it, and moss.
func (t tree) ground(c *art.Canvas) {
	if art.From(t.g, art.Established) {
		t.rock(c)
	}
	if art.From(t.g, art.Shaped) {
		t.mosses(c)
	}
}

// rock paints a river stone at the trunk's right with two roots grown over it.
func (t tree) rock(c *art.Canvas) {
	const x, y = 31, 22.5
	c.Blob(art.Blob{X: x, Y: y, RX: 3.9, RY: 2.5, Tones: stone, Lump: 0.1, Salt: 12, Skin: func(px, py, _ float64) float64 {
		id, in := art.Plate(px*0.55, py*0.7, 14)
		tones := 0.2 + 1.8*(art.Noise(id, 0, 15)-0.5)
		if in < 0.07 {
			tones -= 1.4
		}
		return tones
	}})
	foot := t.spine[0].X
	grown := t.girth / 6
	for k, points := range [][]art.Point{
		{{X: foot + 1.6*grown, Y: soilY - 3*grown}, {X: 29.2, Y: 20.6}, {X: 31.8, Y: 20.9}, {X: 33.6, Y: 22.6}, {X: 34, Y: 24}},
		{{X: foot + 1.4*grown, Y: soilY - 2*grown}, {X: 28.6, Y: 21.5}, {X: 30.2, Y: 22.6}, {X: 30.6, Y: 24.2}},
	} {
		laid(c, art.Spline(points, 6), art.Taper(1.7*grown, 0.55), 80+k)
	}
}

// mosses paints moss: at the trunk's foot from Shaped, in cushions over the soil from Refined, and up the bark of an
// old tree.
func (t tree) mosses(c *art.Canvas) {
	f := art.Foliage{Tones: moss, Leaves: specks, Gap: 1.7, Mottle: 0.7, Body: 0.75, Loose: 0.3}
	cushions := []art.Clump{{X: 20.2, Y: 23.6, RX: 1.6, RY: 0.8, Salt: 1}, {X: 28.2, Y: 23.7, RX: 1.3, RY: 0.7, Salt: 2}}
	if art.From(t.g, art.Refined) {
		cushions = append(cushions,
			art.Clump{X: 13.4, Y: 23.9, RX: 1.7, RY: 0.8, Salt: 3}, art.Clump{X: 15.8, Y: 23.7, RX: 2.2, RY: 1.2, Salt: 4},
			art.Clump{X: 18.4, Y: 23.9, RX: 1.7, RY: 0.8, Salt: 5}, art.Clump{X: 34.8, Y: 23.8, RX: 1.6, RY: 0.9, Salt: 6})
	}
	for _, k := range cushions {
		c.Clump(k, f)
	}
	if !art.From(t.g, art.Established) {
		return
	}
	// Moss creeps up the shaded side of the roots in flecks that thin out as they climb.
	climb := 0.7 + 1.8*art.Since(t.g, art.Established, 0.3)
	foot := t.spine[0].X
	for _, s := range c.Scan(foot-8, soilY-climb-0.6, foot+4, rimY) {
		up := (soilY + 0.5 - s.Y) / climb
		if c.Has(s.I, s.J) && art.Grain(s.X*1.9, s.Y*2.6, 22) > 0.5+0.42*up && up < 1 {
			c.Put(s.I, s.J, moss, moss.Level(0.72-0.05*(s.X-foot+4)+0.8*(art.Grain(s.X*3.1, s.Y*3.1, 23)-0.5)))
		}
	}
}

// fallen are leaves come to rest on the moss, the rim, and the stand, a few from Old on and all of them at Venerable.
var fallen = []art.Point{
	{X: 16.2, Y: 23},
	{X: 33.8, Y: 23.2},
	{X: 20.4, Y: 23.5},
	{X: 13, Y: 28.1},
	{X: 35.6, Y: 28},
	{X: 28.8, Y: 23.6},
	{X: 14.2, Y: 23.6},
	{X: 18, Y: 23.3},
	{X: 30.6, Y: 20.4},
	{X: 36, Y: 23.9},
	{X: 11.2, Y: 28.4},
	{X: 15.4, Y: 28.5},
	{X: 33.2, Y: 28.5},
	{X: 37.4, Y: 28.3},
	{X: 12, Y: 24},
	{X: 24.6, Y: 28.4},
	{X: 22.8, Y: 23.7},
	{X: 31.8, Y: 23.7},
}

// litter paints the fallen leaves.
func litter(c *art.Canvas, g float64) {
	n := 0
	switch {
	case art.From(g, art.Venerable):
		n = len(fallen)
	case art.From(g, art.Old):
		n = 6
	}
	flat := leafage(c, nil).Leaves
	if c.Scale() < 1.4 {
		n, flat = n/3, specks[:1]
	}
	for k, p := range fallen[:n] {
		tones := []art.Tones{scarlet, amber, crimson}[int(art.Noise(k, 1, 51)*3)]
		i, j := c.Cell(p.X, p.Y)
		c.Stamp(flat[k%len(flat)], i, j, tones, nil, 2.6+2.6*art.Noise(k, 2, 51))
	}
}

// rope paints the straw rope tied round a tree that has grown sacred, with its folded paper streamers.
func (t tree) rope(c *art.Canvas) {
	if !art.From(t.g, art.Venerable) {
		return
	}
	at := t.spine.Along(0.35)
	half := t.width()(0.35)/2 + 0.25
	line := art.Spline([]art.Point{{X: at.X - half, Y: at.Y - 0.3}, {X: at.X - 0.1, Y: at.Y + 0.75}, {X: at.X + half, Y: at.Y + 0.35}}, 8)
	c.Shadow(at.X+0.2, at.Y+1.7, half, 1.7, 1.3, 7)
	c.Stroke(art.Stroke{Path: line, Width: func(f float64) float64 { return 0.55 + 0.7*f*(1-f)*2 }, Tones: straw, Jitter: art.NoJitter, Bark: func(q art.StrokeCell) float64 {
		if twist := (q.U + 0.5*q.Across*q.Half) / 0.7; c.Scale() >= 2 && twist-math.Floor(twist) < 0.35 {
			return -1.5
		}
		return 0.2
	}})
	hang := []float64{0.14, 0.46, 0.8}
	if c.Scale() < 2 {
		hang = []float64{0.45} // a small picture has room for one
	}
	for _, f := range hang {
		p := line.Along(f)
		di, _ := c.Sway(p.X, p.Y, 5)
		i, j := c.Cell(p.X, p.Y+0.4)
		streamer(c, i, j, di)
	}
}

// streamer paints a folded white paper hanging from pixel (i, j) in three slanting folds, its lower ones blown di
// pixels, with its shadow on the bark to its lower right.
func streamer(c *art.Canvas, i, j, di int) {
	fold := max(1, int(c.Scale()*0.6))
	for _, shadow := range []bool{true, false} {
		for row := range 3 * fold {
			x, y := i+row%fold+di*row/(2*fold), j+row
			for dx := range fold {
				if shadow {
					c.Dim(x+dx+1, y+1, 1.8)
				} else {
					c.Put(x+dx, y, paper, 2-float64(row/fold%2))
				}
			}
		}
	}
}
