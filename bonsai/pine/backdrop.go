package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The heights of the coast behind the tree, in units: the sea's horizon and the back of the terrace the tree stands on.
const (
	horizon = 19.4
	terrace = 26.4
)

// The tones of the coast by plain daylight, shadow to lit.
var (
	water  = art.Tones{0x1c4a63, 0x2a6079, 0x3f7a8e, 0x5f98a5, 0x8bb8bb, 0xbcd8d0, 0xe6f0e0}
	cliff  = art.Tones{0x3f4a5a, 0x66707c, 0x97998f, 0xc9c0a4, 0xeee2c2}           // the pale rock of the islets
	scrub  = art.Tones{0x1d3d45, 0x2e5a53, 0x4b7a5c, 0x7d9f68}                     // what grows on them
	timber = art.Tones{0x2b2430, 0x4b3a3e, 0x7a5c4e}                               // a trunk or a hull
	canvas = art.Tones{0x9a8c80, 0xd4c5a8, 0xf6ecd0}                               // a sail
	flag   = art.Tones{0x35313c, 0x55505a, 0x77727a, 0x969091, 0xb5ada3, 0xd4cab6} // worn flagstones
)

// backdrop paints the coast: a wide sky, a sea that runs to a far horizon with islets and a sail on it, and a terrace
// of worn flagstones.
func backdrop(c *art.Canvas, sky art.Sky) {
	heavens(c, sky)
	lamp := lampAt(c, sky)
	banks(c, sky)
	lamp.disc(c)
	streaks(c, sky, lamp, math.Round(sky.Drift*0.03*c.Scale())/c.Scale())
	headlands(c, sky)
	sea(c, sky, lamp)
	for _, s := range islets(c) {
		s.paint(c, sky)
	}
	sails(c, sky)
	flagstones(c, sky)
}

// fineness returns how much detail the coast has room for: from 0 in the smallest pictures, where it is kept plain so
// the tree stands clear, to 1.
func fineness(c *art.Canvas) float64 {
	return art.Clamp((c.Scale() - 0.9) / 1.4)
}

// heavens paints the sky, paler by day than the kit's, so the dark crown stands out against it.
func heavens(c *art.Canvas, sky art.Sky) {
	day := 1 - sky.Dark
	sky.High = art.Mix(sky.High, art.Mix(sky.Low, sky.Cloud[1], 0.5), 0.42*day)
	c.Heavens(sky, horizon+0.5)
}

// A lamp is the sun or the moon: where it stands and how strongly it lights a path on the water.
type lamp struct {
	x, y, r float64
	face    art.Tones
	glow    art.Color
	path    float64
}

// lampAt returns the sun by day and the moon by night. The sun comes up out of the water on the right and goes down
// into it on the left.
func lampAt(c *art.Canvas, sky art.Sky) lamp {
	const rise, set = 5.5, 18.9
	left, _, right, _ := c.Bounds()
	within := func(x float64) float64 { return max(left+2, min(right-2, x)) }
	if sky.Hour < rise || sky.Hour > set {
		night := sky.Hour - set // hours since sunset
		if night < 0 {
			night += 24
		}
		high := math.Sin(math.Pi * (night + 0.6) / 11.8)
		return lamp{x: within(46.6 - 0.3*night), y: horizon - 15.4*art.Smooth(high*1.4), r: 2, face: art.Tones{0xb9bcd6, 0xdcdde2, 0xfaf5e2}, glow: 0x9fb0f0, path: sky.Dark}
	}
	t := (sky.Hour - rise) / (set - rise)
	high := math.Sin(math.Pi * t)
	warm := art.Mix(0xff9a5c, 0xffe6a8, art.Smooth(high*2.2))
	return lamp{x: within(51 - 54*t), y: horizon + 1 - 30*high, r: 2.5, face: art.Tones{art.Mix(warm, 0xffffff, 0.45), art.Mix(warm, 0xffffff, 0.8)}, glow: warm, path: 1 - 0.55*art.Smooth(high*1.6)}
}

// disc paints the lamp in the sky, cut off by the horizon as it rises and sets.
func (l lamp) disc(c *art.Canvas) {
	c.Glow(l.x, l.y, 24, 13, l.glow, 0.5*l.path*l.path)
	c.Disc(l.x, l.y, l.r, l.face, l.glow, 0.55)
}

// banks paints heaped cloud along the horizon, faint with distance.
func banks(c *art.Canvas, sky art.Sky) {
	x0, _, x1, _ := c.Bounds()
	drift := sky.Drift * 0.05
	faint := make(art.Tones, len(sky.Cloud))
	for k, tone := range sky.Cloud {
		faint[k] = art.Mix(tone, art.Mix(sky.Low, sky.High, 0.25), 0.45)
	}
	const apart = 31.0
	first := int(math.Floor((x0 - drift - 20) / apart))
	last := int(math.Ceil((x1 - drift + 20) / apart))
	for k := first; k <= last; k++ {
		x := (float64(k)+0.7*art.Noise(k, 1, 611))*apart + drift
		c.Cloud(x, horizon-0.4-1.6*art.Noise(k, 2, 611), 15+11*art.Noise(k, 3, 611), faint, 620+k&15)
	}
}

