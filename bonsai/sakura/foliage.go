package sakura

import (
	"cmp"
	"math"
	"slices"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// blossom runs from the plum of a cloud's underside through orchid, rose, and pink to shell and warm white.
	blossom = art.Tones{0x55305f, 0x84467f, 0xb8629a, 0xe287ab, 0xf5adc3, 0xfccfd4, 0xfff0ea}
	// heartTones are the deep pink middle of an open flower.
	heartTones = art.Tones{0x7a2c62, 0xa63a74, 0xcf4f86, 0xe0709c}
	// budTones are closed buds, from their bronze cup to the pink tip.
	budTones = art.Tones{0x8c2f52, 0xd8487f, 0xf07ba4}
	// youngLeaf is the bronze of leaves just out, turning to fresh green in the light.
	youngLeaf = art.Tones{0x35252e, 0x5b4034, 0x7b6a38, 0x93933f, 0xb8bf5a, 0xe0e08a}
)

// A kind is what a puff is made of: its tones, and the marks its surface is dabbed on with.
type kind struct {
	tones, heart art.Tones
	marks        []art.Stamp // petals too shaded or too crowded to make out
	open         []art.Stamp // whole flowers or leaves, where the light picks them out
	ceiling      float64     // the highest level a mark that is not a whole flower takes
	whole        []art.Stamp // flowers near enough to make out petal by petal, spread over the marks
	opened       float64     // the share of marks in the light that are whole flowers
	gap          float64     // pixels between marks
	ball         float64     // the radius in units of the balls a puff is heaped from
}

var (
	specks = []art.Stamp{art.NewStamp("#"), art.NewStamp("#"), art.NewStamp("##")}
	dabs   = []art.Stamp{art.NewStamp("##", "##"), art.NewStamp("##", "#."), art.NewStamp(".#", "##"), art.NewStamp("+#", "##")}
	tufts  = []art.Stamp{
		art.NewStamp("+#.", "###", ".#-"), art.NewStamp(".#", "##", "#-"), art.NewStamp(".+#", "###", "##."), art.NewStamp("+##", "##-"),
	}
	smallFlowers = []art.Stamp{art.NewStamp(".+.", "+*#", ".#."), art.NewStamp("+.#", ".*.", "#.#"), art.NewStamp("++.", "#*#", ".#.")}
	sprays       = []art.Stamp{
		art.NewStamp(".+#.", "+###", "###-", ".#-."), art.NewStamp("+#..", "###.", ".##-"), art.NewStamp("..+#", ".+##", "###-", "##-."),
		art.NewStamp(".+#.", "####", ".#--"),
	}
	flowers = []art.Stamp{
		art.NewStamp("...++..", "..+##+.", "++-##++", "+##**##", ".+-**-.", ".+#-##+", "..++.+."),
		art.NewStamp("..++...", ".+##+++", ".-##-#+", "+#**##.", "+#**-..", ".+-##+.", "...++.."),
		art.NewStamp(".++.++.", "+##-##+", ".##**-.", "+#-**#+", "++.-##+", "...++.."),
		art.NewStamp(".+++.", "+###+", "+#*#+", ".-*-."),
	}
	leafDabs  = []art.Stamp{art.NewStamp("+#", "#-"), art.NewStamp("+#.", ".#-"), art.NewStamp("#+", "-#")}
	leafMarks = []art.Stamp{
		art.NewStamp("..+#", "+##-", "#-.."), art.NewStamp("+..", "+#.", ".#-", "..-"), art.NewStamp(".+", "+#", "#-", "-."),
		art.NewStamp("++..", ".##-", "...-"),
	}
)

// bloomAt returns what blossom is dabbed on with at a scale.
func bloomAt(scale float64) kind {
	k := kind{tones: blossom, heart: heartTones, marks: specks, gap: 1.2, ball: 2.3, ceiling: 6}
	switch {
	case scale >= 3.8:
		k.marks, k.whole, k.gap, k.ball = sprays, flowers, 3.4, 1.55
	case scale >= 2.6:
		k.marks, k.open, k.opened, k.gap, k.ball = tufts, smallFlowers, 0.08, 2.5, 1.6
	case scale >= 1.6:
		k.marks, k.gap, k.ball = dabs, 1.8, 1.8
	}
	return k
}

