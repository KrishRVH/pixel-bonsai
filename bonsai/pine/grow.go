package pine

import (
	"math"
	"slices"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// soil is the height of the ground at the trunk's foot, and middle the pot's center line.
const (
	soil   = 24.4
	middle = 24.0
)

// line is the grown trunk: it leans off to the right, recovers to the left, and stands its apex over its foot.
var line = art.Spline([]art.Point{
	{X: 21.4, Y: soil},
	{X: 21.7, Y: 22.4},
	{X: 23.6, Y: 19.8},
	{X: 26.5, Y: 17},
	{X: 27.9, Y: 14},
	{X: 26.6, Y: 11.2},
	{X: 24, Y: 9},
	{X: 23, Y: 6.8},
	{X: 24.2, Y: 4.8},
}, 8)

// A cushion is a cloud pad of the grown tree: its center and radii, and the stage it first shows at.
type cushion struct {
	x, y, rx, ry float64
	born         art.Stage
}

// A limb grows from the trunk at a share of its height through points of the grown tree, and carries cushions.
type limb struct {
	from     float64
	via      []art.Point
	wide     float64 // width at the trunk when grown
	born     art.Stage
	cushions []cushion
}

// limbs are the grown tree's: a branch that spills down from the long low one on the right at a great age, that long one,
// which reaches out and dips, its answer on the left, and two above them.
var limbs = []limb{
	{0.42, []art.Point{{X: 30.6, Y: 15.3}, {X: 34, Y: 14.8}, {X: 37, Y: 16.6}, {X: 40.4, Y: 17.6}, {X: 42.6, Y: 20}, {X: 45, Y: 22.1}}, 2.4, art.Venerable, []cushion{
		{43.8, 21.2, 3.1, 1.4, art.Venerable},
	}},
	{0.42, []art.Point{{X: 30.6, Y: 15.3}, {X: 34, Y: 14.8}, {X: 37, Y: 16.6}, {X: 40.4, Y: 17.4}, {X: 44.6, Y: 17.8}}, 2.7, art.YoungTree, []cushion{
		{41.2, 16.6, 5.2, 2.1, art.YoungTree}, {34, 13.7, 4.2, 1.9, art.LayeredPads},
	}},
	{0.31, []art.Point{{X: 21.4, Y: 17.4}, {X: 17.6, Y: 15.7}, {X: 13, Y: 16.9}, {X: 6.4, Y: 17}}, 2.4, art.YoungTree, []cushion{
		{8.4, 15.9, 5.9, 2.2, art.YoungTree}, {16.6, 14.8, 3.9, 1.7, art.LayeredPads},
	}},
	{0.63, []art.Point{{X: 30, Y: 10.6}, {X: 33, Y: 9.4}, {X: 36.4, Y: 10.4}, {X: 41, Y: 10.3}}, 2.1, art.FirstBranches, []cushion{
		{38.2, 9.2, 5.4, 2.1, art.FirstBranches}, {31.8, 8.5, 3.2, 1.5, art.LayeredPads},
	}},
	{0.69, []art.Point{{X: 21.4, Y: 10.7}, {X: 18, Y: 9.8}, {X: 14, Y: 10.5}, {X: 8, Y: 10.4}}, 1.9, art.FirstBranches, []cushion{
		{10.8, 9.3, 5.5, 2.1, art.FirstBranches}, {17.6, 8.9, 2.9, 1.3, art.LayeredPads},
	}},
}

// crown is the apex's cushions, back to front.
var crown = []cushion{
	{29.4, 5.5, 3.6, 1.6, art.Shaped}, {19.4, 5.7, 3.6, 1.6, art.Shaped}, {24.3, 4, 5.6, 2.3, art.Whip},
}

// ruff is the needles that close round the foot of the dead top.
var ruff = cushion{24.2, 5, 1.9, 0.8, art.Venerable}

// behind is the cushions on limbs that grow away from the viewer, seen past the trunk.
var behind = []cushion{{31.2, 12.2, 2.8, 1.2, art.LayeredPads}, {22.6, 12.7, 3, 1.2, art.Ramified}, {22, 7.4, 2.8, 1.2, art.Ramified}}

// How the tree fills out: it gains height, girth, reach, and needles all the time, and its bends and its bark by stages.
var (
	height = []art.Step{
		art.At(art.Whip, 0.56), art.At(art.YoungTree, 0.62), art.At(art.FirstBranches, 0.70), art.At(art.ThickeningTrunk, 0.75),
		art.At(art.FirstStyling, 0.80), art.At(art.Shaped, 0.86), art.At(art.LayeredPads, 0.89), art.At(art.Ramified, 0.92),
		art.At(art.Refined, 0.94), art.At(art.Established, 0.96), art.At(art.Mature, 0.98), art.At(art.Old, 1),
	}
	girth = []art.Step{
		art.At(art.Whip, 0.9), art.At(art.YoungTree, 1.4), art.At(art.FirstBranches, 1.8), art.At(art.FirstWiring, 2),
		art.At(art.ThickeningTrunk, 3.3), art.At(art.FirstStyling, 3.6), art.At(art.Shaped, 4), art.At(art.LayeredPads, 4.3),
		art.At(art.Ramified, 4.6), art.At(art.Refined, 4.8), art.At(art.Established, 5.1), art.At(art.Mature, 6),
		art.At(art.Old, 6.2), art.At(art.Venerable, 6.6),
	}
	reach = []art.Step{
		art.At(art.Whip, 0.1), art.At(art.YoungTree, 0.27), art.At(art.FirstBranches, 0.42), art.At(art.ThickeningTrunk, 0.52),
		art.At(art.FirstStyling, 0.72), art.At(art.Shaped, 0.86), art.At(art.LayeredPads, 0.9), art.At(art.Ramified, 0.94),
		art.At(art.Established, 0.97), art.At(art.Mature, 1),
	}
	size = []art.Step{
		art.At(art.Whip, 0.3), art.At(art.YoungTree, 0.36), art.At(art.FirstBranches, 0.4), art.At(art.ThickeningTrunk, 0.5),
		art.At(art.FirstStyling, 0.66), art.At(art.Shaped, 0.76), art.At(art.LayeredPads, 0.8), art.At(art.Ramified, 0.85),
		art.At(art.Refined, 0.89), art.At(art.Established, 0.93), art.At(art.Mature, 1), art.At(art.Venerable, 1.05),
	}
	// bend is how far the trunk has been trained from upright to its grown line.
	bend = []art.Step{
		art.At(art.Whip, 0.05), art.At(art.YoungTree, 0.15), art.At(art.FirstBranches, 0.2), art.At(art.FirstWiring, 0.75),
		art.At(art.ThickeningTrunk, 0.85), art.At(art.FirstStyling, 1),
	}
	// crack is how plated the bark is, from a smooth young stem to the deep fissures of age.
	crack = []art.Step{
		art.At(art.FirstBranches, 0.2), art.At(art.ThickeningTrunk, 0.5), art.At(art.Shaped, 0.7), art.At(art.Mature, 1),
	}
)

// A tree is the pine at one age.
type tree struct {
	g                                       float64
	height, bend, girth, reach, size, crack float64
	path                                    art.Path
}

func grow(g float64) *tree {
	t := &tree{
		g: g, height: art.Lerp(g, height), bend: art.Steps(g, bend), girth: art.Lerp(g, girth),
		reach: art.Lerp(g, reach), size: art.Lerp(g, size), crack: art.Steps(g, crack),
	}
	t.path = make(art.Path, len(line))
	for k, p := range line {
		t.path[k] = art.Point{X: middle + (p.X-middle)*t.bend, Y: soil - (soil-p.Y)*t.height}
	}
	return t
}

// place returns where a point of the grown tree lies at this age, for a part that grows from the trunk at a share of
// its height.
func (t *tree) place(from float64, p art.Point) art.Point {
	grown, now := line.Along(from), t.path.Along(from)
	return art.Point{X: now.X + (p.X-grown.X)*t.reach, Y: now.Y + (p.Y-grown.Y)*t.reach}
}

// width returns the trunk's width at each share of its length: a steady taper over a foot that flares.
func (t *tree) width(f float64) float64 {
	return t.girth*(0.17+0.83*math.Pow(1-f, 0.95)) + 0.22*t.girth*math.Exp(-f*15)*t.crack
}

// limbPath returns a limb's line at this age.
func (t *tree) limbPath(l limb) art.Path {
	points := []art.Point{t.path.Along(l.from)}
	for _, p := range l.via {
		points = append(points, t.place(l.from, p))
	}
	if !art.From(t.g, art.FirstWiring) {
		points = slices.Delete(points, 2, len(points)-1) // a young branch runs straight out
	}
	return art.Spline(points, 6)
}

// limbWidth returns a limb's width along its length.
func (t *tree) limbWidth(l limb) func(f float64) float64 {
	wide := l.wide * (0.12 + 0.88*t.girth/6.6)
	return art.Taper(wide, 0.3+0.12*wide)
}
