package art

import (
	"cmp"
	"math"
	"slices"
)

// A Stamp is a small mark placed by hand, a leaf or a blossom, painted in whole pixels at any scale. Its rows hold
// one character a pixel: '#' at the leaf's own tone, '+' a tone lighter, '-' a tone darker, '*' in the accent tones,
// and '.' for no pixel.
type Stamp struct {
	marks []mark
}

type mark struct {
	di, dj int
	lift   float64
	accent bool
}

// NewStamp returns the stamp its rows draw, centered on the pixel it is placed at.
func NewStamp(rows ...string) Stamp {
	var s Stamp
	for j, row := range rows {
		for i, r := range row {
			m := mark{di: i - len(row)/2, dj: j - len(rows)/2, accent: r == '*'}
			switch r {
			case '.':
				continue
			case '+':
				m.lift = 1
			case '-':
				m.lift = -1
			}
			s.marks = append(s.marks, m)
		}
	}
	return s
}

// Stamp paints a stamp at pixel (i, j) at a level of tones. Its accent marks take the accent tones at the same share
// of the way up, or the leaf's own tones when accent is nil.
func (c *Canvas) Stamp(s Stamp, i, j int, tones, accent Tones, level float64) {
	for _, m := range s.marks {
		t, at := tones, max(0, level+m.lift)
		if m.accent && accent != nil {
			t, at = accent, (level+0.5)/float64(len(tones))*float64(len(accent))-0.5
		}
		c.Put(i+m.di, j+m.dj, t, at)
	}
}

// Foliage is how a kind of leaf masses together: its tones, the leaves it is stamped from, and how thickly they sit.
type Foliage struct {
	Tones  Tones
	Leaves []Stamp // the marks a clump is stamped from, picked by noise
	Gap    float64 // pixels between leaves; 0 takes 2.4
	Fill   float64 // the share of places that hold a leaf where the light falls; 0 takes 0.9
	Loose  float64 // how far past the body leaves stray, in gaps; 0 takes 0.7
	Body   float64 // how far up the tones the body under the leaves climbs on its lit side; 0 takes 0.55
	Mottle float64 // how many tones leaves side by side differ by; 0 takes 0.9
}

// A Clump is a ball of leaves, the unit foliage is painted in and the wind moves. A crown is many clumps, painted from
// the back to the front.
type Clump struct {
	X, Y, RX, RY float64 // center and radii in units
	Lift         float64 // tones added to all of it: above 0 where the crown catches the light, below 0 within
	Salt         int
}

// Clump paints a ball of leaves: a dark ragged body, then its leaves from the darkest to the lightest, so the light
// ones lie on top at the upper left and the dark body parts this clump from the next.
func (c *Canvas) Clump(k Clump, f Foliage) {
	di, dj := c.Sway(k.X, k.Y, k.Salt)
	cx, cy := k.X*c.scale, k.Y*c.scale
	rx, ry := max(0.8, k.RX*c.scale), max(0.8, k.RY*c.scale)
	body := orDefault(f.Body, 0.55) * float64(len(f.Tones)-1)
	for j := int(math.Floor(cy - ry)); j <= int(math.Ceil(cy+ry)); j++ {
		for i := int(math.Floor(cx - rx)); i <= int(math.Ceil(cx+rx)); i++ {
			nx, ny := (float64(i)+0.5-cx)/rx, (float64(j)+0.5-cy)/ry
			edge := 0.78 + 0.34*Grain(float64(i)/clusterSize, float64(j)/clusterSize, k.Salt)
			if nx*nx+ny*ny < edge*edge {
				shade := Smooth(Lit(nx, ny)*1.2-0.1) + 0.24*(edge-0.95)
				c.Put(i+di, j+dj, f.Tones, max(0, body*shade+min(0.4, k.Lift)))
			}
		}
	}
	for _, l := range k.leaves(f, cx, cy, rx, ry) {
		c.Stamp(l.stamp, l.i+di, l.j+dj, f.Tones, nil, l.level)
	}
}

type leaf struct {
	i, j  int
	level float64
	stamp Stamp
}

// leaves places a clump's leaves on a staggered, jittered grid of pixels and sorts them from dark to light.
func (k Clump) leaves(f Foliage, cx, cy, rx, ry float64) []leaf {
	gap := orDefault(f.Gap, 2.4)
	const shade = 0.4 // the share of places that hold a leaf in the shade, where the body shows between them
	fill, loose := orDefault(f.Fill, 0.9), orDefault(f.Loose, 0.7)*gap
	top, mottle := float64(len(f.Tones)-1), orDefault(f.Mottle, 0.9)
	var out []leaf
	rows, cols := int(math.Ceil((ry+loose)/(gap*0.85))), int(math.Ceil((rx+loose)/gap))
	for row := -rows; row <= rows; row++ {
		for col := -cols; col <= cols; col++ {
			n := func(salt int) float64 { return Noise(col, row, k.Salt*31+salt) }
			x := (float64(col) + 0.5*float64(row&1) + 0.8*(n(1)-0.5)) * gap
			y := (float64(row) + 0.8*(n(2)-0.5)) * gap * 0.85
			nx, ny := x/rx, y/ry
			ox, oy := x/(rx+loose), y/(ry+loose)
			if ox*ox+oy*oy > 1 {
				continue
			}
			lit := Lit(nx, ny)
			if n(3) > shade+(fill-shade)*Smooth(lit*1.4-0.2) {
				continue
			}
			level := 0.3 + top*Smooth(lit*1.15-0.12) + mottle*(n(4)-0.5) + k.Lift
			i, j := int(math.Floor(cx+x)), int(math.Floor(cy+y))
			out = append(out, leaf{i, j, max(0, min(top, level)), f.Leaves[int(n(5)*float64(len(f.Leaves)))]})
		}
	}
	slices.SortStableFunc(out, func(a, b leaf) int { return cmp.Compare(a.level, b.level) })
	return out
}
