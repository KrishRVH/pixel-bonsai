package pine

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// A rind is how a stroke of wood is skinned: the size of its plates in units, how deep its fissures cut, from 0 for a
// smooth stem to 1, and the strip bared to deadwood, when there is one.
type rind struct {
	plate, crack float64
	salt         int
	bared        func(cell art.StrokeCell) (level float64, ok bool)
	below        float64 // the height the wood goes into the ground at; 0 for none
}

// trunk paints the trunk and, once the tree is established, the roots it stands on.
func (t *tree) trunk(c *art.Canvas) {
	r := rind{plate: 0.9 + 0.55*t.crack, crack: t.crack, salt: 41, below: rim + 0.1}
	if art.From(t.g, art.Ancient) {
		r.bared = shari
	}
	if art.From(t.g, art.Established) {
		t.roots(c)
	}
	r.paint(c, t.path, t.width)
	for _, s := range t.shades() {
		c.Shadow(s.x, s.y, s.rx, s.ry, 1.1, 5)
	}
	if art.During(t.g, art.FirstWiring, art.ThickeningTrunk) {
		wire(c, t.path[:len(t.path)*3/4], t.width)
	}
}

// shades returns the shadows the cushions cast on the trunk under them.
func (t *tree) shades() []cushion {
	if !art.From(t.g, art.FirstStyling) {
		return nil
	}
	apex := t.path.Along(0.86)
	fork := t.path.Along(0.52)
	return []cushion{{x: apex.X + 0.6, y: apex.Y + 0.4, rx: 3, ry: 2}, {x: fork.X + 1.4, y: fork.Y + 0.2, rx: 1.8, ry: 1.5}}
}

// limbs paints the limbs, and the wire on them while they are trained.
func (t *tree) limbs(c *art.Canvas) {
	for k, l := range limbs {
		if !art.From(t.g, l.born) {
			continue
		}
		path, width := t.limbPath(l), t.limbWidth(l)
		rind{plate: 0.8, crack: 0.8 * t.crack, salt: 50 + k}.paint(c, path, width)
		if art.During(t.g, art.FirstWiring, art.ThickeningTrunk) {
			wire(c, path, width)
		}
	}
}

// wire winds copper round a stroke.
func wire(c *art.Canvas, path art.Path, width func(f float64) float64) {
	c.Coil(art.Coil{Path: path, Width: func(f float64) float64 { return width(f) + 0.7/c.Scale() }, Tones: copper, Pitch: max(1.7, 4.6/c.Scale()), Twist: 0.2, Duty: 0.28})
}

// roots are the nebari: how far each reaches from the trunk's foot, how thick it starts, and where it dips.
var roots = []struct{ dx, y, wide float64 }{{-7, 24, 2.6}, {8.6, 24, 2.7}, {-4.4, 24.3, 2.6}, {5.2, 24.3, 2.7}, {1.4, 24.6, 2.4}}

// roots paints the surface roots that grip the soil.
func (t *tree) roots(c *art.Canvas) {
	foot := t.path[0]
	long := 0.75 + 0.25*t.crack
	for k, r := range roots {
		side := math.Copysign(1, r.dx)
		path := art.Spline([]art.Point{
			{X: foot.X + side*1.2, Y: soil - 3.2},
			{X: foot.X + side*(1.5+0.22*math.Abs(r.dx)), Y: soil - 1.5},
			{X: foot.X + r.dx*long*0.75, Y: r.y - 0.6},
			{X: foot.X + r.dx*long, Y: r.y},
		}, 5)
		rind{plate: 0.9, crack: 0.8, salt: 70 + k, below: rim + 0.1}.paint(c, path, art.Taper(r.wide, 0.5))
	}
}

// A hide is a stroke's cells with what the plates do at each, and an index to look across fissures by.
type hide struct {
	cells     []art.StrokeCell
	split     []float64 // how deep the fissure the cell lies in cuts, 0 for none
	plate     []int
	i0, j0, w int
	at        []int32
}

