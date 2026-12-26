// Package art is the drawing kit every bonsai variety draws with, and the ladder of growth stages its drawings key
// off. A tree is a function of its age g in [0, 1], a scale, and a moment: a [Variety] paints it on a [Canvas].
//
// Geometry is in base units: a tree's canvas is [W] by [H] units, x right, y down, with light from the upper left. The
// scale turns units into pixels, so a larger scale shows more detail rather than bigger blocks. A scene's canvas
// reaches past the tree's on every side, so a backdrop has units left of 0 and above it.
//
// A pixel is a run of tones and a level among them, not a color. Shapes set levels, shadows lower them, and the color
// is looked up last, so shading never leaves the hand-picked tones. [Canvas.Glaze] lays translucent light or haze over
// them.
//
// Drawing is deterministic. The same age, scale, and moment give the same pixels on every call: texture comes from
// [Noise] and [Grain], never from random state, and drawing code never ranges over a Go map, whose order varies.
//
// Rounding takes halves to even ([math.RoundToEven]), in the kit and in the varieties alike, so a coordinate that
// lands on a half pixel goes the same way everywhere.
package art

import "math"

// The base canvas in units: W wide and H tall, which is H/2 terminal rows of half blocks at scale 1.
const (
	W = 48
	H = 30
)

// MinScale and MaxScale bound the scales a pane draws a tree at.
const (
	MinScale = 0.5
	MaxScale = 5.0
)

// LightX, LightY, and LightZ are the unit vector toward the light: up, to the left, and out of the picture.
const (
	LightX = -0.52
	LightY = -0.64
	LightZ = 0.5659
)

// Size returns the canvas in pixels at a scale: W·scale wide and H·scale tall, rounded, with the height rounded up to
// an even number so the canvas fills whole half-block rows.
func Size(scale float64) (w, h int) {
	h = int(math.RoundToEven(H * scale))
	return int(math.RoundToEven(W * scale)), h + h%2
}

// Fit returns the largest scale, in eighths and at most [MaxScale], at which a tree and spare units above it fit an
// area w by h pixels. It returns 0 below [MinScale], where a tree is too small to draw.
func Fit(w, h int, spare float64) float64 {
	scale := min(float64(w)/W, float64(h)/(H+spare), MaxScale)
	scale = math.Floor(scale*8+1e-9) / 8
	if scale < MinScale {
		return 0
	}
	return scale
}

// Clamp limits v to [0, 1].
func Clamp(v float64) float64 {
	return max(0, min(1, v))
}

// Smooth eases v, clamped to [0, 1], so it starts and ends gently.
func Smooth(v float64) float64 {
	v = Clamp(v)
	return v * v * (3 - 2*v)
}

// Lit returns the shade, 0 in shadow to 1 lit, of a point on a ball at offset (nx, ny) from its center in radii. The
// brightest spot lies inside the ball's upper left edge.
func Lit(nx, ny float64) float64 {
	nz := math.Sqrt(max(0, 1-nx*nx-ny*ny))
	return Clamp(0.5 + 0.5*(nx*LightX+ny*LightY+nz*LightZ))
}

// slant returns the shade, 0 in shadow to 1 lit, of a point across a flat thing at offset (nx, ny) from its center in
// half widths, lit evenly toward its upper left.
func slant(nx, ny float64) float64 {
	return Clamp(0.5 - 0.3*nx - 0.4*ny)
}
