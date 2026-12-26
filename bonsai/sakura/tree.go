package sakura

import (
	"math"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// The trunk's foot: its middle, and the line it goes into the soil at.
const (
	footX = 24.8
	soilY = 23.9
)

// trunkLine is the finished trunk from its foot to its tip, an S that leans left low down and right higher up.
var trunkLine = []art.Point{
	{X: 24.8, Y: 24.4},
	{X: 24.6, Y: 21.9},
	{X: 22.6, Y: 19.6},
	{X: 20.2, Y: 17},
	{X: 20.6, Y: 14.2},
	{X: 23.8, Y: 12},
	{X: 26.8, Y: 10},
	{X: 27.2, Y: 7.4},
	{X: 25.2, Y: 5},
}

// A bough is a limb of the finished tree: the share of the trunk it leaves at, the line it takes from there, its
// width where it leaves, and the stage it grows at.
type bough struct {
	share float64
	line  []art.Point
	width float64
	born  art.Stage
}

// The boughs, by number, for the puffs they carry.
const (
	lowLeft = iota
	midRight
	highLeft
	highRight
	lowRight
	apex
)

var boughs = []bough{
	lowLeft:   {0.40, []art.Point{{X: 17.6, Y: 15.6}, {X: 13.4, Y: 16.4}, {X: 9.4, Y: 15.4}, {X: 5, Y: 16.2}}, 2.5, art.FirstBranches},
	midRight:  {0.70, []art.Point{{X: 29.6, Y: 11.6}, {X: 33.4, Y: 13.6}, {X: 37.6, Y: 13.2}, {X: 42.4, Y: 14.4}}, 2.5, art.YoungTree},
	highLeft:  {0.53, []art.Point{{X: 18.4, Y: 11.4}, {X: 15, Y: 10.2}, {X: 11.8, Y: 8}, {X: 7.4, Y: 8.4}}, 2.3, art.YoungTree},
	highRight: {0.80, []art.Point{{X: 30.4, Y: 8.4}, {X: 33.6, Y: 8}, {X: 36.8, Y: 5.8}, {X: 40.4, Y: 6}}, 2.0, art.FirstStyling},
	lowRight:  {0.17, []art.Point{{X: 28.4, Y: 19.6}, {X: 31, Y: 20}, {X: 33.6, Y: 19}}, 1.4, art.LayeredPads},
	apex:      {share: 1}, // the trunk's own tip, which carries puffs and grows no limb
}

// A puff is a cloud of blossom on the finished tree: its bough, its center and radii, how far toward the light it
// stands, in tones, and the stage it opens at.
type puff struct {
	on           int
	x, y, rx, ry float64
	lift         float64
	born         art.Stage
}

// puffs run from the back of the crown to the front.
var puffs = []puff{
	{apex, 29.4, 4.8, 3.6, 2.1, -0.5, art.LayeredPads},
	{apex, 19.2, 5, 3.4, 2, 0, art.Ramified},
	{apex, 24.4, 4.1, 5, 2.8, 0.1, art.YoungTree},
	{highRight, 35, 7.6, 3, 1.7, -0.4, art.LayeredPads},
	{highRight, 43.6, 8.2, 2.7, 1.5, -0.3, art.Established},
	{highRight, 39.4, 6.4, 4.4, 2.4, -0.1, art.FirstStyling},
	{highLeft, 14.6, 9, 3, 1.7, -0.1, art.Ramified},
	{highLeft, 4.8, 9.8, 2.7, 1.5, 0, art.Refined},
	{highLeft, 9.6, 8, 4.6, 2.4, 0.1, art.YoungTree},
	{midRight, 34.4, 13.8, 3.2, 1.7, -0.4, art.Refined},
	{midRight, 43.7, 15, 2.6, 1.5, -0.4, art.LayeredPads},
	{midRight, 39.6, 13.2, 4.8, 2.4, -0.1, art.YoungTree},
	{lowLeft, 13, 15.4, 3.2, 1.8, -0.2, art.Mature},
	{lowLeft, 4.4, 16.6, 2.6, 1.5, 0, art.LayeredPads},
	{lowLeft, 8, 14.8, 4.6, 2.4, 0.1, art.FirstBranches},
	{lowRight, 33.4, 18.4, 2.8, 1.5, -0.4, art.LayeredPads},
}

// A spray is a weeping shoot of the finished tree, hung with blossom: its bough, where it hangs from, how long it is,
// which way it leans, and the stage it grows at.
type spray struct {
	on         int
	from       art.Point
	long, lean float64
	born       art.Stage
}

var weeping = []spray{
	{lowLeft, art.Point{X: 5.4, Y: 16.2}, 5.4, -0.9, art.Mature},
	{midRight, art.Point{X: 43.6, Y: 14.8}, 6.4, 0.9, art.Mature},
	{lowLeft, art.Point{X: 8, Y: 16}, 4, -0.5, art.Old},
	{midRight, art.Point{X: 41, Y: 14}, 5, 0.5, art.Old},
	{lowLeft, art.Point{X: 3, Y: 16.6}, 4.6, -0.6, art.Ancient},
	{midRight, art.Point{X: 45.4, Y: 15}, 4.4, 0.5, art.Ancient},
	{highLeft, art.Point{X: 4.4, Y: 9.6}, 3.2, -0.6, art.Venerable},
	{highRight, art.Point{X: 44.6, Y: 8}, 3, 0.5, art.Venerable},
	{midRight, art.Point{X: 38, Y: 14}, 3.2, 0.3, art.Venerable},
}

var (
	stature = []art.Step{
		art.At(art.YoungTree, 0.68), art.At(art.FirstBranches, 0.76), art.At(art.ThickeningTrunk, 0.8), art.At(art.FirstStyling, 0.83),
		art.At(art.Shaped, 0.85), art.At(art.Ramified, 0.89), art.At(art.Established, 0.93), art.At(art.ShowTree, 0.97), art.At(art.Venerable, 1),
	}
	bend  = []art.Step{art.At(art.YoungTree, 0.3), art.At(art.FirstWiring, 0.5), art.At(art.ThickeningTrunk, 0.9), art.At(art.Shaped, 1)}
	girth = []art.Step{
		art.At(art.YoungTree, 1.2), art.At(art.FirstBranches, 1.6), art.At(art.FirstWiring, 1.9), art.At(art.ThickeningTrunk, 3),
		art.At(art.FirstStyling, 3.4), art.At(art.Shaped, 4), art.At(art.Ramified, 4.8), art.At(art.Established, 5.4), art.At(art.Mature, 5.9),
		art.At(art.Old, 6.6), art.At(art.Venerable, 7.4),
	}
	spread = []art.Step{
		art.At(art.YoungTree, 0.26), art.At(art.FirstBranches, 0.5), art.At(art.FirstWiring, 0.6), art.At(art.FirstStyling, 0.7), art.At(art.Shaped, 0.77),
		art.At(art.Ramified, 0.85), art.At(art.Established, 0.92), art.At(art.ShowTree, 0.97), art.At(art.Venerable, 1),
	}
	fullness = []art.Step{
		art.At(art.YoungTree, 0.42), art.At(art.FirstBranches, 0.52), art.At(art.FirstStyling, 0.68), art.At(art.Shaped, 0.8),
		art.At(art.Ramified, 0.88), art.At(art.Mature, 0.97), art.At(art.Venerable, 1.04),
	}
	// set is how far wire and weight have brought the boughs down from the steep angle they grow at.
	set = []art.Step{art.At(art.FirstBranches, 0.1), art.At(art.FirstWiring, 0.55), art.At(art.FirstStyling, 0.9), art.At(art.Shaped, 1)}
)

// A stick is one piece of wood ready to paint: its line and its width along it.
type stick struct {
	path  art.Path
	width func(f float64) float64
}

// A tree is the sakura at one age: the shape its wood has and where its puffs stand.
type tree struct {
	g      float64
	trunk  stick
	boughs []stick // by bough number; a bough not grown yet has no path
	roots  []stick
	puffs  []puff
	sprays []spray
}

// grow returns the tree at age g, from YoungTree on.
func grow(g float64) tree {
	tall, curve := art.Lerp(g, stature), art.Lerp(g, bend)
	points := make([]art.Point, len(trunkLine))
	for k, p := range trunkLine {
		points[k] = art.Point{X: footX + (p.X-footX)*curve, Y: soilY + (p.Y-soilY)*tall}
	}
	w := art.Lerp(g, girth)
	t := tree{g: g, boughs: make([]stick, len(boughs))}
	t.trunk = stick{art.Spline(points, 8), func(f float64) float64 {
		return w*(0.14+0.78*math.Pow(1-f, 1.1)) + 0.26*w*math.Exp(-f*18)
	}}
	full := art.Spline(trunkLine, 8)
	place := make([]func(p art.Point) art.Point, len(boughs))
	reach, down := art.Lerp(g, spread), art.Lerp(g, set)
	for k, b := range boughs {
		from, was := t.trunk.path.Along(b.share), full.Along(b.share)
		place[k] = func(p art.Point) art.Point {
			dx, dy := (p.X-was.X)*reach, (p.Y-was.Y)*reach
			return art.Point{X: from.X + dx, Y: from.Y + dy - math.Abs(dx)*0.5*(1-down)}
		}
		if k == apex || !art.From(g, b.born) {
			continue
		}
		line := []art.Point{from}
		for _, p := range b.line {
			line = append(line, place[k](p))
		}
		thick := b.width * w / 7.4
		t.boughs[k] = stick{art.Spline(line, 6), func(f float64) float64 { return thick * (0.24 + 0.76*(1-f) + 0.5*math.Exp(-f*12)) }}
	}
	t.roots = rootsAt(g, t.trunk.path[0].X, w)
	for _, s := range weeping {
		if art.From(g, s.born) {
			s.from, s.long = place[s.on](s.from), s.long*(0.7+0.3*art.Since(g, s.born, 0.06))
			t.sprays = append(t.sprays, s)
		}
	}
	size := art.Lerp(g, fullness)
	for _, p := range puffs {
		if !art.From(g, p.born) {
			continue
		}
		at := place[p.on](art.Point{X: p.x, Y: p.y})
		grown := size * (0.8 + 0.2*art.Since(g, p.born, 0.08))
		p.x, p.y, p.rx, p.ry = at.X, at.Y, p.rx*grown, p.ry*grown
		t.puffs = append(t.puffs, p)
	}
	return t
}

// rootsAt returns the roots that show at the trunk's foot at age g, for a trunk w units wide there at x: more of them,
// and longer, as the soil wears down.
func rootsAt(g, x, w float64) []stick {
	if !art.From(g, art.ThickeningTrunk) {
		return nil
	}
	bare := art.Lerp(g, []art.Step{art.At(art.ThickeningTrunk, 0.4), art.At(art.Refined, 0.6), art.At(art.Established, 1), art.At(art.Venerable, 1.25)})
	var out []stick
	for _, r := range []struct{ side, out, rise, width float64 }{{-1, 3.6, 1.9, 0.30}, {1, 3.9, 1.8, 0.28}, {-0.35, 1.6, 1.3, 0.30}, {0.5, 1.8, 1.2, 0.26}} {
		from := x + r.side*w*0.34
		line := art.Spline([]art.Point{
			{X: from, Y: soilY - r.rise}, {X: from + r.side*r.out*0.4*bare, Y: soilY - 0.7}, {X: from + r.side*r.out*bare, Y: soilY + 0.1},
		}, 5)
		out = append(out, stick{line, art.Taper(r.width*w, 0.09*w)})
	}
	return out
}