func (h *hide) cracked(i, j int) bool {
	i, j = i-h.i0, j-h.j0
	if i < 0 || i >= h.w || j < 0 || j*h.w+i >= len(h.at) {
		return false
	}
	k := h.at[j*h.w+i]
	return k > 0 && h.split[k-1] == 1
}

// flay measures a stroke and cuts it into plates along the grain.
func (r rind) flay(c *art.Canvas, path art.Path, width func(f float64) float64) *hide {
	h := &hide{cells: c.Trace(path, width), i0: math.MaxInt, j0: math.MaxInt}
	i1, j1 := math.MinInt, math.MinInt
	for _, q := range h.cells {
		h.i0, h.j0, i1, j1 = min(h.i0, q.I), min(h.j0, q.J), max(i1, q.I), max(j1, q.J)
	}
	if len(h.cells) == 0 {
		return h
	}
	h.w = i1 - h.i0 + 1
	h.at = make([]int32, h.w*(j1-h.j0+1))
	h.split, h.plate = make([]float64, len(h.cells)), make([]int, len(h.cells))
	wide := max(r.plate, 3.2/c.Scale())
	gap := min(0.2, 0.55/(wide*c.Scale()))
	for k, q := range h.cells {
		h.at[(q.J-h.j0)*h.w+q.I-h.i0] = int32(k + 1) // #nosec G115 -- A canvas has far fewer pixels than an int32 counts.
		round := (math.Asin(max(-1, min(1, q.Across)))*q.Half + 0.35*wide*art.Wobble(q.U/wide*0.7, r.salt)) / wide
		along := q.U / (wide * 2.3)
		id, inside := art.Plate(round, along, r.salt)
		h.plate[k] = id
		if inside >= gap {
			continue
		}
		// A fissure runs on along the grain; what does not is a shallow crack across it.
		h.split[k] = 0.45
		if _, on := art.Plate(round, along+0.16, r.salt); on < 1.7*gap {
			h.split[k] = 1
		}
	}
	return h
}

// paint paints a stroke of wood: lit from the upper left, cut into plates, each with a light upper left edge and a
// dark fissure round it, and cool bounce light along the shadow side.
func (r rind) paint(c *art.Canvas, path art.Path, width func(f float64) float64) {
	r.crack *= art.Clamp((c.Scale() - 0.6) / 1.6) // plates finer than a pixel would only be noise
	h := r.flay(c, path, width)
	for k, q := range h.cells {
		if _, y := c.Center(q.I, q.J); r.below > 0 && y > r.below {
			continue
		}
		if r.bared != nil {
			if level, ok := r.bared(q); ok {
				c.Put(q.I, q.J, dead, level)
				continue
			}
		}
		if edge := q.Shade + 0.1*(art.Noise(h.plate[k], 2, r.salt)-0.5); edge < 0.36 && math.Abs(q.Across) > 0.6 && h.split[k] < 1 && q.Half*c.Scale() > 1.4 {
			c.Put(q.I, q.J, slate, max(0, 9*(edge-0.17)-0.8*h.split[k]))
			continue
		}
		c.Put(q.I, q.J, bark, max(0, r.level(h, k)))
	}
}

// level returns a pixel of bark's level among its tones.
func (r rind) level(h *hide, k int) float64 {
	q := h.cells[k]
	light := art.Clamp((q.Shade - 0.24) / 0.68)
	level := 5.5*light*math.Sqrt(light) + 0.5*(art.Grain(float64(q.I)/2.3, float64(q.J)/2.3, r.salt)-0.5)
	if h.split[k] > 0 {
		return min(level-2.6*r.crack*h.split[k], 5-3.6*r.crack*h.split[k])
	}
	level += r.crack * 1.3 * (art.Noise(h.plate[k], 1, r.salt) - 0.5)
	switch flake := art.Grain(q.Across*q.Half*3.1, q.U*0.9, r.salt+3); {
	case h.cracked(q.I-1, q.J) || h.cracked(q.I, q.J-1):
		level += 1.2 * r.crack * light
	case h.cracked(q.I+1, q.J) || h.cracked(q.I, q.J+1):
		level -= 0.8 * r.crack
	case flake < 0.3:
		level -= 0.8
	case flake > 0.74:
		level += 0.6
	}
	return level
}
