package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// celadon is the pot's glaze, from the pooled blue-green to its glint.
	celadon = art.Tones{0x1f3a48, 0x2f5a64, 0x4a8683, 0x74b3a0, 0xa9d9bc, 0xe8f8de}
	// soilTones are the potting grit.
	soilTones = art.Tones{0x1c1420, 0x33232a, 0x523a32, 0x7a5a44}
	// plastic is the nursery pot.
	plastic = art.Tones{0x1e2230, 0x333a4a, 0x515c6c, 0x7d8c98, 0xb4c2c6}
	// label is the nursery's name tag.
	label = art.Tones{0xa9a3b4, 0xdedad6, 0xfffdf2}
	// rosewood is the carved stand.
	rosewood = art.Tones{0x1d0f1c, 0x3a1826, 0x632a30, 0x91483c, 0xc47d58}
	// violet is the flower planted for the show, and iron the little dish it grows in.
	violet = art.Tones{0x4a3a86, 0x7a68c0, 0xb8a8ec}
	iron   = art.Tones{0x1a1a28, 0x343a4c, 0x5c6878, 0x9aa8b0}
	// mossTones are cushion moss, from deep shade to the tips the sun catches.
	mossTones = art.Tones{0x1f3a34, 0x2f5c3c, 0x518a3e, 0x86b548, 0xc6dc6c}
	// rock is the grey-violet stone set beside the trunk.
	rock = art.Tones{0x35324a, 0x565570, 0x82829a, 0xb3b4be, 0xe2e2da}
)

// nurseryPot paints the plain plastic pot a young tree starts in, its soil, and its name tag.
func nurseryPot(c *art.Canvas, _ float64) {
	c.Cast(24.6, 28.5, 5.4, 0.8)
	c.Turned(art.Turned{X: 24, Y0: soilY, Y1: 28.6, Tones: plastic, Half: func(v float64) float64 {
		if v < 0.24 {
			return 4.7
		}
		return 4.25 - 0.9*v
	}, Glaze: func(u, v, _ float64) float64 {
		switch rib := math.Mod(u*4+8, 1); {
		case v >= 0.24 && v < 0.36:
			return -1.3 // the rim's shadow
		case v < 0.08:
			return 0.7
		case v > 0.36 && rib < 0.2 && c.Scale() > 2:
			return -0.6
		}
		return 0
	}})
	soil(c, 24, 4.3, 0.5)
	tag(c)
}

// tag paints the name tag stuck in the soil.
func tag(c *art.Canvas) {
	c.Block(art.Block{X0: 20.5, Y0: 21.4, X1: 21.9, Y1: 24, Tones: label, Taper: 0.15, Face: func(x, y, _ float64) float64 {
		if c.Scale() > 2 && x > 20.8 && x < 21.6 && math.Mod(y*2.2, 1) < 0.35 && y < 23.2 {
			return -2 // writing
		}
		return 0.8
	}})
}

// soil paints a low mound of grit half units to each side of x, rise units above the rim.
func soil(c *art.Canvas, x, half, rise float64) {
	for _, p := range c.Scan(x-half, soilY-rise-0.6, x+half, soilY) {
		u := (p.X - x) / half
		top := soilY - rise*(1-u*u) - 0.25*art.Noise(p.I, 0, 71)
		if p.Y < top || (p.Y < soilY-0.35*rise && c.Has(p.I, p.J)) {
			continue
		}
		c.Put(p.I, p.J, soilTones, 0.4+2.8*art.Grain(float64(p.I)/1.7, float64(p.J)/1.5, 72)-0.8*u)
	}
}

// soilLip paints soil heaped against the front of what grows from it, from x0 to x1.
func soilLip(c *art.Canvas, x0, x1 float64, salt int) {
	for _, p := range c.Scan(x0, soilY-0.7, x1, soilY+0.1) {
		if p.Y > soilY-0.5*art.Grain(p.X*1.6, 0, salt)-0.1 {
			c.Put(p.I, p.J, soilTones, 0.6+2.4*art.Noise(p.I, p.J, salt))
		}
	}
}

// footY returns the height of the bonsai pot's feet: they rest on the bench, and then on a stand.
func footY(g float64) float64 {
	return 28.6 - art.Steps(g, []art.Step{art.At(art.ShowTree, 0.8)})
}

