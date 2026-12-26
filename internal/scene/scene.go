// Package scene sets a tree in its place: its variety's backdrop, the light of the hour, a lantern after dark, and
// what moves in the air. It draws the pane, and the pictures the render command writes.
package scene

import (
	"math"
	"time"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The room a scene leaves round the tree, in units: spare in all above and below its canvas, and below of it under
// the tree, where the floor's front edge shows.
const (
	spare = 3.0
	below = 1.0
)

// A View is one picture to draw.
type View struct {
	Variety art.Variety
	Growth  float64
	Moment  art.Moment
	Hour    float64 // the local time of day, 0 to 24, which lights a scene
	Scenery bool    // draw the place the tree stands in, not the tree alone on nothing
	Glimmer float64 // how far a glimmer of new growth has climbed the tree, 0 to 1; 0 shows none
	Scale   float64 // the tree's scale; 0 takes the largest that fits the picture
}

// Same reports whether two views are the same picture.
func (v View) Same(o View) bool {
	return v.Variety.ID == o.Variety.ID && v.Growth == o.Growth && v.Moment == o.Moment && v.Hour == o.Hour && v.Scenery == o.Scenery &&
		v.Glimmer == o.Glimmer && v.Scale == o.Scale
}

// Hour returns the time of day that lights a scene, 0 to 24, in the steps the light moves in.
func Hour(now time.Time) float64 {
	return float64(now.Hour()) + float64(now.Minute()*hourSteps/60)/hourSteps
}

// Size returns the pixels of a 16:9 scene around a tree at a scale, both even and rounded up, so the tree has its room.
func Size(scale float64) (w, h int) {
	h = int(math.Ceil((art.H+spare)*scale/2)) * 2
	return int(math.RoundToEven(float64(h)*16/18)) * 2, h
}

// A Painter draws views. It keeps the last backdrop, and the last tree it drew in calm air, since both stay as they are
// for many pictures while petals fall past them. The zero Painter is ready to use.
type Painter struct {
	key     backdrop
	base    *art.Frame
	treeKey still
	tree    *art.Canvas
}

// A still is what a tree in calm air depends on. Its place follows from the picture's size and its scale.
type still struct {
	variety string
	growth  float64
	w, h    int
	scale   float64
	scenery bool
}

// A backdrop is what a painted backdrop depends on.
type backdrop struct {
	variety string
	w, h    int
	scale   float64
	sky     int // the hour in twelfths
	drift   int
}

// The hour moves in steps of five minutes and clouds in steps of three seconds, so the backdrop is painted anew no
// more often than that.
const (
	hourSteps = 12
	driftStep = 3
)

// scaleFor returns the largest scale a tree fits a picture at, leaving the scene its room where there is any to spare.
func scaleFor(w, h int, scenery bool) float64 {
	if scenery {
		if scale := art.Fit(w, h, spare); scale > 0 {
			return scale
		}
	}
	return art.Fit(w, h, 0)
}

// Draw returns a view as a picture w by h pixels: the tree standing at the foot of its scene, or alone on a transparent
// background. It returns an empty picture when no tree fits.
func (p *Painter) Draw(v View, w, h int) *art.Frame {
	scale := v.Scale
	if scale == 0 {
		scale = scaleFor(w, h, v.Scenery)
	}
	if scale == 0 {
		return art.NewScene(w, h, 0, 0, 1).Frame()
	}
	tw, th := art.Size(scale)
	ox, oy := (w-tw)/2, h-th
	if v.Scenery {
		oy -= int(math.RoundToEven(below * scale))
	}
	sky := art.SkyAt(art.Noon)
	if v.Scenery {
		step := math.Floor(v.Hour * hourSteps)
		sky = art.SkyAt(step / hourSteps)
		sky.Drift = math.Floor(v.Moment.T/driftStep) * driftStep
		if key := (backdrop{v.Variety.ID, w, h, scale, int(step), int(sky.Drift)}); p.base == nil || p.key != key {
			p.key, p.base = key, paint(v.Variety, art.NewScene(w, h, ox, oy, scale), sky)
		}
	}
	c := p.standing(v, still{v.Variety.ID, v.Growth, w, h, scale, v.Scenery}, ox, oy)
	v.Variety.Air(c, v.Growth, sky)
	glimmer(c, v.Glimmer)
	if !v.Scenery {
		return c.Frame()
	}
	return c.Develop(p.base, light(c, sky))
}

// standing returns a canvas with the view's tree drawn on it, its own canvas at pixel (ox, oy), or a copy of the kept
// tree in calm air.
func (p *Painter) standing(v View, key still, ox, oy int) *art.Canvas {
	calm := v.Moment.Calm()
	if !calm || p.tree == nil || p.treeKey != key {
		c := art.NewScene(key.w, key.h, ox, oy, key.scale).At(v.Moment)
		v.Variety.Draw(c, v.Growth)
		if !calm {
			return c
		}
		p.treeKey, p.tree = key, c
	}
	return p.tree.Clone().At(v.Moment)
}

// paint returns a variety's backdrop with the lantern standing in it.
func paint(v art.Variety, c *art.Canvas, sky art.Sky) *art.Frame {
	v.Backdrop(c, sky)
	x, y := lantern(c)
	c.Lantern(x, y, sky)
	c.Glow(x, y-3, 15, 11, 0xff9a4a, 0.34*sky.Dark)
	return c.Frame()
}

// lantern returns where the lantern stands: left of the tree, as far as the picture reaches.
func lantern(c *art.Canvas) (x, y float64) {
	x0, _, _, _ := c.Bounds()
	return max(x0+3.2, -5), 28.6
}

// light returns the light that falls on the tree: the sky's, warmed near the lantern after dark in bands.
func light(c *art.Canvas, sky art.Sky) func(i, j int, col art.Color) art.Color {
	const bands, reach = 7, 34.0
	lx, ly := lantern(c)
	var lights [bands + 1]art.Color
	for k := range lights {
		lights[k] = art.Mix(sky.Light, 0xffdca8, sky.Dark*float64(k)/bands)
	}
	return func(i, j int, col art.Color) art.Color {
		x, y := c.Center(i, j)
		near := 1 - math.Hypot(x-lx, (y-ly+3)*1.15)/reach
		k := int(bands*art.Clamp(near) + art.Checker(i, j)*0.9)
		return col.Under(lights[max(0, min(bands, k))])
	}
}

// glimmer draws new growth arriving: motes of light that rise from the soil and wind up into the crown.
func glimmer(c *art.Canvas, share float64) {
	const motes = 18
	if share <= 0 || share >= 1 {
		return
	}
	for k := range motes {
		t := share*1.5 - 0.5*art.Noise(k, 1, 931)
		if t <= 0 || t >= 1 {
			continue
		}
		spread := 2 + 13*t*art.Noise(k, 2, 931)
		x := art.W/2 + spread*math.Sin(t*7+float64(k)*2.4)
		i, j := c.Cell(x, 23-20*art.Smooth(t)*(0.6+0.4*art.Noise(k, 3, 931)))
		c.Shine(i, j, art.Mix(0xfff6c8, 0xffc85a, t))
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			c.Glaze(i+d[0], j+d[1], 0xffe08a, 0.5*(1-t))
		}
	}
}
