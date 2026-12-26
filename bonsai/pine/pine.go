// Package pine draws black pine: a powerful plated trunk that leans and recovers, flat clouds of needles with clear air
// between them, and a sea coast behind it.
package pine

import "github.com/KrishRVH/pixel-bonsai/art"

// The tones of the tree, shadow to lit.
var (
	needles   = art.Tones{0x0f2130, 0x143844, 0x1b534f, 0x2b7354, 0x539650, 0x93bd58, 0xd8e58c} // blue-black, teal, pine, to pale tips
	fresh     = art.Tones{0x2f6b4e, 0x5c9c52, 0x9cc75e, 0xdcec96}                               // a sprout and its first needles
	bark      = art.Tones{0x1b1220, 0x35222b, 0x573834, 0x7f5445, 0xa97a56, 0xd0a474, 0xeccf9e} // fissure, maroon, rose-brown, ochre, to a plate's lit edge
	slate     = art.Tones{0x2a2c3c, 0x3d4456, 0x566174}                                         // the bounce light along bark's shadow side
	greenStem = art.Tones{0x4a5a34, 0x7a8a48, 0xb0b468}                                         // a stem in its first year
	candle    = art.Tones{0x9aa88c, 0xd9d8b0, 0xf8f2d2}                                         // a spring candle
	rust      = art.Tones{0x7a4632, 0xa86a42, 0xc98f5a}                                         // a candle's tip, a seed's case, dry needles
	conescale = art.Tones{0x33201f, 0x6b4431, 0xa1704a, 0xd2a470}                               // a ripe cone
	copper    = art.Tones{0x7a2f18, 0xbf5420, 0xe8782a, 0xfb9f42}                               // training wire
	dead      = art.Tones{0x55484f, 0x8a7c7a, 0xbdb0a0, 0xe5dac4, 0xfdf8e8}                     // deadwood, silver to cream
)

// Variety returns the black pine.
func Variety() art.Variety {
	return art.Variety{
		ID: "black-pine", Name: "black pine", Icon: "🌲", Signature: needles[2:5],
		Draw: draw, Air: air, Backdrop: backdrop,
	}
}

// draw paints the tree at age g with its pot: what stands behind the trunk, the trunk, the pot over its foot, and the
// pads in front.
func draw(c *art.Canvas, g float64) {
	if !art.From(g, art.Whip) {
		infant(c, g)
		return
	}
	t := grow(g)
	bed(c, g)
	t.backPads(c)
	t.deadLimbs(c)
	t.limbs(c)
	if !art.From(g, art.YoungTree) {
		t.stake(c)
	}
	t.trunk(c)
	ground(c, g)
	t.pads(c)
	t.cones(c)
}
