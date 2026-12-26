package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// What the valley is painted in, before the hour and the distance change it.
var (
	peak      = art.Tones{0x4a5f92, 0x6480aa, 0x86a2c0, 0xa8c0d2}
	snow      = art.Tones{0x8fa6cc, 0xc8d8ea, 0xffffff}
	farRidge  = art.Tones{0x3d5784, 0x4f6d96, 0x688aa8, 0x86a6b8}
	evergreen = art.Tones{0x1f3346, 0x2c4a52, 0x40655c, 0x5f8468}
	rust      = art.Tones{0x4a3044, 0x74434a, 0xa0604c, 0xc4865a}
	goldwood  = art.Tones{0x5c4438, 0x8c6a42, 0xb89250, 0xdcbc72}
	lacquer   = art.Tones{0x4a1c2c, 0x842a30, 0xba4236, 0xdc6a4a}
	tile      = art.Tones{0x232a44, 0x37425e, 0x55637c, 0x7f8f9e}
	plaster   = art.Tones{0x8a7a78, 0xc4b4a2, 0xe8dcc2}
	deck      = art.Tones{0x382d40, 0x48394a, 0x5e4d56, 0x7a6766, 0x9c8a7e}
)

// backdrop paints a mountain valley in autumn at the time of a festival: a snow-capped peak, ridges that fade into
// blue air, mist, a torii and a temple among the trees, a string of paper lanterns, and the deck the tree stands on.
func backdrop(c *art.Canvas, sky art.Sky) {
	x0, _, x1, _ := c.Bounds()
	pale := sky
	pale.High = art.Mix(sky.High, sky.Low, 0.35*art.Smooth(2-math.Abs(sky.Hour-12.2)/2.5))
	c.Heavens(pale, 21)
	if sky.Dark > 0.6 {
		c.Disc(49.6, 2.6, 1.7, art.Tones{0xc4bfd8, 0xe4dfe4, 0xfdf6e2}, 0x8f9ae0, 0.4)
	}
	banks(c, sky, x0, x1)
	mountain(c, sky)
	c.Ridge(func(x float64) float64 { return 16.8 + 1.9*art.Wobble(x*0.11, 5) + 0.5*art.Wobble(x*0.5, 6) }, 27, sky.Lit(farRidge, 0.6), 5)
	c.Mist(16.5, 22, sky.Haze, 0.55, 4)
	woods(c, sky, 20.3, 0.52, 1.1, 40)
	c.Mist(19.5, 24, sky.Haze, 0.6, 6)
	pagoda(c, sky, -27)
	torii(c, sky, 4.6)
	temple(c, sky, 45.4)
	woods(c, sky, 24.2, 0.3, 1.5, 60)
	c.Mist(23.2, 26.6, sky.Haze, 0.45, 8)
	lanterns(c, sky, x0, x1)
	c.Boards(26.4, sky.Lit(deck, 0), 1)
}

// banks paints long quiet clouds that drift across the whole sky.
func banks(c *art.Canvas, sky art.Sky, x0, x1 float64) {
	pale := sky.Cloud.Toward(art.Mix(sky.High, sky.Low, 0.6), 0.45)
	const apart = 31.0
	wide := math.Ceil((x1-x0+60)/apart) * apart
	for k := range int(wide / apart) {
		x := math.Mod(float64(k)*apart+sky.Drift*0.06, wide)
		c.Cloud(x0-30+x, 13+5*art.Noise(k, 1, 97), 20+9*art.Noise(k, 2, 97), pale, 30+k)
	}
}

// mountain paints the far peak, its snow running down the gullies.
func mountain(c *art.Canvas, sky art.Sky) {
	const x, y = 2.5, 3.2
	rock, white := sky.Lit(peak, 0.55), sky.Lit(snow, 0.3)
	x0, _, x1, _ := c.Bounds()
	for _, s := range c.Scan(max(x0, x-60), y-1, min(x1, x+60), 22) {
		dx := s.X - x
		top := y + 21*(1-math.Exp(-max(0, math.Abs(dx)-1)/19)) + 0.25*art.Wobble(s.X*2, 7)
		deep := s.Y - top
		if deep < 0 {
			continue
		}
		rib := dx / (s.Y - y + 2.5) * 9 // gullies fan out from the summit
		side := 0.72
		if dx+0.8*(art.Grain(rib*1.3, s.Y*0.4, 98)-0.5)*(s.Y-y) > 0.4 {
			side = 0.28
		}
		shade := side + 0.35*(art.Grain(rib*2, s.Y*0.3, 99)-0.5)
		if s.Y-y < 2.6+5.5*art.Grain(rib*1.5, 0.5, 96) {
			c.Put(s.I, s.J, white, white.Level(shade+0.1))
		} else {
			c.Put(s.I, s.J, rock, rock.Level(shade))
		}
	}
}

