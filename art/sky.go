package art

import "math"

// Noon is the hour a drawing is lit at when nothing says otherwise: plain daylight.
const Noon = 12.0

// A Sky is the light at an hour: the colors of the air, and the color of the light that falls on what stands in it.
type Sky struct {
	Hour  float64 // 0 to 24
	High  Color   // the sky overhead
	Low   Color   // the sky at the horizon
	Haze  Color   // what far things fade toward
	Cloud Tones   // four tones, a cloud's shaded underside to its lit crown
	Light Color   // the light on near things: white at noon
	Dark  float64 // 0 by day to 1 at night, for stars and lamps
	Drift float64 // seconds the clouds have been moving; it steps slowly
}

// skies are the hours the light is picked by hand at. [SkyAt] blends the two an hour lies between.
var skies = []Sky{
	{Hour: 0, High: 0x0f1236, Low: 0x2c3168, Haze: 0x262b5e, Cloud: Tones{0x1b2050, 0x282e64, 0x3b437e, 0x5a639f}, Light: 0x9d8cd6, Dark: 1},
	{Hour: 4.6, High: 0x141840, Low: 0x3b3a72, Haze: 0x302f66, Cloud: Tones{0x20245a, 0x32336e, 0x4b4788, 0x6f66a6}, Light: 0xa391d6, Dark: 1},
	{Hour: 6, High: 0x4a5a9e, Low: 0xf3b49a, Haze: 0xc795ad, Cloud: Tones{0x7d74ac, 0xb98cb0, 0xecb3b0, 0xffe2c8}, Light: 0xf6cfd0, Dark: 0.15},
	{Hour: 7.6, High: 0x4f8dbb, Low: 0xf4e2c4, Haze: 0xbfcfd2, Cloud: Tones{0x9db7cc, 0xc6d3d6, 0xeee6d2, 0xfffbe6}, Light: 0xfff4e4},
	{Hour: 9.5, High: 0x3d86a8, Low: 0xbfe2dd, Haze: 0xa6cdd4, Cloud: Tones{0x98bfcc, 0xbfdadb, 0xe0eedf, 0xfafcec}, Light: 0xffffff},
	{Hour: 15.5, High: 0x3d86a8, Low: 0xc6e2d4, Haze: 0xa9ccd0, Cloud: Tones{0x98bfcc, 0xbfdadb, 0xe4ecd8, 0xfffbe4}, Light: 0xffffff},
	{Hour: 17.3, High: 0x5a6fae, Low: 0xffcf8a, Haze: 0xe0ac92, Cloud: Tones{0x8a6c9c, 0xc88394, 0xf6ac84, 0xffe3a8}, Light: 0xffe2bd},
	{Hour: 18.6, High: 0x3f3f86, Low: 0xf58a66, Haze: 0xa8648a, Cloud: Tones{0x4c3a78, 0x84518a, 0xcc6f80, 0xffa877}, Light: 0xe6b4b8, Dark: 0.35},
	{Hour: 20, High: 0x1b1f52, Low: 0x6b4a86, Haze: 0x3f3a76, Cloud: Tones{0x25265c, 0x3a3472, 0x584689, 0x82609c}, Light: 0xb09ad2, Dark: 0.85},
	{Hour: 21.5, High: 0x0f1236, Low: 0x2c3168, Haze: 0x262b5e, Cloud: Tones{0x1b2050, 0x282e64, 0x3b437e, 0x5a639f}, Light: 0x9d8cd6, Dark: 1},
	{Hour: 24, High: 0x0f1236, Low: 0x2c3168, Haze: 0x262b5e, Cloud: Tones{0x1b2050, 0x282e64, 0x3b437e, 0x5a639f}, Light: 0x9d8cd6, Dark: 1},
}

