package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// flips are a petal's tumble at three sizes: its face, three quarters on, its edge, and its pale back.
var flips = [][]art.Stamp{
	{art.NewStamp("#"), art.NewStamp("+"), art.NewStamp("-"), art.NewStamp("+")},
	{art.NewStamp("+#", "#."), art.NewStamp("+#"), art.NewStamp(".-", "-."), art.NewStamp("+", "#")},
	{art.NewStamp(".+#", "+##", "#-."), art.NewStamp("++#", ".#-"), art.NewStamp("..-", "-#.", "-.."), art.NewStamp("+.", "+#", ".#")},
}

// size returns which of three sizes a small hand-drawn thing takes at a scale.
func size(scale float64) int {
	switch {
	case scale >= 3.6:
		return 2
	case scale >= 2.4:
		return 1
	}
	return 0
}

// air paints what moves around the tree: petals on the breeze, fireflies after dark, and a white-eye on its perch.
func air(c *art.Canvas, g float64, sky art.Sky) {
	petals(c, g)
	if art.From(g, art.ShowTree) && c.Scale() >= 0.9 {
		whiteEye(c, g, sky)
	}
	if sky.Dark > 0.5 {
		fireflies(c, sky)
	}
}

// petals paints the petals that let go of the crown, tumble down, and lie on the floor a while: a few from a young
// crown, and a steady drift from an old one.
func petals(c *art.Canvas, g float64) {
	n := int(art.Steps(g, []art.Step{
		art.At(art.LayeredPads, 3), art.At(art.Refined, 6), art.At(art.Mature, 10), art.At(art.Old, 14), art.At(art.Ancient, 19), art.At(art.Venerable, 26),
	}))
	if c.Scale() < 1.6 {
		n = (n + 1) / 2 // a petal is a big thing in a small picture
	}
	_, _, _, floor := c.Bounds()
	m := c.Moment()
	stamps := flips[size(c.Scale())]
	for k := range n {
		noise := func(salt int) float64 { return art.Noise(k, salt, 121) }
		at, turn, landed := art.Drift{
			X: -3 + 44*noise(1), Y: 5 + 11*noise(2), Floor: min(29.5+1.3*noise(3), floor-0.3),
			Speed: 1.5 + 0.9*noise(4), Wander: 0.8 + 0.8*noise(5), Rest: 4 + 5*noise(6), Salt: k,
		}.Fall(m)
		i, j := c.Cell(at.X, at.Y)
		frame := int(turn*2) & 3
		if landed {
			frame = 1
		}
		c.Stamp(stamps[frame], i, j, blossom, nil, 4+noise(7))
	}
}

// fireflies paints sparks that wander over the bank and under the boughs, each glowing and fading in its own time.
func fireflies(c *art.Canvas, sky art.Sky) {
	x0, _, x1, _ := c.Bounds()
	t := c.Moment().T
	for k := range 9 {
		a, b := art.Noise(k, 1, 122), art.Noise(k, 2, 122)
		x := max(x0, -8) + (min(x1, 56)-max(x0, -8))*(float64(k)+a)/9 + 1.8*math.Sin(t*0.31+6*a) + 0.7*math.Sin(t*0.83+9*b)
		y := 17 + 8*b + 1.1*math.Sin(t*0.47+8*a)
		glow := (0.55 + 0.45*math.Sin(t*1.3+20*b+1)) * (2*sky.Dark - 1)
		if glow < 0.25 {
			continue
		}
		c.Glow(x, y, 0.4+2/c.Scale(), 0.4+2/c.Scale(), 0xb8e86a, 0.5*glow)
		i, j := c.Cell(x, y)
		c.Shine(i, j, art.Mix(0x8fc24e, 0xf6ffb0, glow))
	}
}

// plumage is the white-eye's colors, by the letters its sprites are drawn with.
var plumage = map[rune]art.Color{
	'G': 0xa4b43c, // olive back, in the light
	'g': 0x74893a, // and in the shade
	'D': 0x4c5a3c, // wing
	'd': 0x33383c, // wing tips and tail
	'y': 0xead65a, // throat
	'b': 0xe6dccb, // breast
	's': 0xa99aa0, // the breast's shade
	'w': 0xffffff, // eye ring
	'k': 0x1c1626, // eye and bill
	'n': 0x5a5468, // the bill, end on
	'l': 0x574a56, // legs
}

