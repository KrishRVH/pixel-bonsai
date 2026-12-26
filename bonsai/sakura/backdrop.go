package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// peaks are the far mountains, slate blue before the haze takes them.
	peaks = art.Tones{0x34466e, 0x4c6486, 0x7490a4, 0xb4c8c6}
	// woods are the hills' spring green, from the shade between the trees to their lit crowns.
	woods = art.Tones{0x24443f, 0x34634a, 0x5a8a52, 0x92b264}
	// groves are far cherries in flower, no more than pale pink puffs.
	groves = art.Tones{0x94628e, 0xc886ac, 0xe8adc4, 0xf8d6dc}
	// plaster, tiles, and footing are the walls, roofs, and stone base of the castle keep.
	plaster = art.Tones{0x8f93a8, 0xc6c8cc, 0xf2f0e2}
	tiles   = art.Tones{0x232c44, 0x3a4a62, 0x5e7486}
	footing = art.Tones{0x4a4a5c, 0x6e6e78, 0x9a988f}
	// planks are the veranda's silvered cedar.
	planks = art.Tones{0x3c2a32, 0x5a3f3f, 0x74544a, 0x8f6c58, 0xb38d6e}
	// moonFace is the moon, from its seas to its bright rim.
	moonFace = art.Tones{0x9d9fc6, 0xc9c8da, 0xebe6e0, 0xfffae6}
	// sunFace is the sun low over the hills.
	sunFace = art.Tones{0xffdf9c, 0xfff3cc}
)

// The heights the valley lies at: the foot of the hills, where the river starts, the near bank, and the veranda.
const (
	shoreY   = 22.4
	bankY    = 25
	verandaY = 26.4
)

// backdrop paints a spring valley seen from a veranda: heaped clouds over pale mountains, hills with groves in flower,
// a castle keep, and a river that carries the sky.
func backdrop(c *art.Canvas, sky art.Sky) {
	c.Heavens(sky, shoreY)
	sunOrMoon(c, sky)
	clouds(c, sky)
	c.Ridge(farCrest, shoreY, sky.Lit(peaks, 0.72), 5)
	c.Mist(16, 21, sky.Haze, 0.55, 4)
	c.Ridge(peakCrest, shoreY, sky.Lit(peaks, 0.5), 6)
	c.Mist(18.4, 22.4, sky.Haze, 0.6, 9)
	hills(c, sky)
	river(c, sky)
	bank(c, sky)
	c.Boards(verandaY, sky.Lit(planks, 0), 1)
}

// farCrest is the line of the farthest mountains.
func farCrest(x float64) float64 {
	return 14.6 + 2.6*art.Wobble(x*0.085, 5) + 0.7*art.Wobble(x*0.37, 6)
}

// peakCrest is the line of the nearer mountains.
func peakCrest(x float64) float64 {
	return 17.6 + 2.2*art.Wobble(x*0.12+3, 7) + 0.6*art.Wobble(x*0.5, 8)
}

// hillCrest is the line of the hills the groves stand on.
func hillCrest(x float64) float64 {
	return 20 + 1.1*art.Wobble(x*0.16, 15) + 0.3*art.Wobble(x*0.7, 16)
}

// sunOrMoon paints the sun near the horizon at either end of the day, and a big moon by night.
func sunOrMoon(c *art.Canvas, sky art.Sky) {
	x0, _, _, _ := c.Bounds()
	x := max(x0+3.4, -1.2)
	if sky.Dark > 0.6 {
		moon(c, x, 4.6, 3, sky.Dark)
		return
	}
	for _, day := range []struct{ from, to, rise float64 }{{5.2, 7.4, -3.4}, {16.6, 19.2, 3.4}} {
		if sky.Hour > day.from && sky.Hour < day.to {
			y := 9.5 + max(0, day.rise)*(sky.Hour-day.from) + max(0, -day.rise)*(day.to-sky.Hour)
			c.Disc(x, y, 2.1, sunFace, sky.Low, 0.6)
		}
	}
}

