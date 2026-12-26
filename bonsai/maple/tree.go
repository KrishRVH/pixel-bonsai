package maple

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The height of the soil the trunk stands in, and of the pot's rim, which hides whatever is planted below it.
const (
	soilY = 23.2
	rimY  = 24.0
)

// How the tree fills out with age: each is a share of its full size, or units for the girth.
var (
	height = []art.Step{art.At(art.YoungTree, 0.60), art.At(art.FirstBranches, 0.67), art.At(art.ThickeningTrunk, 0.76), art.At(art.Shaped, 0.85), art.At(art.Refined, 0.93), art.At(art.Venerable, 1)}
	spread = []art.Step{art.At(art.YoungTree, 0.34), art.At(art.FirstBranches, 0.46), art.At(art.FirstWiring, 0.58), art.At(art.ThickeningTrunk, 0.62), art.At(art.Shaped, 0.76), art.At(art.LayeredPads, 0.88), art.At(art.Refined, 0.93), art.At(art.Venerable, 1)}
	size   = []art.Step{art.At(art.YoungTree, 0.40), art.At(art.FirstBranches, 0.48), art.At(art.ThickeningTrunk, 0.60), art.At(art.Shaped, 0.86), art.At(art.Refined, 0.94), art.At(art.Venerable, 1)}
	girth  = []art.Step{art.At(art.YoungTree, 0.8), art.At(art.FirstWiring, 1.3), art.At(art.ThickeningTrunk, 2.5), art.At(art.Shaped, 3.5), art.At(art.Refined, 4.2), art.At(art.Mature, 4.8), art.At(art.Old, 5.3), art.At(art.Venerable, 5.9)}
	// bend is how far the trunk has left the straight line it grows in until it is wired.
	bend = []art.Step{art.At(art.YoungTree, 0.12), art.At(art.FirstBranches, 0.15), art.At(art.FirstWiring, 0.85), art.At(art.ThickeningTrunk, 1)}
)

// spine is the full-grown trunk's line, from the soil to the crown.
var spine = []art.Point{{X: 24.6, Y: 24}, {X: 24.2, Y: 21.6}, {X: 22.6, Y: 18.8}, {X: 21.2, Y: 16}, {X: 21.9, Y: 13}, {X: 24.4, Y: 10.4}, {X: 25.8, Y: 7.8}, {X: 25, Y: 5}}

// A limb is a branch of the full-grown tree: where it leaves its parent, the points it runs through, and its width as
// a share of the trunk's.
type limb struct {
	parent int     // the limb it grows from, or -1 for the trunk
	leaves float64 // the share of the parent's length it leaves at
	points []art.Point
	w0, w1 float64
	born   art.Stage
}

var limbs = []limb{
	{-1, 0.24, []art.Point{{X: 27.4, Y: 16.4}, {X: 31, Y: 14.2}, {X: 33.6, Y: 11.6}, {X: 36.8, Y: 9}}, 0.52, 0.11, art.YoungTree},
	{-1, 0.55, []art.Point{{X: 19, Y: 11.2}, {X: 15.6, Y: 10.4}, {X: 11.8, Y: 9.2}}, 0.32, 0.10, art.YoungTree},
	{-1, 0.38, []art.Point{{X: 17.2, Y: 15.4}, {X: 12.6, Y: 15.4}, {X: 7.8, Y: 14.6}}, 0.36, 0.10, art.FirstBranches},
	{0, 0.42, []art.Point{{X: 35, Y: 14.6}, {X: 40.4, Y: 14}}, 0.24, 0.09, art.FirstBranches},
	{0, 0.2, []art.Point{{X: 31.4, Y: 17.4}, {X: 36.4, Y: 18.4}}, 0.22, 0.08, art.LayeredPads},
	{2, 0.35, []art.Point{{X: 14.6, Y: 17}, {X: 10.6, Y: 18.4}, {X: 6.2, Y: 18.8}}, 0.2, 0.08, art.Ancient},
	{-1, 0.72, []art.Point{{X: 28.4, Y: 8.4}, {X: 31, Y: 8.6}}, 0.2, 0.08, art.FirstStyling},
}

