package maple

import "github.com/KrishRVH/pixel-bonsai/art"

// shoot is the young stem, red where the sun has caught it.
var shoot = art.Tones{0x4a1a2a, 0x7c2b34, 0xb4483c, 0xdc7a54}

// nodes are the pairs of leaves up a young stem: the height of each over the soil, the length of its leaves, and the
// stage it opens at.
var nodes = []struct {
	up, r float64
	born  art.Stage
}{
	{4.4, 2.3, art.Seedling}, {7.4, 2.4, art.Sapling}, {10, 2.2, art.Whip}, {12.4, 1.8, art.Whip},
}

// tall is a young stem's height over the soil.
var tall = []art.Step{art.At(art.Sprout, 2.4), art.At(art.Seedling, 5), art.At(art.Sapling, 8.2), art.At(art.Whip, 13), art.At(art.YoungTree, 13.6)}

// seedling paints the tree before it has branches: a winged seed, a hooked shoot, then a red stem that opens a pair
// of leaves at a time.
func seedling(c *art.Canvas, g float64) {
	switch {
	case art.From(g, art.Seedling):
		stem(c, g)
	case art.From(g, art.Sprout):
		sprout(c, g)
	default:
		samara(c, 23.4, 22.9)
	}
}

// samara paints a maple's winged seed lying at (x, y).
func samara(c *art.Canvas, x, y float64) {
	c.Stroke(art.Stroke{Path: art.Spline([]art.Point{{X: x, Y: y - 0.1}, {X: x + 1.6, Y: y - 1.5}, {X: x + 3.6, Y: y - 1.9}}, 5), Width: func(f float64) float64 { return 0.5 + 0.9*f }, Tones: heartwood, Bark: func(q art.StrokeCell) float64 {
		if q.Across > 0.55 {
			return -1
		}
		return 0
	}})
	c.Blob(art.Blob{X: x, Y: y, RX: 0.85, RY: 0.7, Tones: shoot[:3]})
}

// sprout paints the hooked shoot with its two seed leaves still folded down.
func sprout(c *art.Canvas, g float64) {
	up := 2.2 + 1.2*art.Since(g, art.Sprout, 0.02)
	top := soilY - up
	hook := art.Spline([]art.Point{{X: 23.6, Y: soilY + 0.4}, {X: 23.5, Y: top + 1}, {X: 24.2, Y: top}, {X: 25.1, Y: top + 0.5}}, 5)
	c.Stroke(art.Stroke{Path: hook, Width: art.Taper(0.8, 0.6), Tones: shoot})
	for _, end := range []art.Point{{X: 25, Y: top + 2.6}, {X: 26.8, Y: top + 1.8}} {
		c.Stroke(art.Stroke{Path: art.Path{{X: 25, Y: top + 0.5}, end}, Width: func(f float64) float64 { return 0.5 + 1.6*f*(1-f) + 0.2*f }, Tones: green[1:]})
	}
	samara(c, 21, 22.9)
}

// stem paints a stem with its pairs of leaves, its seed leaves while it is a seedling, and the cane it is tied to as
// a whip.
func stem(c *art.Canvas, g float64) {
	up := art.Lerp(g, tall)
	lean := func(h float64) art.Point { return art.Point{X: 24 + 0.35*art.Wobble(h*0.5, 6), Y: soilY + 0.4 - h} }
	line := art.Spline([]art.Point{lean(0), lean(up * 0.33), lean(up * 0.67), lean(up)}, 8)
	if art.From(g, art.Whip) {
		cane(c, up)
	}
	c.Stroke(art.Stroke{Path: line, Width: art.Taper(0.55+4*g, 0.45), Tones: shoot})
	if !art.From(g, art.Sapling) {
		at := lean(2.2)
		for _, side := range []float64{-1, 1} {
			c.Stroke(art.Stroke{Path: art.Path{at, {X: at.X + side*2.4, Y: at.Y - 0.5}}, Width: func(f float64) float64 { return 0.5 + 1.8*f*(1-f) }, Tones: green[1:]})
		}
	}
	for k, n := range nodes {
		if art.From(g, n.born) {
			pair(c, lean(min(n.up, up)), n.r, k)
		}
	}
	tip := lean(up)
	palm(c, tip.X, tip.Y+0.1, 1.2, 0.1, scarlet, scarlet, 3.4)
}

// pair paints the two leaves of node k on their stalks, the higher ones redder.
func pair(c *art.Canvas, at art.Point, r float64, k int) {
	for _, side := range []float64{1, -1} {
		end := art.Point{X: at.X + side*(1.9-0.2*float64(k)), Y: at.Y - 0.9 + 0.35*side}
		c.Stroke(art.Stroke{Path: art.Path{at, end}, Width: art.Taper(0.2, 0.2), Tones: shoot[1:]})
		inner, level := green, 3.2
		if k > 1 {
			inner = turning
		}
		size := r
		if side > 0 {
			level, size = level-1, 0.86*r
		}
		palm(c, end.X, end.Y, size, side*(1.75-0.25*float64(k)+0.3*art.Noise(k, int(side)+1, 55)), inner, scarlet, level)
	}
}

// cane paints the bamboo a whip is tied to, up units tall, with two ties of straw.
func cane(c *art.Canvas, up float64) {
	c.Stroke(art.Stroke{Path: art.Path{{X: 25.3, Y: soilY + 0.4}, {X: 24.9, Y: soilY - up - 1}}, Width: art.Taper(0.5, 0.45), Tones: bamboo})
	for _, h := range []float64{5.8, 9} {
		c.Block(art.Block{X0: 23.6, Y0: soilY - h, X1: 25.6, Y1: soilY - h + 0.5, Tones: straw})
	}
}
