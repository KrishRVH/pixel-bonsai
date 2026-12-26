package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// air paints what moves round the tree: glints on the water, cranes far off by day, stars after dark, a dry needle or
// two from an old tree, and the turtle. What belongs to the coast is laid as light over pixels the tree left open, so it
// shows only where there is a coast.
func air(c *art.Canvas, g float64, sky art.Sky) {
	glints(c, sky)
	if sky.Dark > 0.5 {
		twinkle(c, sky)
	} else {
		cranes(c, sky)
	}
	if art.From(g, art.ShowTree) {
		turtle(c, sky)
	}
	if art.From(g, art.Old) {
		needlefall(c, g)
	}
}

// overlay lays a color on the backdrop at pixel (i, j), unless the tree stands before it.
func overlay(c *art.Canvas, i, j int, col art.Color, strength float64) {
	if !c.Has(i, j) {
		c.Glaze(i, j, col, strength)
	}
}

// A wink is a point of light that opens and closes once a cycle, somewhere else each time.
type wink struct {
	k, round int
	share    float64 // how far open it is, 0 to 1
}

// winkAt returns the kth of a set of winks, each open for a little of its cycle, period seconds long or so.
func winkAt(k int, t, period, open float64, salt int) wink {
	cycle := period * (0.8 + 0.5*art.Noise(k, 1, salt))
	at := t/cycle + art.Noise(k, 2, salt)
	in := (at - math.Floor(at)) * cycle / open
	if in > 1 {
		return wink{k: k}
	}
	return wink{k, int(math.Floor(at)), math.Sin(math.Pi * in)}
}

// glints paints the water flashing here and there, most of all under the sun or the moon.
func glints(c *art.Canvas, sky art.Sky) {
	const salt = 681
	x0, _, x1, _ := c.Bounds()
	l := lampAt(c, sky)
	col := art.Mix(l.glow, 0xffffff, 0.65)
	for k := range 5 + int((x1-x0)/9) {
		w := winkAt(k, c.Moment().T, 4.5, 0.7, salt)
		if w.share == 0 {
			continue
		}
		deep := 0.08 + 0.85*art.Noise(k, w.round, salt+1)
		x := x0 + (x1-x0)*art.Noise(k, w.round, salt+2)
		if k%2 == 0 {
			x = l.x + (x-(x0+x1)/2)*0.1*(1+2*deep)
		}
		i, j := c.Cell(x, horizon+deep*(terrace-horizon))
		overlay(c, i, j, col, w.share)
		if reach := int(1.2 * c.Scale() * deep); w.share > 0.6 {
			for d := 1; d <= max(1, reach); d++ {
				overlay(c, i-d, j, col, 0.55)
				overlay(c, i+d, j, col, 0.55)
			}
		}
	}
}

// twinkle paints stars that brighten for a moment, with faint rays at their brightest.
func twinkle(c *art.Canvas, sky art.Sky) {
	const salt = 691
	x0, y0, x1, _ := c.Bounds()
	for k := range 7 + int((x1-x0)/8) {
		w := winkAt(k, c.Moment().T, 6, 1.6, salt)
		if w.share == 0 {
			continue
		}
		i, j := c.Cell(x0+(x1-x0)*art.Noise(k, 3, salt), y0+(horizon-6-y0)*art.Noise(k, 4, salt))
		overlay(c, i, j, 0xfff3d6, w.share*sky.Dark)
		if w.share > 0.75 {
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				overlay(c, i+d[0], j+d[1], 0xbfc8ff, 0.35)
			}
		}
	}
}

// The wing beats of a crane far off, in pixels from its body, small and large: wings up, level, and down.
var (
	smallCrane = [][][2]int{{{-1, -1}, {0, 0}, {1, -1}}, {{-1, 0}, {0, 0}, {1, 0}}, {{-1, 1}, {0, 0}, {1, 1}}}
	largeCrane = [][][2]int{
		{{-2, -2}, {-1, -1}, {0, 0}, {1, -1}, {2, -2}, {1, 0}, {2, 0}, {-1, 0}},
		{{-3, 0}, {-2, -1}, {-1, -1}, {0, 0}, {1, -1}, {2, -1}, {3, 0}, {1, 0}, {2, 0}},
		{{-2, 1}, {-1, 0}, {0, 0}, {1, 0}, {2, 1}, {-2, 2}, {2, 0}},
	}
)

// cranes paints a line of cranes that crosses the sky now and then, the leader first, each beat a little after the one
// ahead.
func cranes(c *art.Canvas, sky art.Sky) {
	const every, speed, start = 84.0, 1.5, 4.5 // seconds between flights, units a second, and where the first one is
	x0, y0, x1, _ := c.Bounds()
	t := c.Moment().T
	enter := x0 - 3
	x := enter + speed*math.Mod(t+(start-enter)/speed, every)
	if x > x1+16 {
		return
	}
	frames := smallCrane
	if c.Scale() >= 2.75 {
		frames = largeCrane
	}
	col := sky.Lit(art.Tones{0x3c4a68}, 0.3)[0]
	for k := range 6 {
		behind := float64(k)
		flap := math.Mod(t*1.3-behind*0.21+10, 2)
		pose := frames[1]
		switch { // two beats and a glide
		case flap < 0.3, flap >= 0.75 && flap < 1.05:
			pose = frames[0]
		case flap >= 0.45 && flap < 0.75:
			pose = frames[2]
		}
		y := max(y0+1.4, 1.2) + 0.45*behind + 0.25*math.Sin(t*0.6+behind)
		i, j := c.Cell(x-1.9*behind, y)
		for _, d := range pose {
			overlay(c, i+d[0], j+d[1], col, 0.9)
		}
	}
}

// A dry needle pair as it tumbles, in pixels, small and large.
var (
	smallNeedle = [][][2]int{{{0, 0}, {1, 0}}, {{0, 0}, {1, 1}}, {{0, 0}, {0, 1}}, {{1, 0}, {0, 1}}}
	largeNeedle = [][][2]int{
		{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {2, 1}, {3, 1}},
		{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {3, 2}},
		{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {1, 3}, {1, 2}},
		{{3, 0}, {2, 1}, {1, 2}, {0, 3}, {0, 2}},
	}
)

// needlefall paints dry needles that let go of an old crown now and then and turn as they fall.
func needlefall(c *art.Canvas, g float64) {
	frames := smallNeedle
	if c.Scale() >= 3 {
		frames = largeNeedle
	}
	fallers := []art.Drift{
		{X: 33.5, Y: 16, Floor: 28.4, Speed: 2.6, Wander: 0.7, Rest: 7, Salt: 5},
		{X: 9.5, Y: 18, Floor: 28.4, Speed: 2.3, Wander: 0.8, Rest: 9, Salt: 2},
		{X: 20, Y: 12, Floor: 28.4, Speed: 2.5, Wander: 0.6, Rest: 11, Salt: 9},
	}
	if !art.From(g, art.Venerable) {
		fallers = fallers[:2]
	}
	for _, d := range fallers {
		at, turn, landed := d.Fall(c.Moment())
		frame := frames[int(turn*4)&3]
		if landed {
			frame = frames[0]
		}
		i, j := c.Cell(at.X, at.Y)
		for n, p := range frame {
			c.Put(i+p[0], j+p[1], rust, 2-0.4*float64(n))
		}
	}
}
