package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The terrace is flat ground seen from the height of the horizon, so every line on it that runs away from the viewer
// runs to the point above the pot's middle on the horizon. Its back edge lies one step away.
const (
	slabWide = 7.4   // units along the back edge
	slabDeep = 0.125 // the step from one row to the next
)

// flagstones paints the terrace the tree stands on: large worn slabs, each with its own tone, a chipped lit edge, a
// dark joint with moss in it, and a crack here and there.
func flagstones(c *art.Canvas, sky art.Sky) {
	tones, green := sky.Lit(flag, 0), sky.Lit(moss, 0)
	x0, _, x1, y1 := c.Bounds()
	line, fine := 1/c.Scale(), fineness(c)
	for _, p := range c.Scan(x0, terrace, x1, y1) {
		near := (max(p.Y, terrace) - horizon) / (terrace - horizon) // 1 at the back edge, and more toward the viewer
		s := slabAt((p.X-middle)/near, (1-1/near)/slabDeep)
		s.left *= slabWide * near / line
		s.back *= slabDeep * near * near * (terrace - horizon) / line
		s.front *= slabDeep * near * near * (terrace - horizon) / line
		level, mossy := s.level(p)
		if mossy && fine > 0.5 {
			c.Put(p.I, p.J, green, level)
			continue
		}
		c.Put(p.I, p.J, tones, max(0, 2.4+(level-2.4)*(0.4+0.6*fine)))
	}
}

// A slab is a place on the terrace: which slab holds it, and how far it lies from that slab's left, back, and front
// joints.
type slab struct {
	k, row            int
	left, back, front float64
}

// slabAt returns the place x units along the back edge and rows of slabs toward the viewer.
func slabAt(x, rows float64) slab {
	row := int(math.Floor(rows))
	along := x/slabWide + 0.5*float64(row&1) + 0.23*float64(row)
	k := int(math.Floor(along))
	in := along - math.Floor(along)
	cut := func(k int) float64 { return 0.3 * art.Noise(k, row, 671) } // joints do not keep to a grid
	if in < cut(k) {
		k--
		in++
	}
	return slab{k: k, row: row, left: in - cut(k), back: rows - math.Floor(rows), front: 1 - rows + math.Floor(rows)}
}

// level returns the level of a pixel of the terrace, and whether moss grows there.
func (s slab) level(p art.Sample) (level float64, mossy bool) {
	chip := 0.9 * (art.Grain(p.X*1.3, p.Y*1.3, 672) - 0.35)
	switch {
	case s.front < 1+chip || s.left < 1+chip:
		return 0.7 + 1.4*art.Noise(s.k, s.row, 674), art.Grain(p.X*0.35, float64(s.row)*3, 673) > 0.66
	case s.back < 1.1:
		return 4.7, false
	case s.left < 2.1+chip:
		return 4, false
	}
	level = 2.7 + 1.3*(art.Noise(s.k, s.row, 675)-0.5)
	if wear := art.Grain(p.X/2.6, p.Y*1.6, 676); wear > 0.7 {
		level += 0.8
	} else if wear < 0.26 {
		level -= 0.8
	}
	if _, inside := art.Plate(p.X/5, p.Y/2.4, 677); inside < 0.012 && art.Noise(s.k, s.row, 678) < 0.3 {
		level = 0.8
	}
	return level, false
}