// SkyAt returns the sky at an hour from 0 to 24.
func SkyAt(hour float64) Sky {
	k := 1
	for k < len(skies)-1 && hour > skies[k].Hour {
		k++
	}
	a, b := skies[k-1], skies[k]
	t := Clamp((hour - a.Hour) / (b.Hour - a.Hour))
	s := Sky{
		Hour:  hour,
		High:  Mix(a.High, b.High, t),
		Low:   Mix(a.Low, b.Low, t),
		Haze:  Mix(a.Haze, b.Haze, t),
		Cloud: make(Tones, len(a.Cloud)),
		Light: Mix(a.Light, b.Light, t),
		Dark:  a.Dark + (b.Dark-a.Dark)*t,
	}
	for n := range s.Cloud {
		s.Cloud[n] = Mix(a.Cloud[n], b.Cloud[n], t)
	}
	return s
}

// Lit returns tones as the sky lights them, faded toward its haze by distance: 0 for something at hand and 1 for
// something lost in the air.
func (s Sky) Lit(t Tones, distance float64) Tones {
	out := make(Tones, len(t))
	for k, tone := range t {
		out[k] = Mix(tone.Under(s.Light), s.Haze, distance)
	}
	return out
}

// Heavens paints the sky from the top of the canvas down to horizon, in units, in bands that blend through an ordered
// dither, with stars once it is dark.
func (c *Canvas) Heavens(s Sky, horizon float64) {
	const bands = 9
	tones := make(Tones, bands)
	for k := range tones {
		t := float64(k) / (bands - 1)
		tones[k] = Mix(s.High, s.Low, t*t*0.4+t*0.6)
	}
	x0, y0, x1, _ := c.Bounds()
	i0, j0, i1, j1 := c.window(x0, y0, x1, horizon)
	for j := j0; j < j1; j++ {
		v := float64(j-j0) / float64(max(1, j1-j0))
		for i := i0; i < i1; i++ {
			c.Put(i, j, tones, v*bands-0.5+0.55*(Checker(i, j)-0.5))
			if s.Dark > 0.3 && Noise(i, j, 911) < 0.0045*s.Dark*(1.1-v) {
				c.star(i, j, s)
			}
		}
	}
}

// star paints a star, one in eight of them with four faint rays.
func (c *Canvas) star(i, j int, s Sky) {
	bright := Noise(i, j, 912)
	c.Dab(i, j, Mix(s.High, 0xfff6dc, (0.45+0.55*bright)*s.Dark))
	if bright > 0.88 {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			c.Glaze(i+d[0], j+d[1], 0xcfd6ff, 0.35*s.Dark)
		}
	}
}

// Disc paints the sun or the moon, a flat disc with a glow round it, at (x, y) with a radius in units.
func (c *Canvas) Disc(x, y, r float64, face Tones, halo Color, strength float64) {
	c.Glow(x, y, r*4.2, r*4.2, halo, strength)
	for _, p := range c.Scan(x-r, y-r, x+r, y+r) {
		nx, ny := (p.X-x)/r, (p.Y-y)/r
		if nx*nx+ny*ny > 1 {
			continue
		}
		c.Put(p.I, p.J, face, face.Level(0.35+0.65*Grain(p.X/r*1.6+7, p.Y/r*1.6, 913)+0.25*(1-nx*nx-ny*ny)))
	}
}

// A puff is one ball of a cloud.
type puff struct{ x, y, r float64 }

// heap returns the puffs of a heaped cloud w units wide around the middle of its base: a low row, and smaller ones
// piled toward the middle.
func heap(w float64, salt int) []puff {
	n := 6 + int(Noise(salt, 1, 914)*4)
	peak := (Noise(salt, 2, 914) - 0.5) * 0.7 // the tallest pile stands off center
	var out []puff
	for k := range n {
		t := (float64(k)+0.5)/float64(n)*2 - 1
		size := (1 - 0.8*t*t) * (0.7 + 0.5*Noise(salt, k, 915))
		r := w * 0.15 * size
		out = append(out, puff{t * w * 0.43, -r * 0.4, r})
		tall := Smooth(1-1.5*math.Abs(t-peak)) * (0.8 + 0.4*Noise(salt, k, 917))
		for m := 1; float64(m) < 1+3*tall; m++ {
			s := r * (1.05 - 0.14*float64(m))
			out = append(out, puff{t*w*0.40 + (Noise(salt, k, 916+m)-0.5)*w*0.07, -w*0.075*float64(m) - r*0.6, s})
		}
	}
	return out
}