// leafAt returns what young leaves are dabbed on with at a scale.
func leafAt(scale float64) kind {
	k := kind{tones: youngLeaf, marks: specks, gap: 1.3, ball: 1.7, ceiling: 5}
	switch {
	case scale >= 3.8:
		k.marks, k.gap, k.ball = leafMarks, 3, 1.3
	case scale >= 1.6:
		k.marks, k.gap, k.ball = leafDabs, 2.1, 1.4
	}
	return k
}

// A ball is one heap of blossom in a puff, the unit the wind moves.
type ball struct {
	x, y, r float64
	nx, ny  float64 // where it stands in its puff, in radii
	salt    int
}

// balls heaps a puff from balls, from the top down, so each ball's lit crown lies over the shade of the one behind.
func (p puff) balls(r float64, salt int) []ball {
	stepX, stepY := r*1.15, r*0.8
	rows, cols := int(math.Ceil(p.ry/stepY)), int(math.Ceil(p.rx/stepX))
	var out []ball
	for row := -rows; row <= rows; row++ {
		for col := -cols; col <= cols; col++ {
			n := func(k int) float64 { return art.Noise(col, row, salt*17+k) }
			x := (float64(col) + 0.5*float64(row&1) + 0.5*(n(1)-0.5)) * stepX
			y := (float64(row) + 0.5*(n(2)-0.5)) * stepY
			nx, ny := x/p.rx, y/p.ry
			if ny > 0 {
				ny *= 1.7 // a cloud is flat underneath
			}
			if d := nx*nx + ny*ny; d > 0.8 {
				continue
			}
			if ny > 0.1 && n(4) < 0.16 {
				continue // a gap the sky and the twigs show through
			}
			out = append(out, ball{p.x + x, p.y + y, r * (0.8 + 0.45*n(3)), nx, ny, salt*101 + col*13 + row})
		}
	}
	slices.SortStableFunc(out, func(a, b ball) int { return cmp.Compare(a.y, b.y) })
	return out
}

// shade returns the shade of a point on a ball: its own roundness on top of the puff's.
func (b ball) shade(nx, ny float64) float64 {
	return 0.52*art.Lit(nx, ny) + 0.48*art.Lit(b.nx*0.9, b.ny*0.9)
}

// level returns the level among a kind's tones for a shade, with most of the run given to the lit half.
func (k kind) level(shade, lift float64) float64 {
	top := float64(len(k.tones) - 1)
	return max(0, min(top, top*art.Smooth((shade-0.24)/0.78)+lift))
}

// A dab is one mark of a ball.
type dab struct {
	i, j  int
	level float64
	stamp art.Stamp
}

// paintBall paints a ball: a dark ragged body, then its marks from the darkest to the lightest.
func paintBall(c *art.Canvas, b ball, k kind, lift float64) {
	di, dj := c.Sway(b.x, b.y, b.salt)
	if b.y > soilY-2 {
		di, dj = 0, 0 // moss holds still
	}
	s := c.Scale()
	cx, cy, rx, ry := b.x*s, b.y*s, b.r*s, b.r*0.86*s
	for j := int(math.Floor(cy - ry)); j <= int(math.Ceil(cy+ry)); j++ {
		for i := int(math.Floor(cx - rx)); i <= int(math.Ceil(cx+rx)); i++ {
			nx, ny := (float64(i)+0.5-cx)/rx, (float64(j)+0.5-cy)/ry
			edge := 0.72 + 0.34*art.Grain(float64(i)/2.3, float64(j)/2.3, b.salt)
			if nx*nx+ny*ny < edge*edge {
				c.Put(i+di, j+dj, k.tones, k.level(b.shade(nx, ny), lift-1.2))
			}
		}
	}
	for _, d := range b.dabs(k, cx, cy, rx, ry, lift) {
		c.Stamp(d.stamp, d.i+di, d.j+dj, k.tones, k.heart, d.level)
	}
	if len(k.whole) > 0 {
		b.flowers(c, k, cx+float64(di), cy+float64(dj), rx, ry, lift)
	}
}

