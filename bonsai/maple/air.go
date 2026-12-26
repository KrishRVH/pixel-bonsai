package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// shedding is how many leaves are in the air.
var shedding = []art.Step{art.At(art.Shaped, 1), art.At(art.Ramified, 2), art.At(art.Mature, 3), art.At(art.Old, 5), art.At(art.Ancient, 6), art.At(art.Venerable, 9)}

// spins are the frames of a falling leaf at each size as it turns: flat to us, three-quarter, edge on, and its back.
var spins = [3][4]art.Stamp{
	{art.NewStamp("#"), art.NewStamp("#+"), art.NewStamp("#"), art.NewStamp("-", "#")},
	{art.NewStamp("#+#", ".#."), art.NewStamp(".+", "##"), art.NewStamp("-#"), art.NewStamp("-.", "##")},
	{
		art.NewStamp("..+..", "#.#.#", ".#+#.", ".#.#."),
		art.NewStamp(".+#.", "+##.", ".##-", ".-.."),
		art.NewStamp("..+", ".#.", "#-."),
		art.NewStamp(".-#..", "--#-.", ".-##-", "..-.."),
	},
}

// air paints what moves around the tree: falling leaves, motes in low sun, embers after dark, and the cat.
func air(c *art.Canvas, g float64, sky art.Sky) {
	if art.From(g, art.ShowTree) {
		visitor(c)
	}
	if sky.Dark > 0.5 {
		embers(c, sky.Dark)
	} else if low := lowSun(sky.Hour); low > 0 {
		motes(c, low)
	}
	falling(c, int(art.Steps(g, shedding)+0.5))
}

// falling paints n leaves that spin down from the crown and lie on the floor a while.
func falling(c *art.Canvas, n int) {
	size := 2
	switch s := c.Scale(); {
	case s < 1.4:
		size = 0
	case s < 2.6:
		size = 1
	}
	for k := range n {
		d := art.Drift{
			X: 3 + 34*math.Mod(float64(k)*0.618+0.1, 1), Y: 6 + 11*art.Noise(k, 1, 91), Floor: 29.1 + 0.4*art.Noise(k, 2, 91),
			Speed: 1.9 + 0.9*art.Noise(k, 3, 91), Wander: 1.5, Rest: 2 + 5*float64(k%3), Salt: 700 + k,
		}
		at, turn, landed := d.Fall(c.Moment())
		frame, level := int(math.Floor(turn*4))&3, 4.0
		if landed {
			frame, level = 0, 3
		}
		i, j := c.Cell(at.X, at.Y)
		c.Stamp(spins[size][frame], i, j, []art.Tones{scarlet, amber, crimson}[k%3], nil, level)
	}
}

// lowSun returns how low and golden the sun stands at an hour, 0 when it is high or down.
func lowSun(hour float64) float64 {
	return art.Clamp(1 - math.Min(math.Abs(hour-6.8), math.Abs(hour-17.4))/1.3)
}

// motes paints specks of dust that the low sun lights as they drift.
func motes(c *art.Canvas, low float64) {
	x0, _, x1, _ := c.Bounds()
	t := c.Moment().T
	for k := range 14 {
		n := func(salt int) float64 { return art.Noise(k, salt, 93) }
		wide := x1 - x0
		x := x0 + math.Mod(n(1)*wide+t*(0.25+0.3*n(2)), wide)
		y := 8 + 18*n(3) + 0.9*math.Sin(t*0.4+6*n(4))
		if bright := low * (0.5 + 0.5*math.Sin(t*0.9+6*n(5))); bright > 0.35 {
			i, j := c.Cell(x, y)
			c.Glaze(i, j, 0xfff0b0, 0.9*bright)
		}
	}
}

// embers paints sparks of lantern light that rise and fade.
func embers(c *art.Canvas, dark float64) {
	t := c.Moment().T
	for k := range 9 {
		n := func(salt int) float64 { return art.Noise(k, salt, 95) }
		life := math.Mod(t/(9+5*n(1))+n(2), 1)
		x := -6 + 58*n(3) + 1.6*math.Sin(life*5+6*n(4)) + 2*life
		i, j := c.Cell(x, 25.5-13*life)
		if life > 0.85 {
			continue
		}
		c.Shine(i, j, art.Mix(0xffd27a, 0xb8482c, life))
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			c.Glaze(i+d[0], j+d[1], 0xff8a3a, 0.45*dark*(1-life))
		}
	}
}