// A tier is a flat layer of the crown: its center and radii in units when full grown, and the stage it appears at.
type tier struct {
	x, y, rx, ry float64
	limb         int // the limb that carries it, or -1 for the trunk
	born         art.Stage
	back         bool // it lies behind the trunk, in the crown's own shade
}

// tiers are the layers of the crown, from the back to the front.
var tiers = []tier{
	{30.4, 10, 4.4, 1.7, 6, art.FirstStyling, true},
	{18, 11.8, 4, 1.6, 1, art.Shaped, true},
	{37, 18.2, 5, 1.6, 4, art.LayeredPads, false},
	{39.8, 13.2, 6.2, 2, 3, art.FirstBranches, false},
	{36.8, 7.8, 6.6, 2.1, 0, art.YoungTree, false},
	{25, 4.5, 7.4, 2.5, -1, art.YoungTree, false},
	{7.4, 18.8, 4.6, 1.5, 5, art.Ancient, false},
	{15.2, 17.6, 3.3, 1.2, 2, art.Ramified, false},
	{8.8, 13.6, 6, 2, 2, art.FirstBranches, false},
	{12, 8.2, 6.4, 2.1, 1, art.YoungTree, false},
}

// A tree is the maple's shape at one age.
type tree struct {
	g                           float64
	height, spread, size, girth float64
	spine                       art.Path
	limbs                       []art.Path // one for each of limbs, nil until it is born
}

// grow returns the tree's shape at age g.
func grow(g float64) tree {
	t := tree{g: g, height: art.Lerp(g, height), spread: art.Lerp(g, spread), size: art.Lerp(g, size), girth: art.Lerp(g, girth) + 0.6*art.Since(g, art.Mature, 0.004)}
	bent := art.Lerp(g, bend)
	points := make([]art.Point, len(spine))
	for k, p := range spine {
		points[k] = art.Point{X: 24 + (p.X-24)*bent, Y: soilY - (soilY-p.Y)*t.height}
	}
	t.spine = art.Spline(points, 5)
	t.limbs = make([]art.Path, len(limbs))
	for k, l := range limbs {
		if !art.From(g, l.born) {
			continue
		}
		parent := t.spine
		if l.parent >= 0 {
			parent = t.limbs[l.parent]
		}
		start := parent.Along(l.leaves)
		line := []art.Point{start}
		for _, p := range l.points {
			line = append(line, t.at(p.X, p.Y))
		}
		t.limbs[k] = art.Spline(line, 5)
	}
	return t
}

// at returns where a point of the full-grown crown is at the tree's age.
func (t tree) at(x, y float64) art.Point {
	return art.Point{X: 24 + (x-24)*t.spread, Y: soilY - (soilY-y)*t.height}
}

// width returns the trunk's width along its length: a flare at the soil, swells where limbs leave, and a quick taper
// above the fork.
func (t tree) width() func(f float64) float64 {
	flare := 0.42 * art.Since(t.g, art.ThickeningTrunk, 0.4)
	return func(f float64) float64 {
		return max(0.5, t.girth*(1.02*math.Pow(1-0.93*f, 1.35)+flare*math.Exp(-f*13)+0.05*art.Wobble(f*9, 3)))
	}
}

// limbWidth returns the width of limb k along its length.
func (t tree) limbWidth(k int) func(f float64) float64 {
	l := limbs[k]
	return func(f float64) float64 {
		return max(0.45, t.girth*(l.w1+(l.w0-l.w1)*math.Pow(1-f, 1.5)))
	}
}

// layer returns tier k at the tree's age and whether it has appeared. A new tier comes in at once at half its size.
func (t tree) layer(k int) (tier, bool) {
	l := tiers[k]
	if !art.From(t.g, l.born) {
		return l, false
	}
	grown := t.size * (0.72 + 0.28*art.Since(t.g, l.born, 0.06))
	if l.born == art.YoungTree {
		grown = t.size
	}
	p := t.at(l.x, l.y)
	// Until the crown is opened into layers its tiers are round and touch.
	round := 1.45 - 0.45*art.Since(t.g, art.LayeredPads, 0.004)
	l.x, l.y, l.rx, l.ry = p.X, p.Y, l.rx*grown, l.ry*grown*round
	return l, true
}