// flowers paints whole flowers over a ball's marks, apart from each other, each with a pixel of shade below it.
func (b ball) flowers(c *art.Canvas, k kind, cx, cy, rx, ry, lift float64) {
	const apart = 8.0
	for row := -2; row <= 2; row++ {
		for col := -2; col <= 2; col++ {
			n := func(salt int) float64 { return art.Noise(col, row, b.salt*37+salt) }
			x := (float64(col) + 0.5*float64(row&1) + 0.4*(n(1)-0.5)) * apart
			y := (float64(row) + 0.4*(n(2)-0.5)) * apart * 0.9
			nx, ny := x/rx, y/ry
			level := min(k.level(b.shade(nx, ny), lift), 5)
			if nx*nx+ny*ny > 1 || level < 2.2 || n(3) < 0.25 {
				continue
			}
			stamp := k.whole[int(n(4)*float64(len(k.whole)))]
			i, j := int(math.Floor(cx+x)), int(math.Floor(cy+y))
			c.Stamp(stamp, i+1, j+1, k.tones, nil, level-2.4)
			c.Stamp(stamp, i, j, k.tones, k.heart, level)
		}
	}
}

// dabs places a ball's marks on a staggered grid and sorts them from dark to light.
func (b ball) dabs(k kind, cx, cy, rx, ry, lift float64) []dab {
	var out []dab
	rows, cols := int(math.Ceil(ry/(k.gap*0.85)))+1, int(math.Ceil(rx/k.gap))+1
	for row := -rows; row <= rows; row++ {
		for col := -cols; col <= cols; col++ {
			n := func(salt int) float64 { return art.Noise(col, row, b.salt*31+salt) }
			x := (float64(col) + 0.5*float64(row&1) + 0.6*(n(1)-0.5)) * k.gap
			y := (float64(row) + 0.6*(n(2)-0.5)) * k.gap * 0.85
			nx, ny := x/rx, y/ry
			if nx*nx+ny*ny > 1 {
				continue
			}
			shade := b.shade(nx, ny)
			if n(3) > 0.45+0.9*shade {
				continue // the dark body shows between petals in the shade
			}
			level := min(k.level(shade+0.10*(n(4)-0.5), lift), k.ceiling)
			stamps := k.marks
			if level > 3 && n(5) < k.opened {
				stamps, level = k.open, min(level+0.8, float64(len(k.tones)-1))
			}
			out = append(out, dab{int(math.Floor(cx + x)), int(math.Floor(cy + y)), level, stamps[int(n(6)*float64(len(stamps)))]})
		}
	}
	slices.SortStableFunc(out, func(a, b dab) int { return cmp.Compare(a.level, b.level) })
	return out
}

// kindAt returns what the tree's puffs are made of at its age: young leaf, and from Shaped on, blossom.
func (t tree) kindAt(scale float64) kind {
	if art.From(t.g, art.Shaped) {
		return bloomAt(scale)
	}
	return leafAt(scale)
}

// paintBack paints the far side of the crown, in shade behind the wood.
func (t tree) paintBack(c *art.Canvas) {
	if !art.From(t.g, art.LayeredPads) {
		return
	}
	k := t.kindAt(c.Scale())
	for n, p := range []puff{{x: 30.4, y: 9.6, rx: 3, ry: 1.7}, {x: 17, y: 12.4, rx: 2.4, ry: 1.3}, {x: 22.6, y: 7, rx: 2.4, ry: 1.3}} {
		for _, b := range p.balls(k.ball, 50+n) {
			paintBall(c, b, k, -2.4)
		}
	}
}

// paintCrown paints the crown over the wood: the shade it casts, its weeping sprays, its twigs, and its puffs.
func (t tree) paintCrown(c *art.Canvas) {
	k := t.kindAt(c.Scale())
	for n, p := range t.puffs {
		c.Shadow(p.x+0.5, p.y+0.9*p.ry, p.rx*0.9, p.ry*0.9, 1.3, n)
	}
	for n, s := range t.sprays {
		s.paint(c, k, n)
	}
	for n, p := range t.puffs {
		if c.Scale() >= 1.6 {
			t.twigs(c, p, n)
		}
		for _, b := range p.balls(k.ball, n+1) {
			paintBall(c, b, k, p.lift)
		}
	}
	if !art.From(t.g, art.Shaped) {
		t.buds(c)
	}
}