// moon paints a full moon r units round at (x, y): its halo, its grey seas, and the shade that rounds it.
func moon(c *art.Canvas, x, y, r, strength float64) {
	c.Disc(x, y, r, moonFace[3:], 0x9fa8e8, 0.4*strength)
	for _, p := range c.Scan(x-r, y-r, x+r, y+r) {
		nx, ny := (p.X-x)/r, (p.Y-y)/r
		if nx*nx+ny*ny > 1 {
			continue
		}
		level := 3.0
		for _, sea := range [][4]float64{{-0.34, -0.36, 0.34, 0.24}, {0.24, -0.12, 0.26, 0.34}, {-0.3, 0.3, 0.22, 0.2}, {0.2, 0.56, 0.3, 0.12}} {
			edge := 0.8 + 0.6*art.Grain(nx*4, ny*4, 134)
			level = min(level, 1.6+1.4*math.Floor(math.Hypot((nx-sea[0])/sea[2], (ny-sea[1])/sea[3])/edge))
		}
		if 0.6*nx+0.7*ny > 0.62 {
			level--
		}
		c.Put(p.I, p.J, moonFace, level)
	}
}

// clouds paints heaps of cumulus above the mountains, and rows of smaller ones up any tall sky, drifting to the right.
func clouds(c *art.Canvas, sky art.Sky) {
	x0, y0, x1, _ := c.Bounds()
	row := 0
	for base := 17.5; base > y0-3; base -= 24 {
		wide := 30 - 2*float64(min(row, 6))
		tones := sky.Cloud.Toward(art.Mix(sky.High, sky.Low, 0.5), 0.22)
		pitch := wide * 1.9
		n := int(math.Ceil((x1-x0)/pitch)) + 2
		span := pitch * float64(n)
		for k := range n {
			salt := row*31 + k
			// The run starts at the tree, so the picture round it stays the same however wide the pane is.
			x := (float64(k)-0.19)*pitch + 9*float64(row%2) + 5*(art.Noise(salt, 1, 101)-0.5) + sky.Drift*0.05
			x = x0 - pitch + math.Mod(math.Mod(x-x0+pitch, span)+span, span)
			cumulus(c, x, base+2*art.Noise(salt, 2, 101), wide*(0.75+0.4*art.Noise(salt, 3, 101)), tones, salt+3)
		}
		row++
	}
}

// A billow is one round swell of a cloud, in units from the middle of the cloud's base.
type billow struct{ x, y, r float64 }

// billows returns the swells of a cloud w units wide from its highest and farthest to its lowest and nearest.
func billows(w float64, salt int) []billow {
	var out []billow
	peak := 0.5 * (art.Noise(salt, 1, 131) - 0.5)
	for tier := 3; tier >= 0; tier-- {
		up := float64(tier) / 3
		n := 7 - tier
		for k := range n {
			at := (float64(k)+0.5)/float64(n)*2 - 1 + 0.3*(art.Noise(salt, tier*9+k, 132)-0.5)
			r := w * (0.13 - 0.02*up) * (1 - 0.62*at*at) * (0.8 + 0.45*art.Noise(salt, tier*9+k, 133))
			out = append(out, billow{(at*(1-0.62*up) + peak*up) * w * 0.44, -r*0.5 - up*w*0.27*(1-0.3*at*at), r})
		}
	}
	return out
}

// cumulus paints a heaped cloud on a flat base centered on (x, y), w units wide. Each billow swells out of the one
// behind it, and carries smaller ones on its lit side.
func cumulus(c *art.Canvas, x, y, w float64, tones art.Tones, salt int) {
	ci, cj := c.Cell(x, y)
	for k, b := range billows(w, salt) {
		dim := 0.75 * art.Clamp(1+(b.y+b.r*0.4)/(w*0.12)) // the base lies in its own shade
		swell(c, ci, cj, b, tones, 0.5-dim, salt+k)
		if b.r*c.Scale() < 4 {
			continue
		}
		for n, a := range []float64{0.3, 5.5, 4.9, 2.6, 3.2, 3.8, 4.3} {
			far := b.r * (0.55 + 0.12*art.Noise(k, n, salt))
			small := billow{b.x + far*math.Cos(a), b.y + far*math.Sin(a), b.r * (0.4 + 0.16*art.Noise(n, k, salt))}
			swell(c, ci, cj, small, tones, 0.9-dim-0.25*math.Cos(a), salt+k*7+n)
		}
	}
}

