package art

import "math"

// Noise returns a fixed pseudo-random value in [0, 1) for a pixel or a position and a salt, so texture and blossoms
// stay put as a tree grows. It is a 32-bit integer hash and gives the same value on every platform.
func Noise(x, y, salt int) float64 {
	h := uint32(int64(x)*374761393 + int64(y)*668265263 + int64(salt)*2246822519) //nolint:gosec // The hash wraps on purpose.
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffff) / 65536
}

// Grain returns smooth fixed noise in [0, 1) at a point, in blotches about 1 across: divide the coordinates by the
// size wanted. It breaks an edge into clusters of pixels, where [Noise] breaks it into speckles.
func Grain(x, y float64, salt int) float64 {
	ix, iy := math.Floor(x), math.Floor(y)
	tx, ty := Smooth(x-ix), Smooth(y-iy)
	i, j := int(ix), int(iy)
	top := Noise(i, j, salt)*(1-tx) + Noise(i+1, j, salt)*tx
	low := Noise(i, j+1, salt)*(1-tx) + Noise(i+1, j+1, salt)*tx
	return top*(1-ty) + low*ty
}

// Plate returns which plate of a cracked surface holds a point, plates being about 1 across, and how far inside it
// the point lies: 0 on a crack and about 0.5 at the middle. Bark, stone, and crazed glaze crack this way.
func Plate(x, y float64, salt int) (id int, inside float64) {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	near, next := math.Inf(1), math.Inf(1)
	for j := iy - 1; j <= iy+1; j++ {
		for i := ix - 1; i <= ix+1; i++ {
			dx := float64(i) + 0.15 + 0.7*Noise(i, j, salt) - x
			dy := float64(j) + 0.15 + 0.7*Noise(i, j, salt+1) - y
			switch d := math.Hypot(dx, dy); {
			case d < near:
				near, next, id = d, near, i*7919+j*104729
			case d < next:
				next = d
			}
		}
	}
	return id, (next - near) / 2
}

// Wobble returns a smooth fixed wander in [-1, 1] along t, for a trunk's irregularity or an uneven edge.
func Wobble(t float64, salt int) float64 {
	a, b := Noise(salt, 1, 0)*2*math.Pi, Noise(salt, 2, 0)*2*math.Pi
	return 0.6*math.Sin(t*1.7+a) + 0.4*math.Sin(t*3.9+b)
}
