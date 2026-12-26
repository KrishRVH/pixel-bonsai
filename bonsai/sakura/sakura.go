// Package sakura draws a flowering cherry in full bloom, in spring.
//
// A cherry stone in a nursery pot grows into an informal upright tree: a strong S of a trunk in glossy red-brown bark,
// and spreading limbs that carry cloud masses of blossom with sky and dark twigs between them. It is in bronze young
// leaf until it breaks into bloom at Shaped, and it ends hollow, mossy, and weeping, propped on a crutch over
// a carpet of petals.
package sakura

import "github.com/KrishRVH/pixel-bonsai/art"

// Variety returns the sakura.
func Variety() art.Variety {
	return art.Variety{
		ID:        "sakura",
		Name:      "sakura",
		Icon:      "🌸",
		Signature: []art.Color{blossom[3], blossom[4], budTones[1]},
		Draw:      draw,
		Air:       air,
		Backdrop:  backdrop,
	}
}

// draw paints the sakura and its pot at age g.
func draw(c *art.Canvas, g float64) {
	if !art.From(g, art.YoungTree) {
		nurseryPot(c, g)
		seedling(c, g)
		return
	}
	t := grow(g)
	t.paintBack(c)
	trunk := t.paintWood(c)
	if art.From(g, art.ThickeningTrunk) {
		stand(c, g)
		bonsaiPot(c, g)
		garden(c, g)
	} else {
		nurseryPot(c, g)
	}
	t.paintAge(c, trunk)
	t.paintCrown(c)
}
