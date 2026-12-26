package art

import (
	"cmp"
	"math"
	"slices"
)

// A Pad is a mass of foliage: a dome of clumps over a flatter underside.
type Pad struct {
	X, Y, RX, RY float64 // center and radii in units
	Clump        float64 // the radius of its clumps in units; 0 takes 1.7
	Flat         float64 // how flat the underside is, from 0 for a ball to 1 for a shelf
	Lift         float64 // tones added to all of it
	Salt         int
}

// Clumps fills the pad with clumps in painting order: from the shaded lower right to the lit upper left, so each lit
// clump overlaps the shade of the next. It keeps the clumps a pad already has as the pad grows.
func (p Pad) Clumps() []Clump {
	r := orDefault(p.Clump, 1.7)
	step := r * 1.05
	cols, rows := int(math.Ceil(p.RX/step)), int(math.Ceil(p.RY/(step*0.8)))
	var out []Clump
	for row := -rows; row <= rows; row++ {
		for col := -cols; col <= cols; col++ {
			n := func(salt int) float64 { return Noise(col, row, p.Salt*17+salt) }
			dx := (float64(col) + 0.5*float64(row&1) + 0.6*(n(1)-0.5)) * step
			dy := (float64(row) + 0.5*(n(2)-0.5)) * step * 0.8
			nx, ny := dx/p.RX, dy/p.RY
			if ny > 0 {
				ny /= 1 - 0.6*p.Flat
			}
			if nx*nx+ny*ny > 0.92 {
				continue
			}
			size := r * (0.8 + 0.4*n(3)) * (1 - 0.25*(nx*nx+ny*ny))
			out = append(out, Clump{
				X: p.X + dx, Y: p.Y + dy, RX: size, RY: size * 0.82,
				Lift: p.Lift + 2.6*(Lit(nx*0.95, ny*0.95)-0.68), Salt: p.Salt*101 + col*13 + row,
			})
		}
	}
	slices.SortStableFunc(out, func(a, b Clump) int { return cmp.Compare(a.X*LightX+a.Y*LightY, b.X*LightX+b.Y*LightY) })
	return out
}
