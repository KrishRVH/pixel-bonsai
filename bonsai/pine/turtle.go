package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The tones of the turtle, shadow to lit.
var (
	shell = art.Tones{0x221b20, 0x43332b, 0x6b4f37, 0x967246, 0xc49c5c, 0xe9cd8c}
	skin  = art.Tones{0x222d2c, 0x3d5040, 0x67794c, 0x9ba561, 0xd6d58c}
)

// A sprite is a small picture drawn by hand. Its rows hold one character a pixel: '0' to '5' for the shell's tones,
// 'a' to 'e' for the skin's, 'x' for the eye, and '.' for no pixel.
type sprite []string

// paint paints a sprite with its top left at pixel (i, j). When shut is set, a lid covers the eye.
func (s sprite) paint(c *art.Canvas, i, j int, shut bool) {
	for dj, row := range s {
		for di, r := range row {
			switch {
			case r == '.':
			case r == 'x' && shut:
				c.Put(i+di, j+dj, skin, 1)
			case r == 'x':
				c.Put(i+di, j+dj, shell, 0)
			case r >= 'a':
				c.Put(i+di, j+dj, skin, float64(r-'a'))
			default:
				c.Put(i+di, j+dj, shell, float64(r-'0'))
			}
		}
	}
}

// A pose is a head and neck, and where its top left lies on the body.
type pose struct {
	head   sprite
	di, dj int
}

// A figure is the turtle at a size: its body, and its head held up, stretched toward the sun, and drawn in.
type figure struct {
	scale            float64
	body             sprite
	up, long, tucked pose
}

// figures are the turtle's sizes, for the scales from each one's on.
var figures = []figure{
	{
		body: sprite{
			"343",
			"b.b",
		},
		up:     pose{sprite{"d"}, 3, 0},
		long:   pose{sprite{"d", "c"}, 3, -1},
		tucked: pose{sprite{"c"}, 3, 1},
	},
	{
		scale: 0.9,
		body: sprite{
			".343.",
			"34321",
			".b.b.",
		},
		up:     pose{sprite{"d", "c"}, 5, 0},
		long:   pose{sprite{"d", "c", "b"}, 5, -1},
		tucked: pose{sprite{"c"}, 5, 1},
	},
	{
		scale: 1.9,
		body: sprite{
			"...23332...",
			"..3443321..",
			".344133121.",
			".431331211.",
			"a443244321.",
			"..bcb..bcb.",
		},
		up:     pose{sprite{".cdd.", ".dxdd", ".ccc.", "bcb..", "bb..."}, 9, 0},
		long:   pose{sprite{"..cdd", "..dxd", "..ccc", ".bdb.", ".bc..", "bb..."}, 9, -1},
		tucked: pose{sprite{"cd", "xc"}, 10, 3},
	},
	{
		scale: 3.6,
		body: sprite{
			"......23332.......",
			"....2344143321....",
			"...344441443321...",
			"..34444314433211..",
			"..14433113332111..",
			".3311111111111221.",
			".4433244324432211.",
			"a.1222112221111bb.",
			".abcb......bccb...",
			".bccb......bcdcb..",
		},
		up: pose{sprite{
			"....cdd.",
			"...cdxdd",
			"...cdddc",
			"..bcccb.",
			".bcdb...",
			"bcdb....",
			"bbb.....",
		}, 14, 0},
		long: pose{sprite{
			".....cdd.",
			"....cdxdd",
			"....cdddc",
			"....cccb.",
			"...bdcb..",
			"...bdb...",
			"..bcdb...",
			".bcdb....",
			"bbbb.....",
		}, 14, -2},
		tucked: pose{sprite{
			"cdd.",
			"dxdd",
			"bccb",
		}, 15, 5},
	},
}

// turtle paints a pond turtle basking on the stand beside the pot. By day it blinks, and now and then stretches its
// neck to the light; at night it draws its head in and sleeps.
func turtle(c *art.Canvas, sky art.Sky) {
	f := figures[0]
	for k := range figures {
		if c.Scale() >= figures[k].scale {
			f = figures[k]
		}
	}
	c.Shadow(40.4, potFoot+0.1, 2.6, 0.5, 1, 7)
	i, j := c.Cell(38, potFoot-0.1)
	j -= len(f.body)
	t := c.Moment().T
	head, shut := f.up, math.Mod(t+2.6, 4.7) < 0.2
	switch asleep := sky.Dark > 0.6; {
	case asleep:
		head, shut = f.tucked, true
	case math.Mod(t, 19) > 13:
		head = f.long
	}
	head.head.paint(c, i+head.di, j+head.dj, shut)
	f.body.paint(c, i, j, shut)
}
