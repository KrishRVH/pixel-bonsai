package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

var (
	// rope is rice straw: the ties of a whip and the pads of the crutch.
	rope = art.Tones{0x5f4636, 0x927148, 0xc9a765, 0xeedb9c}
	// timberTones are the weathered post of the crutch.
	timberTones = art.Tones{0x2b2130, 0x4c3c40, 0x75604f, 0xa58c68}
	// pit is the dark inside a hollow trunk.
	pit = art.Tones{0x110a18, 0x24142a, 0x40203a, 0x662f42}
)

// paintAge paints what the years do to the trunk: bare wood, a hollow, and a crutch under the longest bough. It takes
// the trunk's pixels.
func (t tree) paintAge(c *art.Canvas, trunk []art.StrokeCell) {
	if art.From(t.g, art.Old) && c.Scale() >= 1.3 {
		t.bareWood(c, trunk)
	}
	if art.From(t.g, art.Ancient) {
		t.hollow(c)
		t.crutch(c)
	}
}

// bareWood paints a strip of the trunk's bark gone to silver wood, and the dead stub of a branch above it.
func (t tree) bareWood(c *art.Canvas, trunk []art.StrokeCell) {
	top := float64(len(deadwood) - 1)
	strip := func(q art.StrokeCell) (float64, bool) {
		in := art.Smooth((q.F-0.42)/0.1) * art.Smooth((0.72-q.F)/0.1) // how open the wound is there
		mid := -0.1 + 0.3*math.Sin(q.F*14)
		ragged := 0.7 + 0.6*art.Grain(q.U*0.9, math.Copysign(1, q.Across-mid)*3, 60)
		off := math.Abs(q.Across-mid) / (0.36 * in * ragged)
		return off, in > 0.02 && off < 1.35
	}
	for _, q := range trunk {
		off, ok := strip(q)
		switch {
		case !ok:
			continue
		case off > 1:
			c.Put(q.I, q.J, bark, 1.4) // the living bark rolls in at the wound's edge
			continue
		}
		level := top*art.Smooth(q.Shade*1.2-0.15) - 0.9
		switch line := art.Grain((q.Across*q.Half+0.1*q.U)*2.2, q.U*0.35, 61); {
		case line < 0.33:
			level -= 1.3
		case line > 0.7:
			level += 0.6
		}
		c.Put(q.I, q.J, deadwood, max(0, level))
	}
	if c.Scale() < 1.6 {
		return // too small for a stub to read as one
	}
	at := t.trunk.path.Along(0.62)
	for _, tine := range []struct{ x, y, mid, width, tip float64 }{{-1.5, -1.9, -0.7, 1.4, 0.7}, {-1.3, -2.8, -0.8, 0.9, 0.15}} {
		line := art.Spline([]art.Point{{X: at.X - 0.3, Y: at.Y - 0.2}, {X: at.X + tine.mid, Y: at.Y - 1.1}, {X: at.X + tine.x, Y: at.Y + tine.y}}, 5)
		c.Stroke(art.Stroke{Path: line, Width: art.Taper(tine.width, tine.tip), Tones: deadwood[:4], Salt: 62})
	}
}

// hollow paints the hole time has opened low in the trunk: a rolled lip of bark round darkness, with moss on its sill.
func (t tree) hollow(c *art.Canvas) {
	at := t.trunk.path.Along(0.1)
	x, y := at.X, at.Y-0.35
	c.Blob(art.Blob{X: x, Y: y, RX: 1.4, RY: 1.85, Tones: bark[1:], Lump: 0.26, Salt: 61, Where: aboveSoil})
	c.Blob(art.Blob{X: x + 0.15, Y: y + 0.1, RX: 0.92, RY: 1.4, Tones: pit, Lump: 0.3, Salt: 61, Where: aboveSoil, Skin: func(px, _, _ float64) float64 {
		return 2.6*(px-x)/1.2 - 1.4 // light reaches in only to the far wall
	}})
	mossAt(c, x+0.1, y+1.7, 1.2, 0.5, 65)
}

// aboveSoil reports whether a point stands clear of the soil.
func aboveSoil(_, y float64) bool { return y < soilY-0.1 }

// crutch paints the forked post that holds up the low left bough, bound in straw where they meet.
func (t tree) crutch(c *art.Canvas) {
	at := t.boughs[lowLeft].path.Along(0.62)
	foot := art.Point{X: max(at.X+0.7, 13.8), Y: soilY + 0.1}
	c.Stroke(art.Stroke{Path: art.Path{foot, {X: at.X, Y: at.Y + 0.8}}, Width: art.Taper(0.85, 0.7), Tones: timberTones, Salt: 66})
	c.Stroke(art.Stroke{Path: art.Path{{X: at.X - 1.3, Y: at.Y + 0.7}, {X: at.X + 1.3, Y: at.Y + 0.5}}, Width: art.Taper(0.7, 0.7), Tones: timberTones, Salt: 67})
	twist(c, art.Path{{X: at.X - 0.8, Y: at.Y + 0.1}, {X: at.X + 0.8, Y: at.Y}}, 1.1)
}

// twist paints a length of straw rope, its strands wound at a slant.
func twist(c *art.Canvas, path art.Path, width float64) {
	for _, q := range c.Trace(path, art.Taper(width, width)) {
		turn := q.U/(0.62*width) + 0.45*q.Across
		level := 3.4*q.Shade - 0.4
		if math.Abs(q.F-0.5) > 0.42 {
			level-- // where it goes round the back
		}
		if turn-math.Floor(turn) < 0.32 {
			level -= 1.5
		}
		c.Put(q.I, q.J, rope, max(0, level))
	}
}