// Cloud paints a heaped cloud with its flat base centered on (x, y) and w units wide: overlapping puffs, each lit on
// its upper left, with edges dabbed on in clusters and no outline. It moves in whole pixels, so its edges hold still
// as it drifts.
func (c *Canvas) Cloud(x, y, w float64, tones Tones, salt int) {
	puffs := heap(w, salt)
	ci, cj := c.Cell(x, y)
	reach := int(w * 0.62 * c.scale)
	for j := -int(w * 0.5 * c.scale); j < 0; j++ {
		for i := -reach; i <= reach; i++ {
			// Points wander by a few pixels before they are looked up, which dabs every edge.
			gx, gy := float64(i)/2.9, float64(j)/2.1
			px := (float64(i) + (Grain(gx, gy, salt)-0.5)*3.6) / c.scale
			py := (float64(j) + (Grain(gx, gy, salt+1)-0.5)*3.2) / c.scale
			shade, found := puffShade(puffs, px, py)
			if !found {
				continue
			}
			base := Clamp(1 + py/(w*0.13)) // the base lies in shade
			c.Put(ci+i, cj+j, tones, max(0, tones.Level(shade-0.5*base+0.16*(Grain(gx*0.6, gy*1.3, salt+2)-0.5))))
		}
	}
}

// puffShade returns the shade of the front puff at a point, and whether any puff holds it. Lower puffs lie in front.
func puffShade(puffs []puff, x, y float64) (float64, bool) {
	shade, front := 0.0, math.Inf(-1)
	for _, p := range puffs {
		nx, ny := (x-p.x)/p.r, (y-p.y)/p.r
		if d := nx*nx + ny*ny; d < 1 {
			if z := p.y + p.r*math.Sqrt(1-d)*0.8; z > front {
				shade, front = Lit(nx, ny), z
			}
		}
	}
	return shade, !math.IsInf(front, -1)
}

// Ridge paints a line of hills or mountains across the canvas down to foot, in units, with its crest at the height
// crest returns for each x. Faces that look left are lit, in broken strokes that run down the slope.
func (c *Canvas) Ridge(crest func(x float64) float64, foot float64, tones Tones, salt int) {
	x0, _, x1, _ := c.Bounds()
	i0, _ := c.Cell(x0, 0)
	i1, _ := c.Cell(x1, 0)
	_, j1 := c.Cell(0, foot)
	for i := i0; i <= i1; i++ {
		x, _ := c.Center(i, 0)
		top := crest(x)
		_, j0 := c.Cell(x, top)
		for j := j0; j < j1; j++ {
			_, y := c.Center(i, j)
			deep := y - top
			// A stroke follows the slope, so a face keeps one side of a rib from crest to foot.
			bend := x + (Grain(x/2.1, y/3.3, salt)-0.5)*deep*0.9
			slope := crest(bend+0.7) - crest(bend-0.7)
			shade := 0.5 - slope*0.42 + 0.3*(Grain(bend*1.1, deep*0.35, salt+1)-0.5) - deep*0.012
			c.Put(i, j, tones, tones.Level(Clamp(shade)))
		}
	}
}