// woods paints a wooded ridge whose crest wanders about y: rows of round trees in patches of rust and gold with dark
// cedars standing between, each tree size units across.
func woods(c *art.Canvas, sky art.Sky, y, distance, size float64, salt int) {
	kinds := []art.Tones{sky.Lit(evergreen, distance), sky.Lit(rust, distance), sky.Lit(goldwood, distance)}
	x0, _, x1, _ := c.Bounds()
	c.Ridge(func(x float64) float64 { return y + 0.6 + 1.1*art.Wobble(x*0.13, salt) }, 27, kinds[0][:2], salt)
	for row := range 3 {
		for k := int(math.Floor(x0/size)) - 1; float64(k)*size < x1+size; k++ {
			n := func(s int) float64 { return art.Noise(k, row, salt+s) }
			x := (float64(k) + 0.8*n(1)) * size
			top := y + 1.1*art.Wobble(x*0.13, salt) + float64(row)*size*0.75 + 0.3*n(2)
			patch := art.Grain(x/7, float64(row)*0.6, salt+3) + 0.2*(n(4)-0.5)
			switch {
			case patch < 0.45:
				cedar(c, x, top-size*(0.5+0.6*n(5)), size, kinds[0])
			case patch < 0.7:
				c.Blob(art.Blob{X: x, Y: top + size*0.3, RX: size * 0.75, RY: size * 0.7, Tones: kinds[1], Lump: 0.12, Salt: salt + k})
			default:
				c.Blob(art.Blob{X: x, Y: top + size*0.3, RX: size * 0.75, RY: size * 0.7, Tones: kinds[2], Lump: 0.12, Salt: salt + k})
			}
		}
	}
}

// cedar paints a pointed evergreen with its tip at (x, y).
func cedar(c *art.Canvas, x, y, size float64, tones art.Tones) {
	for _, s := range c.Scan(x-size, y, x+size, y+size*2.4) {
		down := (s.Y - y) / (size * 2.4)
		step := down*4 - math.Floor(down*4) // boughs in whorls, each wider than the one above
		half := size * (0.1 + 0.55*down + 0.18*step)
		if u := (s.X - x) / half; math.Abs(u) < 1 {
			c.Put(s.I, s.J, tones, tones.Level(0.62-0.4*u-0.25*step))
		}
	}
}

// torii paints the shrine's red gate standing at x among the trees.
func torii(c *art.Canvas, sky art.Sky, x float64) {
	red, dark := sky.Lit(lacquer, 0.2), sky.Lit(tile, 0.2)
	bar := func(half, y, rise, thick float64, tones art.Tones) {
		line := art.Spline([]art.Point{{X: x - half, Y: y - rise}, {X: x - half/2, Y: y}, {X: x + half/2, Y: y}, {X: x + half, Y: y - rise}}, 5)
		c.Stroke(art.Stroke{Path: line, Width: art.Taper(thick, thick), Tones: tones, Jitter: art.NoJitter})
	}
	for _, side := range []float64{-1, 1} {
		c.Stroke(art.Stroke{Path: art.Path{{X: x + side*1.7, Y: 21.8}, {X: x + side*2, Y: 26}}, Width: art.Taper(0.5, 0.6), Tones: red, Jitter: art.NoJitter})
	}
	bar(2.4, 22.9, 0, 0.42, red)
	bar(0.2, 22.3, 0, 0.9, red)
	bar(3, 21.7, 0.35, 0.5, red)
	bar(3.2, 21.3, 0.45, 0.4, dark)
}

// roof paints a hipped tile roof with upturned eaves, its ridge at y, tall units high and half units wide each side.
func roof(c *art.Canvas, x, y, half, tall float64, tones art.Tones) {
	for _, s := range c.Scan(x-half-0.6, y-0.4, x+half+0.6, y+tall+0.4) {
		u := math.Abs(s.X-x) / half
		eave := y + tall - 0.55*u*u*u*u // the corners turn up
		down := art.Clamp((s.Y - y) / tall)
		if u > 0.38+0.62*math.Pow(down, 1.5)+0.03 || s.Y < y || s.Y > eave {
			continue
		}
		level := tones.Level(0.75 - 0.3*down - 0.18*(s.X-x)/half)
		switch {
		case s.Y < y+0.35:
			level++
		case s.Y > eave-0.35:
			level--
		case c.Scale() >= 2 && math.Mod(math.Abs(s.X-x)+9, 0.9) < 0.45:
			level -= 0.8
		}
		c.Put(s.I, s.J, tones, max(0, level))
	}
}

