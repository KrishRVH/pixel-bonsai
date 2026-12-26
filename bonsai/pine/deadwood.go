package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// shari returns the level of a pixel of the trunk that lies in the strip of bared wood that winds up it round the living
// vein, and whether it does.
func shari(q art.StrokeCell) (float64, bool) {
	if q.F < 0.05 || q.F > 0.68 {
		return 0, false
	}
	center := -0.16 + 0.5*math.Sin(q.U*0.44+0.4)
	half := 0.27 * math.Sin(math.Pi*(q.F-0.05)/0.63) * (0.8 + 0.4*art.Grain(q.U*1.3, 0, 77))
	side := (q.Across - center) / half
	switch {
	case math.Abs(side) >= 1:
		return 0, false
	case side > 0.72: // the living bark rolls over the edge and shades it
		return 0.4, true
	}
	return grain(q, 41), true
}

// grain returns the level of a pixel of deadwood: silver and cream, streaked by grain that twists along it.
func grain(q art.StrokeCell, salt int) float64 {
	light := art.Clamp((q.Shade - 0.2) / 0.72)
	level := 3.3 * light
	switch g := art.Grain((q.Across*q.Half+0.24*q.U)*4.2, q.U*0.42, salt+9); {
	case g < 0.34:
		level -= 1.7
	case g > 0.68:
		level += 0.8
	}
	return max(0, level)
}

// A jin is a limb that died and was stripped: its line from its root, the line of the prong it forks into, its width at
// the root, and the stage it shows at.
type jin struct {
	line, prong []art.Point
	wide        float64
	born        art.Stage
}

var (
	jins = []jin{
		// Low on the right, in the open air under the long limb.
		{[]art.Point{{X: 24, Y: 20}, {X: 27.2, Y: 20.4}, {X: 29.8, Y: 19.4}, {X: 32.6, Y: 19.7}}, []art.Point{{X: 29.4, Y: 19.5}, {X: 30.4, Y: 20.4}, {X: 31.8, Y: 21.2}}, 1.5, art.Old},
		// Hanging from the left limb.
		{[]art.Point{{X: 18.4, Y: 16}, {X: 16.8, Y: 17.8}, {X: 14.6, Y: 18.6}, {X: 13.6, Y: 20}}, []art.Point{{X: 15.4, Y: 18.2}, {X: 13.6, Y: 18.3}, {X: 12.4, Y: 19}}, 1.1, art.Ancient},
	}
	// deadTop is the old apex, which died and left the crown to a limb.
	deadTop = jin{[]art.Point{{X: 24.6, Y: 4.6}, {X: 26.2, Y: 3.4}, {X: 27.2, Y: 1.9}, {X: 29.4, Y: 0.5}}, []art.Point{{X: 27, Y: 2.2}, {X: 27, Y: 1}, {X: 26.1, Y: 0.3}}, 1.15, art.Venerable}
)

// deadLimbs paints the jin on the trunk and the limbs.
func (t *tree) deadLimbs(c *art.Canvas) {
	for k, d := range jins {
		if art.From(t.g, d.born) {
			d.paint(c, 80+k)
		}
	}
}

// paint paints a jin: a bleached limb that tapers to split ends.
func (d jin) paint(c *art.Canvas, salt int) {
	silver := func(q art.StrokeCell) float64 { return grain(q, salt) - dead.Level(q.Shade) }
	c.Stroke(art.Stroke{Path: art.Spline(d.prong, 5), Width: art.Taper(0.5*d.wide, 0.2), Tones: dead, Bark: silver})
	c.Stroke(art.Stroke{Path: art.Spline(d.line, 6), Width: art.Taper(d.wide, 0.2), Tones: dead, Bark: silver})
}