// streaks paints wisps drawn out by the wind across the sky, with lit tops, shaded undersides, and dabbed edges.
// They thin out before the lamp and behind the crown.
func streaks(c *art.Canvas, sky art.Sky, l lamp, drift float64) {
	x0, y0, x1, _ := c.Bounds()
	plain := 1 - fineness(c)
	tones := sky.Cloud.Toward(art.Mix(sky.High, sky.Low, 0.5), 0.4*plain)
	thick := func(x, y float64) float64 {
		return 0.64*art.Grain(x/12, y/2.2, 631) + 0.36*art.Grain(x/4.6+0.4*y, y/0.9, 632)
	}
	for _, p := range c.Scan(x0, y0, x1, horizon-3) {
		x := p.X - drift
		i, j := x*c.Scale(), float64(p.J)
		x += (art.Grain(i/3.4, j/1.7, 633) - 0.5) * 9 / c.Scale()
		y := p.Y + 1.1*math.Sin(x*0.11) + (art.Grain(i/3.4, j/2.2, 634)-0.5)*2.6/c.Scale()
		open := 0.3*art.Clamp(1.5-math.Hypot(p.X-l.x, p.Y-l.y)/l.r/2) + 0.05*art.Clamp(1.4-math.Hypot((p.X-middle)/20, (p.Y-8)/9))
		if edge := thick(x, y) - 0.6 - open - 0.03*plain; edge > 0 {
			c.Put(p.I, p.J, tones, max(0, 1.9+9*edge-7*(thick(x, y-0.6)-0.58)))
		}
	}
}

// headlands paints the far capes that close the bay on either side, faint with distance.
func headlands(c *art.Canvas, sky art.Sky) {
	cape := func(x, from, to, tall float64, salt int) float64 {
		t := (x - from) / (to - from)
		if t < 0 || t > 1 {
			return horizon + 1
		}
		return horizon - tall*math.Sqrt(math.Sin(math.Pi*t))*(0.72+0.28*art.Wobble(x*0.55, salt))
	}
	far := sky.Lit(art.Tones{0x4a6a86, 0x5f8296, 0x7d9ca2}, 0.62)
	c.Ridge(func(x float64) float64 {
		return min(cape(x, -46, 6, 2.6, 641), cape(x, 39, 88, 3.4, 642), cape(x, 100, 150, 2.8, 643), cape(x, -120, -60, 3, 644))
	}, horizon+0.3, far, 645)
}

// sea paints the water from the horizon to the terrace: bands that darken as they come near, broken into short dashes
// that lengthen, and a path of light under the lamp.
func sea(c *art.Canvas, sky art.Sky, l lamp) {
	tones := sky.Lit(water, 0.12)
	for k := range tones {
		share := float64(k) / float64(len(tones)-1)
		tones[k] = art.Mix(tones[k], sky.Low, 0.5*share)
	}
	glint := art.Tones{art.Mix(tones[3], l.glow, 0.4), art.Mix(tones[5], l.glow, 0.65), art.Mix(l.glow, 0xffffff, 0.55)}
	x0, _, x1, _ := c.Bounds()
	step := math.Floor(sky.Drift / 3)
	for _, p := range c.Scan(x0, horizon, x1, terrace) {
		deep := max(0, p.Y-horizon) / (terrace - horizon)
		row := math.Log1p(5*deep) * 9 // rows of waves draw together toward the horizon
		long := 1.4 + 5*deep
		wave := art.Grain(p.X/long+7*math.Floor(row), row*1.6, 651)
		if path := l.shine(p.X, deep, wave, row, step); path > 0 {
			c.Put(p.I, p.J, glint, path*3)
			continue
		}
		level := 5.2 - 4.4*math.Pow(deep, 0.6) + 0.5*(art.Grain(p.X/19, row*0.4, 652)-0.5)
		switch {
		case wave > 0.7:
			level++
		case wave < 0.27:
			level--
		}
		c.Put(p.I, p.J, tones, max(0, level))
	}
}

// shine returns how brightly a place on the water glints in the lamp's path, 0 for not at all.
func (l lamp) shine(x, deep, wave, row, step float64) float64 {
	wide := 1.2 + 4.2*deep
	near := 1 - math.Abs(x-l.x)/wide
	if near <= 0 || l.path == 0 {
		return 0
	}
	dash := 0.4*wave + 0.6*art.Grain(x/(0.45+1.1*deep)+step*3.7, row*2.1, 653)
	if dash < 0.92-(0.52-0.2*deep)*near*l.path {
		return 0
	}
	return art.Clamp(0.1 + near*l.path*0.75 + 0.8*(dash-0.5))
}
