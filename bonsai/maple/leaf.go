package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// lobes are a maple leaf's five, each by its turn from the leaf's tip and its length as a share of the leaf's.
var lobes = [5]struct{ turn, long float64 }{{0, 1}, {-0.95, 0.88}, {0.95, 0.88}, {-1.95, 0.58}, {1.95, 0.58}}

// palm paints one large leaf, r units from its stalk's end at (x, y) to its tip, which points along turn in radians
// from straight up. Its heart keeps the inner tones and its lobes flush to the outer ones.
func palm(c *art.Canvas, x, y, r, turn float64, inner, outer art.Tones, level float64) {
	for _, s := range c.Scan(x-r, y-r, x+r, y+r) {
		for k, l := range lobes {
			sin, cos := math.Sincos(turn + l.turn)
			dx, dy := s.X-x, s.Y-y
			along, across := (dx*sin-dy*cos)/(r*l.long), (dx*cos+dy*sin)/(r*l.long)
			if along < -0.04 || along > 1 || math.Abs(across) > max(blade(along), 0.35/(r*c.Scale())) {
				continue
			}
			tones := inner
			if along > 0.5+0.2*(art.Noise(s.I, s.J, k)-0.5) {
				tones = outer
			}
			lit := 0.6
			if across*cos+along*sin*0.4 > 0 {
				lit = -0.6 // the half of a lobe that faces away from the light
			}
			c.Put(s.I, s.J, tones, level+lit)
			break
		}
	}
}

// blade returns half a lobe's width a share of the way along it: widest a third of the way out, then to a point.
func blade(along float64) float64 {
	if along < 0.35 {
		return 0.15 + 0.17*along/0.35
	}
	return 0.32 * (1 - along) / 0.65
}
