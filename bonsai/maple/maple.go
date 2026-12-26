// Package maple draws a Japanese maple in peak autumn color: a smooth gray trunk that forks low, fine twigs, and
// leaves in flat tiers with air between them, from green through scarlet to gold.
package maple

import "github.com/KrishRVH/pixel-bonsai/art"

// Variety returns the maple.
func Variety() art.Variety {
	return art.Variety{
		ID: "maple", Name: "maple", Icon: "🍁",
		Signature: art.Tones{scarlet[3], scarlet[4], scarlet[5], scarlet[6]},
		Draw:      draw, Air: air, Backdrop: backdrop,
	}
}

// draw paints the tree at age g from the back forward: what it stands on, the tiers behind the trunk, wood and what
// lies on the soil, and the tiers in front.
func draw(c *art.Canvas, g float64) {
	vessel(c, g)
	if !art.From(g, art.YoungTree) {
		seedling(c, g)
		return
	}
	t := grow(g)
	t.foliage(c, true)
	planted := c.Layer()
	t.wood(planted)
	t.ground(planted)
	c.Overlay(planted, func(_, j int) bool { return (float64(j)+0.5)/c.Scale() < rimY })
	t.prop(c)
	t.shade(c)
	t.rope(c)
	t.foliage(c, false)
	litter(c, g)
}