// Mist lays haze over a band from y0 to y1 units, thickest at its middle, with a ragged top and bottom.
func (c *Canvas) Mist(y0, y1 float64, col Color, strength float64, salt int) {
	x0, _, x1, _ := c.Bounds()
	for _, p := range c.Scan(x0, y0, x1, y1) {
		v := (p.Y-y0)/(y1-y0) + 0.35*(Grain(p.X/6, p.Y/1.4, salt)-0.5)
		c.Glaze(p.I, p.J, col, strength*Smooth(2*(0.5-math.Abs(v-0.5)))+0.05*(Checker(p.I, p.J)-0.5))
	}
}

// Boards paints a floor of long wooden boards from y down to the bottom of the canvas, seen from just above, so each
// board is deeper than the one behind it: a lit back edge, a dark joint, grain that runs along the board, and nails
// where two boards meet.
func (c *Canvas) Boards(y float64, tones Tones, salt int) {
	x0, _, x1, y1 := c.Bounds()
	top := float64(len(tones) - 1)
	fine := Clamp(c.scale / 2.5) // small pictures keep the boards and lose the grain
	line := 1 / c.scale
	board, back, deep := 0, y, 0.9
	for back < y1 {
		length := 17.0
		shift := length * Noise(board, 1, salt)
		for _, p := range c.Scan(x0, back, x1, min(y1, back+deep)) {
			if p.Y < back || p.Y >= back+deep {
				continue
			}
			along := (p.X + shift) / length
			plank := int(math.Floor(along))
			end := (along - math.Floor(along)) * length
			level := top * (0.40 + 0.18*(Noise(plank, board, salt)-0.5))
			grain := Grain(p.X/4.2+float64(plank)*5, (p.Y-back)*2.3+float64(board)*9, salt+1)
			switch {
			case p.Y < back+line:
				level += 1.1
			case p.Y >= back+deep-line || end < line:
				level = 0.2
			case grain < 0.3:
				level -= 1.1 * fine
			case grain > 0.73:
				level += 0.9 * fine
			}
			if nail := math.Hypot(end-0.8, p.Y-back-deep*0.45); nail < 0.75*line && deep > 3*line {
				level = 0
			}
			c.Put(p.I, p.J, tones, max(0, level))
		}
		back += deep
		deep *= 1.32
		board++
	}
}

// Lantern paints a paper floor lantern standing at (x, y), y its foot: a dark wooden frame round paper panels, which
// glow once the sky is dark.
func (c *Canvas) Lantern(x, y float64, s Sky) {
	paper := s.Lit(Tones{0x8c7a68, 0xb8a58a, 0xdccbaa, 0xf4e8cc}, 0)
	if s.Dark > 0 {
		lit := Tones{0xc4562c, 0xf08a3c, 0xffc061, 0xfff0b8}
		for k := range paper {
			paper[k] = Mix(paper[k], lit[k], Smooth(s.Dark*1.6))
		}
	}
	wood := s.Lit(Tones{0x1d1220, 0x3a2229, 0x5e3a30, 0x8a5b3e}, 0)
	c.Cast(x+0.5, y, 2.6, 0.7)
	c.Turned(Turned{X: x, Y0: y - 5.4, Y1: y - 0.6, Half: func(float64) float64 { return 1.75 }, Tones: paper, Glaze: func(u, v, shade float64) float64 {
		glow := 1 - math.Hypot(u*0.9, (v-0.6)*1.5) // brightest round the flame
		return Smooth(s.Dark*1.6) * (3.4*glow - 1.2 - 3*(shade-0.5))
	}})
	for _, r := range [][4]float64{{-2.1, -6, 2.1, -5.3}, {-2.1, -0.8, 2.1, 0}, {-2, -5.6, -1.5, -0.4}, {1.5, -5.6, 2, -0.4}, {-1.8, -3.3, 1.8, -3}, {-0.15, -5.6, 0.15, -0.4}} {
		x0, y0 := x+r[0], y+r[1]
		c.Block(Block{X0: x0, Y0: y0, X1: max(x+r[2], x0+1/c.scale), Y1: max(y+r[3], y0+1/c.scale), Tones: wood})
	}
}