// temple paints a hall with a great tiled roof at x, its paper windows lit after dark.
func temple(c *art.Canvas, sky art.Sky, x float64) {
	dark, wall := sky.Lit(tile, 0.26), windows(sky)
	c.Block(art.Block{X0: x - 3.4, Y0: 22.4, X1: x + 3.4, Y1: 25.6, Tones: wall, Face: func(px, _, _ float64) float64 {
		if math.Mod(math.Abs(px-x)+0.45, 1.5) < 0.4 {
			return -3
		}
		return 0
	}})
	roof(c, x, 19.6, 5.4, 3, dark)
	c.Glow(x, 23.6, 6, 3, 0xff9c4c, 0.3*sky.Dark)
}

// pagoda paints a three-storied tower at x, for a picture wide enough to show it.
func pagoda(c *art.Canvas, sky art.Sky, x float64) {
	dark, wall := sky.Lit(tile, 0.4), windows(sky)
	for k := range 3 {
		y, half := 13.4+3.1*float64(k), 2.6+0.5*float64(k)
		c.Block(art.Block{X0: x - half*0.55, Y0: y + 1, X1: x + half*0.55, Y1: y + 3.4, Tones: wall})
		roof(c, x, y, half, 1.4, dark)
	}
	c.Block(art.Block{X0: x - 0.15, Y0: 10.6, X1: x + 0.15, Y1: 13.6, Tones: dark})
}

// windows returns the tones of papered walls: plaster by day, lamplight after dark.
func windows(sky art.Sky) art.Tones {
	wall := sky.Lit(plaster, 0.3)
	lit := art.Tones{0x7a3428, 0xe08a3e, 0xffc766}
	for k := range wall {
		wall[k] = art.Mix(wall[k], lit[k], art.Smooth(sky.Dark*1.4))
	}
	return wall
}

// lanterns paints paper lanterns on a cord that sags between poles along the far edge of the deck. They light up
// after dark.
func lanterns(c *art.Canvas, sky art.Sky, x0, x1 float64) {
	const span, first = 54.0, -3.0
	paper := sky.Lit(art.Tones{0xa8505a, 0xd98a78, 0xf4d2b0}, 0.3)
	for k, lit := range (art.Tones{0xd4482c, 0xff9a40, 0xffe9a0}) {
		paper[k] = art.Mix(paper[k], lit, art.Smooth(sky.Dark*1.6))
	}
	wood := sky.Lit(deck, 0.12)
	cord := func(x float64) float64 {
		f := (x - first) / span
		f -= math.Floor(f)
		return 16.6 + 5*4*f*(1-f)
	}
	for k := int(math.Floor((x0 - first) / span)); first+float64(k)*span < x1+1; k++ {
		x := first + float64(k)*span
		c.Stroke(art.Stroke{Path: art.Path{{X: x, Y: 15.8}, {X: x, Y: 27}}, Width: art.Taper(0.45, 0.55), Tones: wood, Jitter: art.NoJitter})
	}
	i0, _ := c.Cell(x0, 0)
	i1, _ := c.Cell(x1, 0)
	for i := i0; i <= i1; i++ {
		x, _ := c.Center(i, 0)
		_, j := c.Cell(0, cord(x))
		c.Put(i, j, wood, 1)
	}
	const apart = 4.5
	for k := int(math.Floor(x0/apart)) - 1; float64(k)*apart < x1+2; k++ {
		x := float64(k)*apart + 3.75
		if at := math.Mod(x-first+10*span, span); at < 1 || at > span-1 {
			continue
		}
		paperLantern(c, x, cord(x)+0.3, paper)
		c.Glow(x, cord(x)+1.2, 3.4, 3, 0xff8a40, 0.5*sky.Dark)
	}
}

// paperLantern paints one round lantern hanging from (x, y), ribbed on a larger canvas, with dark caps.
func paperLantern(c *art.Canvas, x, y float64, paper art.Tones) {
	c.Turned(art.Turned{X: x, Y0: y, Y1: y + 1.7, Tones: paper, Jitter: art.NoJitter, Half: func(v float64) float64 {
		return 0.35 + 0.42*math.Sin(math.Pi*v)
	}, Glaze: func(_, v, _ float64) float64 {
		if v < 0.14 || v > 0.86 {
			return -2
		}
		if c.Scale() >= 3 && math.Mod(v*5, 1) < 0.3 {
			return -0.6
		}
		return 0.3
	}})
}