// swell paints one billow of a cloud whose base is at pixel (ci, cj), its edge dabbed in clusters that hold still as
// the cloud drifts.
func swell(c *art.Canvas, ci, cj int, b billow, tones art.Tones, lift float64, salt int) {
	s := c.Scale()
	reach := b.r*s + 2
	x, y := b.x*s, b.y*s
	for j := int(math.Floor(y - reach)); j <= min(-1, int(y+reach)); j++ {
		for i := int(math.Floor(x - reach)); i <= int(x+reach); i++ {
			gx, gy := float64(i)/2.9, float64(j)/2.1
			nx := (float64(i) + 3.2*(art.Grain(gx, gy, salt)-0.5) - x) / (b.r * s)
			ny := (float64(j) + 2.8*(art.Grain(gx, gy, salt+1)-0.5) - y) / (b.r * s)
			if nx*nx+ny*ny < 1 {
				c.Put(ci+i, cj+j, tones, max(0, 3.1*art.Lit(nx, ny)+lift-0.35))
			}
		}
	}
}

// hills paints the wooded hills, their groves, and the castle keep among them.
func hills(c *art.Canvas, sky art.Sky) {
	c.Ridge(hillCrest, shoreY+0.4, sky.Lit(woods, 0.42), 11)
	keep(c, sky, 49.6, 20)
	pink := sky.Lit(groves, 0.3)
	x0, _, x1, _ := c.Bounds()
	const step = 0.8
	for row := range 4 {
		for k := int(math.Floor(x0 / step)); k <= int(x1/step)+1; k++ {
			x := (float64(k) + 0.8*art.Noise(k, row, 102)) * step
			if art.Grain(x/5.5, float64(row)*0.6, 103) < 0.5 {
				continue
			}
			y := hillCrest(x) + 0.1 + 0.62*float64(row) + 0.3*art.Noise(k, row, 104)
			r := (0.45 + 0.35*art.Noise(k, row, 105)) * (0.8 + 0.12*float64(row))
			c.Blob(art.Blob{X: x, Y: y, RX: r * 1.2, RY: r, Tones: pink, Salt: k})
		}
	}
}

// keep paints a castle keep on its stone footing, its foot at (x, y): three storeys of white plaster under swept
// roofs, with windows that light after dark.
func keep(c *art.Canvas, sky art.Sky, x, y float64) {
	const far = 0.36
	wall, roof, base := sky.Lit(plaster, far), sky.Lit(tiles, far), sky.Lit(footing, far)
	c.Polygon(art.Polygon{Points: []art.Point{{X: x - 2.4, Y: y - 1}, {X: x + 2.4, Y: y - 1}, {X: x + 3, Y: y + 1}, {X: x - 3, Y: y + 1}}, Tones: base, Jitter: 0.5})
	foot := y - 1
	for k, half := range []float64{2.1, 1.6, 1.1} {
		c.Block(art.Block{X0: x - half, Y0: foot - 1.2, X1: x + half, Y1: foot, Tones: wall})
		windows(c, sky, x, foot-0.75, half, k)
		foot -= 1.2
		eaves(c, x, foot+0.25, half+0.75, 0.85, roof)
		foot -= 0.35
	}
	eaves(c, x, foot+0.1, 0.9, 0.9, roof)
}

