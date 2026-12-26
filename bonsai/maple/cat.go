package maple

import (
	"math"
	"slices"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// fur is a calico's coat by the letters her sprites are drawn in: white from lit to shade, orange, black, the pink of
// ears and nose, the dark line of a closed eye, and the amber of an open one.
var fur = []struct {
	letter rune
	col    art.Color
}{
	{'w', 0xfbf3e4},
	{'v', 0xcfc0cb},
	{'u', 0x8f7f9c},
	{'O', 0xf0a04c},
	{'o', 0xc9702f},
	{'K', 0x4b3f55},
	{'k', 0x2e2438},
	{'p', 0xd98a86},
	{'d', 0x3a2434},
	{'y', 0xd9b64a},
}

// A sprite is a drawing in whole pixels, one letter of fur each, '.' for none.
type sprite []string

// A cat is one size of the sleeping cat: her curled body; her ears, up or one turned, over her face, asleep or awake;
// the row of the body her head lies at, and how far she lifts it; the row that swells as she breathes; and the tip of
// her tail as she flicks it, with where it lies.
type cat struct {
	body                        sprite
	ears, turned, asleep, awake sprite
	headY, lift, waist          int
	tip                         sprite
	tipX, tipY                  int
}

// sizes is the smallest scale each of cats is drawn at.
var sizes = []float64{0, 0.9, 1.4, 2.3, 3.6}

// cats are the cat from the smallest size to the largest.
var cats = []cat{
	{body: sprite{".KO.", "wwwk"}, ears: sprite{"O"}, turned: sprite{"."}, waist: 1},
	{
		body: sprite{"...KOo..", ".wKKOww.", "wwwwwwvk", ".vwoKKk."},
		ears: sprite{"O.K"}, turned: sprite{"O.."}, asleep: sprite{"www"}, awake: sprite{"dwd"},
		headY: 1, waist: 2,
	},
	{
		body: sprite{"......wOOo..", "....wwOOowK.", "..vwwwwOowKK", ".vwwwwwwwwKk", ".vwwwwvvvwvk", ".vwwwvKKKKkk", "..uuuOookkk."},
		ears: sprite{"O...K"}, turned: sprite{"O...."},
		asleep: sprite{"OOwKK", "wdwdv", ".wpv."}, awake: sprite{"OOwKK", "wywyv", "wwpwv", ".wwv."},
		headY: 2, lift: 1, waist: 3,
		tip: sprite{"O", "O"}, tipX: 4, tipY: 5,
	},
	{
		body: sprite{
			"........wkKKOo.....",
			".....vwwwkKKKOOo...",
			"...vvwwwwkKKkOOoww.",
			"..vvwwwwwwkkwOOowwv",
			"..vwwwwwwwwwwwwwwvv",
			".vwwwwwwwwwwwwwwvvv",
			".vwwwwwwwvvvvvvkKKk",
			".vwwwwwwvkKKKKKKKkk",
			"..vwwwwvOOoKKKKkkk.",
			"...uuuuuooookkkkd..",
		},
		ears: sprite{"O......K", "OO....Kk"}, turned: sprite{"O.......", "OO....KK"},
		asleep: sprite{"OpOwwKpk", "OOwwwwKk", "wddwwddv", "wwwppwwv", ".vwwwwv."},
		awake:  sprite{"OpOwwKpk", "Owwwwwwk", "wydwwydv", "wddwwddv", ".wwppwv.", ".wwwwww."},
		headY:  2, lift: 2, waist: 5,
		tip: sprite{".O", "OO", "Oo"}, tipX: 7, tipY: 6,
	},
	{
		body: sprite{
			"............wwwkKKKKoo........",
			".........vwwwwwkKKKKKOOoo.....",
			".......vvwwwwwwkKKKKKOOOOoww..",
			"......vvwwwwwwwwkKKKkOOOOoowww",
			".....vvwwwwwwwwwwkkkwwOOOoowwv",
			"....vvwwwwwwwwwwwwwwwwwOoowwvv",
			"...vvwwwwwwwwwwwwwwwwwwwwwwwvv",
			"...vvwwwwwwwwwwwwwwwwwwwwwwvvv",
			"..vvwwwwwwwwwwwwwwwwwwwwwwvvvu",
			"..vvwwwwwwwwwwwwwwvvvvvvvvkkKk",
			"..vvwwwwwwwwwwwvvvkkKKKKKKKKKk",
			"..vvwwwwwwwwwvvkKKKKKKKKKKKKkk",
			"...vwwwwwwwwwvOOOOKKKKKKKKKkkk",
			"...vvwwwwwwwvOOOOoooKKKKKkkkk.",
			"....uuvvvvvuuoooooookkkkkkdd..",
		},
		ears:   sprite{"OO..........K.", "OOO........Kk.", "OpOO......KKkk", "OppOOwwwwKKppk"},
		turned: sprite{"OO............", "OOO..........K", "OpOO......KKKk", "OppOOwwwwKKkkk"},
		asleep: sprite{
			"OOOOOwwwwKKKKk",
			"OOOOwwwwwwKKKk",
			"OOOwwwwwwwwKkv",
			"wwdwwdwwdwwdwv",
			"wwwddwwwwddwwv",
			"wwwwwwppwwwwwv",
			".wwwwwvvwwwwv.",
			"..vvwwwwwwvv..",
		},
		awake: sprite{
			"OOOOwwwwwwKKKk",
			"OOOwwwwwwwKKKk",
			"OOOydwwwwydKkv",
			"wwwddwwwwddwwv",
			"wwwddwwwwddwvv",
			"wwwwwwppwwwwwv",
			".wwwwvvvvwwwv.",
			"..vwwwwwwwwv..",
			"..wwwwwwwwww..",
			"..wwwwwwwwww..",
		},
		headY: 3, lift: 3, waist: 7,
		tip: sprite{"..OO", ".OOO", ".OOo", "OOoo"}, tipX: 12, tipY: 10,
	},
}

// visitor paints the calico asleep at the right of the pot. She breathes, turns an ear or flicks the tip of her tail
// now and then, and once in a long while lifts her head, looks, blinks, and settles again.
func visitor(c *art.Canvas) {
	k := cats[0]
	for n, scale := range sizes {
		if c.Scale() >= scale {
			k = cats[n]
		}
	}
	t := c.Moment().T
	wide := len(k.body[0])
	i, j := c.Cell(43.4, 29.6)
	i, j = i-wide/2, j-len(k.body)+1
	c.Cast(43.6, 29.5, 0.6*float64(wide)/c.Scale(), 0.8)
	k.curl(c, i, j, math.Mod(t, 3.6) > 1.9)
	if happens(t, 7.3, 0.6, 1) {
		k.tip.paint(c, i+k.tipX, j+k.tipY)
	}
	ears, face, y := k.ears, k.asleep, j+k.headY
	if happens(t, 61, 5, 2) {
		y -= k.lift
		if !happens(t, 2.3, 0.2, 3) {
			face = k.awake
		}
	} else if happens(t, 8.9, 0.25, 4) {
		ears = k.turned
	}
	head := slices.Concat(ears, face)
	head.shade(c, i, y)
	head.paint(c, i, y)
}

// curl paints the cat's body with its top left at pixel (i, j), its back a pixel higher while it is full of breath.
func (k cat) curl(c *art.Canvas, i, j int, full bool) {
	if full {
		k.body[:k.waist].paint(c, i, j-1)
		k.body[k.waist-1:].paint(c, i, j+k.waist-1)
		return
	}
	k.body.paint(c, i, j)
}

// happens reports whether a thing that happens about once every period seconds and lasts a while is happening at t.
// It does not happen in a still picture.
func happens(t, period, lasts float64, salt int) bool {
	round := math.Floor(t / period)
	since := t - round*period - art.Noise(int(round), salt, 61)*(period-lasts)
	return t > 0 && since >= 0 && since < lasts
}

// paint paints a sprite with its top left at pixel (i, j).
func (s sprite) paint(c *art.Canvas, i, j int) {
	for row, letters := range s {
		for col, letter := range letters {
			for _, f := range fur {
				if f.letter == letter {
					c.Dab(i+col, j+row, f.col)
				}
			}
		}
	}
}

// shade darkens the white coat round a sprite, deepest under it, which lifts it off the coat behind it.
func (s sprite) shade(c *art.Canvas, i, j int) {
	for row, letters := range s {
		for col, letter := range letters {
			if letter == '.' {
				continue
			}
			for _, d := range [4][3]int{{0, -1, 1}, {-1, 0, 1}, {1, 0, 1}, {0, 1, 2}} {
				if x, y := i+col+d[0], j+row+d[1]; isWhite(c, x, y) {
					c.Dab(x, y, fur[d[2]].col)
				}
			}
		}
	}
}

// isWhite reports whether pixel (i, j) shows the white of the coat.
func isWhite(c *art.Canvas, i, j int) bool {
	col, ok := c.Get(i, j)
	return ok && (col == fur[0].col || col == fur[1].col)
}
