package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// An islet is a rock in the bay, after Matsushima: pale cliffs cut under by the tide, with scrub and leaning pines on
// top.
type islet struct {
	x, y       float64 // the middle of its waterline
	wide, tall float64
	far        float64 // how much haze lies before it
	pines      int
	salt       int
}

// islets returns the rocks that show on a canvas: two placed to frame the tree and leave the water behind its deadwood
// open, and others beyond them on a wide one.
func islets(c *art.Canvas) []islet {
	out := []islet{
		{6, 20.6, 5.4, 1.3, 0.5, 2, 1}, {37, 20.8, 6.4, 1.5, 0.46, 3, 3},
	}
	x0, _, x1, _ := c.Bounds()
	const apart = 13.0
	for k := int(math.Floor(x0 / apart)); float64(k)*apart < x1; k++ {
		x := (float64(k) + 0.7*art.Noise(k, 1, 661)) * apart
		if x > -5 && x < 50 {
			continue
		}
		near := art.Noise(k, 2, 661)
		out = append(out, islet{x, 20.1 + 1.6*near, 3 + 6*near, 0.9 + 1.7*near, 0.62 - 0.22*near, 1 + int(4*near), 10 + k&31})
	}
	return out
}

// crest returns the islet's height at a share u across it, -1 to 1.
func (s islet) crest(u float64) float64 {
	return s.tall * math.Pow(max(0, 1-u*u), 0.32) * (0.78 + 0.22*art.Wobble(u*3, s.salt))
}

// paint paints the islet with its pines and its reflection.
func (s islet) paint(c *art.Canvas, sky art.Sky) {
	rock, green := sky.Lit(cliff, s.far), sky.Lit(scrub, s.far)
	half := s.wide / 2
	line := 1 / c.Scale()
	for _, p := range c.Scan(s.x-half, s.y-1.3*s.tall, s.x+half, s.y+0.5*s.tall) {
		u := (p.X - s.x) / half
		up := s.y - p.Y
		if up < 0 {
			// The reflection: broken dashes of the cliff's shade.
			if -up < 0.45*s.crest(u) && art.Grain(p.X/0.9, p.Y*c.Scale(), 662) > 0.45 {
				c.Put(p.I, p.J, rock, 0.3)
			}
			continue
		}
		undercut := 0.12 * art.Smooth(1-up/(0.3*s.tall))
		top := s.crest(u)
		if up > top || math.Abs(u) > 1-undercut {
			continue
		}
		crag := art.Grain(p.X*2.1, p.Y*0.7, s.salt+663)
		switch {
		case up < 1.2*line:
			c.Put(p.I, p.J, rock, 0)
		case up > top*(0.62+0.3*(crag-0.5)):
			c.Put(p.I, p.J, green, 1.9-1.6*u+1.6*(crag-0.5))
		default:
			c.Put(p.I, p.J, rock, max(0, 3.1-1.7*u+2.4*(crag-0.5)))
		}
	}
	pines := s.pines
	if c.Scale() < 1.75 {
		pines = min(1, pines)
	}
	for k := range pines {
		at := (float64(k)+0.5)/float64(pines)*1.5 - 0.75 + 0.2*(art.Noise(s.salt, k, 664)-0.5)
		farPine(c, s.x+at*half, s.y-0.85*s.crest(at), s.tall*(1.0+0.5*art.Noise(s.salt, k, 665)), green, sky.Lit(timber, s.far))
	}
}

// farPine paints a tiny pine leaning from the wind, tall units high: a thin trunk and three flat clouds of needles.
func farPine(c *art.Canvas, x, y, tall float64, green, trunk art.Tones) {
	lean := 0.5 * tall
	for _, p := range c.Line(x, y, x+lean, y-tall) {
		c.Put(p.X, p.Y, trunk, 1)
	}
	for _, shelf := range [][3]float64{{0.5, 0.36, -0.42}, {0.68, 0.4, 0.4}, {1.02, 0.5, 0}} { // up the trunk, half width, offset
		cx, cy := x+lean*shelf[0]+shelf[2]*tall, y-tall*shelf[0]
		half, thick := max(1/c.Scale(), shelf[1]*tall), max(0.8/c.Scale(), 0.17*tall)
		for _, p := range c.Scan(cx-half, cy-2*thick, cx+half, cy+thick) {
			u, v := (p.X-cx)/half, (p.Y-cy)/thick
			if v > 0 {
				v *= 2
			}
			if u*u+v*v/3 < 0.75+0.35*art.Grain(float64(p.I)/1.6, float64(p.J)/1.6, 667) {
				c.Put(p.I, p.J, green, max(0, 1.4-0.9*u-0.9*v))
			}
		}
	}
}

// sails paints one or two small boats that cross the bay slowly, each with a lamp after dark.
func sails(c *art.Canvas, sky art.Sky) {
	x0, _, x1, _ := c.Bounds()
	span := x1 - x0 + 8
	for k, s := range []struct{ x, y, size, speed float64 }{{9.4, 21, 1.5, 0.012}, {49, 20.1, 1, 0.008}} {
		x := x0 - 4 + math.Mod(s.x-x0+4+sky.Drift*s.speed, span)
		boat(c, sky, x, s.y, s.size, 0.3+0.12*float64(k))
	}
}

// boat paints a small sailing boat, size units long, its stern at (x, y), and its lamp after dark with the light that
// falls from it on the water.
func boat(c *art.Canvas, sky art.Sky, x, y, size, far float64) {
	i, j := c.Cell(x, y)
	n := max(3, int(math.RoundToEven(size*c.Scale())))
	deep := max(1, n/5)
	foot := j - 1 - deep/2
	hull(c, i, j, n, deep, sky.Lit(timber, far))
	sail(c, i+n/6, foot, n, sky.Lit(canvas, far))
	if sky.Dark <= 0.3 {
		return
	}
	c.Glow(x+size, y-0.4, 1.1, 0.9, 0xffb45a, 0.5*sky.Dark)
	c.Shine(i+n-1, foot, 0xffe2a0)
	for k := range 3 {
		c.Glaze(i+n-1-k&1, j+deep+1+2*k, 0xffb45a, (0.6-0.15*float64(k))*sky.Dark)
	}
}

// hull paints a boat's dark hull, n pixels long, which lifts at the bow.
func hull(c *art.Canvas, i, j, n, deep int, tones art.Tones) {
	for k := range n {
		rise := int(1.6 * float64(deep) * math.Pow(float64(k)/float64(n-1), 4))
		for row := range deep {
			if k >= row && k < n-row {
				c.Put(i+k, j+row-rise, tones, 1.4-float64(row))
			}
		}
	}
}

// sail paints a tall square sail in cloths, filled by the wind, for a boat n pixels long.
func sail(c *art.Canvas, i, foot, n int, tones art.Tones) {
	tall, wide := int(1.2*float64(n)), max(1, int(0.55*float64(n)))
	for h := 1; h <= tall; h++ {
		belly := int(math.RoundToEven(0.14 * float64(n) * math.Sin(math.Pi*float64(h)/float64(tall))))
		for k := range wide {
			level := 2 - 1.2*float64(k)/float64(wide)
			if wide > 4 && k%3 == 2 { // the seams between its cloths
				level -= 0.8
			}
			c.Put(i+k+belly, foot-h, tones, max(0, level))
		}
	}
}