// potHalf returns half the width of the bonsai pot at its rim.
func potHalf(g float64) float64 {
	return art.Lerp(g, []art.Step{art.At(art.ThickeningTrunk, 10.2), art.At(art.Shaped, 11.4), art.At(art.Mature, 12.2)})
}

// bonsaiPot paints a shallow celadon pot: a rolled rim with the glaze pooled dark beneath it, fine crackle, a window's
// glint, and small feet.
func bonsaiPot(c *art.Canvas, g float64) {
	foot, wide := footY(g), potHalf(g)
	if !art.From(g, art.ShowTree) {
		c.Cast(25, foot, wide*0.95, 0.9)
	}
	for _, x := range []float64{-0.52, 0.52} {
		c.Block(art.Block{X0: 24 + x*wide - 1.5, Y0: foot - 0.8, X1: 24 + x*wide + 1.5, Y1: foot, Tones: celadon[:4], Taper: 0.3, Rounding: 0.3})
	}
	c.Turned(art.Turned{X: 24, Y0: soilY, Y1: foot - 0.4, Tones: celadon, Half: func(v float64) float64 {
		if v < 0.17 {
			return wide
		}
		return wide*0.955 - 0.29*wide*math.Pow((v-0.17)/0.83, 2.2)
	}, Glaze: func(u, v, shade float64) float64 {
		return glaze(c, u, v, shade, wide)
	}})
	soil(c, 24, wide-0.7, 0.9)
}

// glaze returns the tones celadon adds at u across and v down a pot wide units to a side.
func glaze(c *art.Canvas, u, v, shade, wide float64) float64 {
	switch {
	case v < 0.17:
		return 0.6 // the rim, where the glaze runs thin
	case v < 0.3:
		return -1.5 // and pools below it
	case v > 0.9:
		return -0.9
	}
	if window := math.Hypot((u+0.56)/0.05, (v-0.52)/0.17); window < 1 && c.Scale() > 1.4 {
		return 1.6
	}
	if c.Scale() > 3.4 && shade > 0.3 {
		if _, inside := art.Plate(u*wide*0.5, v*4.4*0.6, 73); inside < 0.3/c.Scale() {
			return -0.8
		}
	}
	return 0
}

// stand paints the carved rosewood stand a show tree is set on: a moulded top, an apron cut with clouds, and legs that
// curl out at the foot.
func stand(c *art.Canvas, g float64) {
	if !art.From(g, art.ShowTree) {
		return
	}
	const top, foot, wide = 27.8, 29.8, 13.6
	accent(c)
	c.Cast(25, foot, wide*1.02, 0.8)
	px := 1 / c.Scale()
	c.Block(art.Block{X0: 24 - wide + 1, Y0: top + 0.5, X1: 24 + wide - 1, Y1: top + 1.4, Tones: rosewood, Face: func(x, y, _ float64) float64 {
		cloud := 0.55 // the apron's lower edge, which has room to be cut in clouds only in a big picture
		if c.Scale() > 3.5 {
			cloud = 0.42 + 0.34*math.Cos((x-24)*2*math.Pi/5)
		}
		switch deep := (y - top - 0.5) / 0.9; {
		case deep > cloud+0.35:
			return -9
		case deep > cloud+0.35-px/0.9:
			return 1.2
		}
		return -0.7
	}})
	for _, side := range []float64{-1, 1} {
		x := 24 + side*(wide-1.3)
		leg := art.Spline([]art.Point{{X: x, Y: top + 0.7}, {X: x + side*0.5, Y: top + 1.1}, {X: x + side*0.1, Y: foot - 0.5}, {X: x + side*0.6, Y: foot - 0.25}}, 4)
		c.Stroke(art.Stroke{Path: leg, Width: art.Taper(1.5, 0.6), Tones: rosewood, Salt: 74})
	}
	c.Block(art.Block{X0: 24 - wide, Y0: top, X1: 24 + wide, Y1: top + max(0.6, 2*px), Tones: rosewood, Face: func(x, y, _ float64) float64 {
		if y < top+px {
			return 1.4
		}
		return 1.4*art.Grain(x*0.4, y*3, 75) - 1
	}})
}