// twigs paints the fork that carries a puff, from its bough into it.
func (t tree) twigs(c *art.Canvas, p puff, salt int) {
	from := t.trunk.path.Along(1)
	if p.on != apex {
		from = t.boughs[p.on].path.Along(0.62)
	}
	for k, to := range []art.Point{{X: -0.6, Y: 0.1}, {X: 0, Y: -0.3}, {X: 0.6, Y: 0.1}} {
		end := art.Point{X: p.x + to.X*p.rx, Y: p.y + to.Y*p.ry}
		mid := art.Point{X: (from.X + end.X) / 2, Y: (from.Y+end.Y)/2 + 0.5}
		c.Stroke(art.Stroke{Path: art.Spline([]art.Point{from, mid, end}, 4), Width: art.Taper(0.6, 0.2), Tones: bark[:4], Salt: salt*3 + k})
	}
}

// buds paints the buds that stand out from the young leaves: a few at first, and a crownful before it blooms.
func (t tree) buds(c *art.Canvas) {
	n := int(art.Lerp(t.g, []art.Step{art.At(art.YoungTree, 2), art.At(art.FirstWiring, 3), art.At(art.FirstStyling, 9), art.At(art.Shaped, 22)}))
	flower := bloomAt(c.Scale()).marks[0]
	for m, p := range t.puffs {
		for k := range n {
			a, r := 2*math.Pi*art.Noise(k, m, 91), 0.95*math.Sqrt(art.Noise(k, m, 92))
			x, y := p.x+p.rx*r*math.Cos(a), p.y+p.ry*r*math.Sin(a)*0.8-0.1
			di, dj := c.Sway(x, y, m)
			i, j := c.Cell(x, y)
			if k%3 == 2 && art.From(t.g, art.FirstStyling) {
				c.Stamp(flower, i+di, j+dj, blossom, heartTones, 5) // the first to open
				continue
			}
			c.Dab(i+di, j+dj, budTones[1])
			if c.Scale() >= 2 {
				c.Dab(i+di, j+dj+1, budTones[0])
			}
			if c.Scale() >= 3.6 {
				c.Dab(i+di, j+dj-1, budTones[2])
			}
		}
	}
}

// paint paints a weeping spray: a thin shoot that arches out and hangs, with blossom in bunches that thin toward the
// tip. The wind swings its tip the furthest.
func (s spray) paint(c *art.Canvas, k kind, salt int) {
	line := art.Spline([]art.Point{
		s.from,
		{X: s.from.X + s.lean*0.8, Y: s.from.Y + s.long*0.2},
		{X: s.from.X + s.lean*1.1, Y: s.from.Y + s.long*0.6},
		{X: s.from.X + s.lean, Y: s.from.Y + s.long},
	}, 8)
	m := c.Moment()
	swing := c.Breeze(s.from.X) * c.Scale() * 1.1 * (0.5 + 0.5*math.Sin(m.T*2.6-float64(salt)))
	steps := int(s.long * c.Scale())
	for n := range steps + 1 {
		f := float64(n) / float64(steps)
		p := line.Along(f)
		i, j := c.Cell(p.X, p.Y)
		i += int(math.RoundToEven(swing * f * f))
		c.Put(i, j, bark, 1.6)
		if float64(n) < k.gap || math.Mod(float64(n), max(1, k.gap*0.45)) >= 1 {
			continue
		}
		side := int(math.RoundToEven((art.Noise(n, salt, 93) - 0.5) * k.gap * 2 * (1 - 0.7*f)))
		level := 5 - 2*f + 1.4*(art.Noise(n, salt, 94)-0.5) - 0.5*float64(side)
		c.Stamp(k.marks[int(art.Noise(n, salt, 95)*float64(len(k.marks)))], i+side, j, k.tones, k.heart, level)
	}
}