// eaves paints a swept roof whose eaves, half units to each side of x at y, turn up at the ends.
func eaves(c *art.Canvas, x, y, half, tall float64, tones art.Tones) {
	for _, p := range c.Scan(x-half, y-tall, x+half, y+0.3) {
		u := math.Abs(p.X-x) / half
		low := y - 0.3*u*u*u
		top := y - tall*math.Pow(1-u, 1.6) - 0.3*u*u*u - 0.6/c.Scale()
		if u < 1 && p.Y >= top && p.Y <= low+0.3/c.Scale() {
			c.Put(p.I, p.J, tones, 1.7-1.2*(p.X-x)/half-0.8*(p.Y-top))
		}
	}
}

// windows paints a storey's row of windows, dark by day and lamplit at night.
func windows(c *art.Canvas, sky art.Sky, x, y, half float64, salt int) {
	for k := -1; k <= 1; k++ {
		i, j := c.Cell(x+float64(k)*half*0.55, y)
		glass := sky.Lit(tiles, 0.36)[0]
		if sky.Dark > 0.2 && art.Noise(k, salt, 106) < 0.75 {
			glass = art.Mix(glass, 0xffc36a, sky.Dark)
			c.Glaze(i-1, j, 0xff9a4a, 0.4*sky.Dark)
			c.Glaze(i+1, j, 0xff9a4a, 0.4*sky.Dark)
		}
		c.Dab(i, j, glass)
		if c.Scale() > 2.4 {
			c.Dab(i, j+1, glass)
		}
	}
}

// river paints the water below the hills: the sky turned over, the hills' dark reflection along the far shore, and
// long glints that follow the light.
func river(c *art.Canvas, sky art.Sky) {
	x0, _, x1, _ := c.Bounds()
	water := art.Tones{
		art.Mix(sky.Lit(woods, 0.5)[0], sky.High, 0.35), art.Mix(sky.High, sky.Haze, 0.35), art.Mix(sky.High, sky.Low, 0.55), sky.Low,
		art.Mix(sky.Low, 0xffffff, 0.45*(1-sky.Dark)),
	}
	path := moonFace.Toward(sky.High, 0.45) // where the moon lies on the water
	for _, p := range c.Scan(x0, shoreY, x1, bankY+0.8) {
		v := (p.Y - shoreY) / (bankY + 0.8 - shoreY)
		ripple := art.Grain(p.X/2.6, p.Y*3.2, 107)
		shore := shoreY + 0.55 + 0.5*art.Grain(p.X/1.8, 2, 108)
		level := 2.4 - 0.6*v
		switch {
		case p.Y < shore:
			level = 0.4 + 0.8*ripple
		case ripple > 0.7:
			level += 1.4
		case ripple < 0.3:
			level--
		}
		if glade := math.Abs(p.X+1.2) / (1 + 3*v); glade < 1 && ripple > 0.45 && sky.Dark > 0.6 {
			c.Put(p.I, p.J, path, 1)
			continue
		}
		c.Put(p.I, p.J, water, level)
	}
}

// bank paints the near shore below the veranda: rough grass, with blossom fallen in it.
func bank(c *art.Canvas, sky art.Sky) {
	grass, fallen := sky.Lit(woods, 0.14), sky.Lit(groves, 0.1)
	x0, _, x1, _ := c.Bounds()
	i0, j0 := c.Cell(x0, bankY-1)
	i1, j1 := c.Cell(x1, verandaY)
	for i := i0; i <= i1; i++ {
		x, _ := c.Center(i, 0)
		crest := bankY + 0.5*art.Wobble(x*0.2, 17) - 0.7*art.Noise(i, 1, 109)*art.Grain(x, 0, 110)
		for j := j0; j <= j1; j++ {
			_, y := c.Center(i, j)
			if y < crest {
				continue
			}
			if art.Noise(i, j, 111) < 0.035 {
				c.Put(i, j, fallen, 2.4)
				continue
			}
			c.Put(i, j, grass, 3-1.6*(y-crest)+1.6*(art.Grain(x*1.5, y*0.9, 112)-0.5))
		}
	}
}