// The rows every pose stands on, at the middle size and the largest.
const (
	legs    = "...l.l..."
	bigLegs = ".....l..l...dd"
	bigFeet = "....ll.ll....."
)

// A pose is one drawing of the white-eye at three sizes, looking left.
type pose [3][]string

var (
	// awake sits upright and looks along the bough.
	awake = pose{
		{".Gg.", "kwGd", ".ygD"},
		{"..GGG....", ".GwwGg...", "kkwkGGg..", ".yywGGDg.", ".ybbgDDD.", "..bbsgDDd", "...bs..dd", legs},
		{
			"...GGGG.......", "..GGGGGg......", ".GwwwGGGg.....", "kkwkwGGGGg....", ".kwwwGGGGGg...", "..yyyGGGGDgg..",
			"..yyybGGDDDgg.", "..ybbbgDDDDDd.", "...bbbbgDDDDdd", "....bbbssgDddd", ".....bss...ddd", bigLegs, bigFeet,
		},
	}
	// glancing has turned its head to look back over its wing.
	glancing = pose{
		{".Gg.", ".Gwk", ".ygD"},
		{"..GGG....", ".GGwwG...", ".GGkwn...", ".GyywGDg.", ".ybbgDDD.", "..bbsgDDd", "...bs..dd", legs},
		{
			"...GGGG.......", "..GGGGGG......", "..GGGwwwG.....", ".GGGwkwkk.....", ".GGGGwwwk.....", "..yGGGyyyDgg..",
			"..yybGGyDDDgg.", "..ybbbgDDDDDd.", "...bbbbgDDDDdd", "....bbbssgDddd", ".....bss...ddd", bigLegs, bigFeet,
		},
	}
	// asleep is a ball of fluff with its bill under its wing.
	asleep = pose{
		{"....", ".GGg", ".bgD"},
		{".........", "...GGg...", "..GGGGg..", ".GGggGDg.", ".bGgDDDg.", ".bbssgDDd", "..bss..dd", legs},
		{
			"..............", "..............", ".....GGGg.....", "...GGGGGGgg...", "..GGGGGGGGgg..", "..GGgggGGDDg..",
			".bGGggdGDDDgg.", ".bbGGggDDDDDd.", ".bbbbbssgDDDdd", "..bbbssssgDddd", "...bbsss...ddd", bigLegs, bigFeet,
		},
	}
)

// whiteEye paints a Japanese white-eye on the low right bough: by day it looks about, turns, and hops along a little,
// and at night it sleeps.
func whiteEye(c *art.Canvas, g float64, sky art.Sky) {
	const spell = 2.3 // seconds it holds still for
	t := c.Moment().T
	beat := int(math.Floor(t / spell))
	since := t - float64(beat)*spell
	look, flip, hop := awake, false, 0
	perch := 0.36
	switch {
	case sky.Dark > 0.6:
		look = asleep
	case t > 0:
		spot := func(beat int) float64 { return 0.26 + 0.1*float64(int(art.Noise(beat/2, 1, 123)*3)) }
		perch = spot(beat)
		if since < 0.22 && spot(beat-1) != perch {
			hop = max(1, int(math.RoundToEven(0.4*c.Scale())))
			perch = (perch + spot(beat-1)) / 2
		}
		flip = art.Noise(beat/2, 2, 123) < 0.4
		if art.Noise(beat, 3, 123) < 0.45 {
			look = glancing
		}
	}
	tr := grow(g)
	bough := tr.boughs[lowRight]
	at := bough.path.Along(perch)
	i, j := c.Cell(at.X, at.Y-bough.width(perch)/2)
	sprite(c, look[size(c.Scale())], i, j-hop, flip)
}

// sprite paints rows of plumage standing on pixel (i, j), mirrored when flip is set.
func sprite(c *art.Canvas, rows []string, i, j int, flip bool) {
	for dj, row := range rows {
		for di, r := range row {
			if r == '.' {
				continue
			}
			x := di - len(row)/2
			if flip {
				x = -x
			}
			c.Dab(i+x, j+dj-len(rows)+1, plumage[r])
		}
	}
}