// accent paints the companion of a tree on show: a clump of wild violets in an iron dish.
func accent(c *art.Canvas) {
	const x, foot = 43, 29.5
	c.Cast(x+0.4, foot, 2.7, 0.6)
	for k, leaf := range []struct{ angle, long float64 }{{-2.7, 2}, {-0.4, 2.1}, {-2.2, 2.2}, {-0.9, 2.1}, {-1.5, 1.8}} {
		blade(c, art.Point{X: x + 0.2*float64(k-2), Y: foot - 1.2}, leaf.angle, leaf.long, 0.55, mossTones)
	}
	for k, at := range []art.Point{{X: -1.2, Y: -3.6}, {X: 1.1, Y: -3.9}, {X: 0.1, Y: -3}} {
		for _, p := range c.Line(x+0.4*at.X, foot-1.4, x+at.X, foot+at.Y) {
			c.Put(p.X, p.Y, mossTones, 2)
		}
		i, j := c.Cell(x+at.X, foot+at.Y)
		c.Stamp(bloomAt(c.Scale()).marks[k%3], i, j, violet, nil, 1.4)
		if c.Scale() > 2 {
			c.Dab(i, j, plumage['y'])
		}
	}
	c.Turned(art.Turned{X: x, Y0: foot - 1.3, Y1: foot, Tones: iron, Half: func(v float64) float64 { return 1.9 - 0.7*v*v }})
}

// garden paints what grows and gathers on the soil as the tree ages: moss, a stone, violets, and fallen petals.
func garden(c *art.Canvas, g float64) {
	if art.From(g, art.Refined) {
		for k, m := range []struct{ x, rx, ry float64 }{{15.2, 2.6, 0.9}, {32.6, 2.8, 1}, {19, 1.8, 0.6}, {29.4, 1.6, 0.6}} {
			mossAt(c, m.x, soilY-0.4, m.rx, m.ry, 80+k)
		}
	}
	if art.From(g, art.Established) {
		boulder(c)
	}
	if fallen := art.Steps(g, []art.Step{art.At(art.Mature, 0.05), art.At(art.Old, 0.09), art.At(art.Venerable, 0.2)}); fallen > 0 {
		litter(c, soilY-1.4, soilY+0.3, fallen)
		litter(c, footY(g)-0.1, footY(g)+0.2, fallen*0.8)
	}
}

// litter paints fallen petals on what lies between two heights, over a share of it.
func litter(c *art.Canvas, y0, y1, share float64) {
	mark := flips[size(c.Scale())][1]
	share *= min(1, 0.3*c.Scale())
	for _, p := range c.Scan(11, y0, 37, y1) {
		n := art.Noise(p.I, p.J, 87)
		if n > share*(0.4+1.2*art.Grain(p.X/3, p.Y, 88))/(1+float64(size(c.Scale()))) || !c.Has(p.I, p.J) {
			continue
		}
		c.Stamp(mark, p.I, p.J, blossom, nil, 3.6+1.4*n/share)
	}
}

// boulder paints a weathered stone with moss on its shoulder.
func boulder(c *art.Canvas) {
	c.Blob(art.Blob{X: 32.4, Y: 22.6, RX: 2.4, RY: 1.7, Tones: rock, Lump: 0.16, Salt: 81, Where: func(_, y float64) bool { return y < soilY-0.1 }, Skin: func(x, y, _ float64) float64 {
		id, inside := art.Plate(x*0.7+0.3*y, y*0.8, 82)
		if inside < 0.05 {
			return -1.2
		}
		return 1.4 * (art.Noise(id, 1, 83) - 0.5)
	}})
	mossAt(c, 33.2, 21.4, 1.3, 0.5, 84)
	mossAt(c, 33.6, soilY-0.35, 1.7, 0.6, 85)
}

// mossAt paints a cushion of moss heaped from tufts.
func mossAt(c *art.Canvas, x, y, rx, ry float64, salt int) {
	k := kind{tones: mossTones, marks: specks, gap: 1.35, ball: 0.9, ceiling: 4}
	if c.Scale() > 3.5 {
		k.marks, k.gap = dabs, 1.9
	}
	c.Blob(art.Blob{X: x, Y: y, RX: rx, RY: max(ry, 0.7/c.Scale()), Tones: mossTones[:3], Lump: 0.14, Salt: salt, Where: func(_, py float64) bool { return py < soilY }})
	for _, b := range (puff{x: x, y: y, rx: rx, ry: ry * 1.1}).balls(k.ball*min(1, ry), salt) {
		if b.y < soilY-0.3 {
			paintBall(c, b, k, -0.4)
		}
	}
}
