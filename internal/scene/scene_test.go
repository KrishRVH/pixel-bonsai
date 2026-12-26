package scene_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/KrishRVH/pixel-bonsai/art"
	"github.com/KrishRVH/pixel-bonsai/bonsai"
	"github.com/KrishRVH/pixel-bonsai/internal/scene"
)

func TestASceneFillsAnyPictureTheTreeFits(t *testing.T) {
	t.Parallel()
	for _, v := range bonsai.Varieties() {
		for _, size := range [][2]int{{24, 16}, {54, 38}, {80, 46}, {200, 60}, {60, 140}, {240, 134}} {
			for _, hour := range []float64{0, 6.5, 12, 19, 24} {
				var p scene.Painter
				f := p.Draw(scene.View{Variety: v, Growth: 0.7, Hour: hour, Scenery: true, Moment: art.Moment{T: 7}}, size[0], size[1])
				if f.Width() != size[0] || f.Height() != size[1] || f.Len() != size[0]*size[1] {
					t.Errorf("%s at %v in %v: %d×%d with %d pixels set, want every one", v.ID, hour, size, f.Width(), f.Height(), f.Len())
				}
			}
		}
	}
}

func TestATooSmallPictureIsEmpty(t *testing.T) {
	t.Parallel()
	for _, scenery := range []bool{false, true} {
		var p scene.Painter
		if f := p.Draw(scene.View{Variety: bonsai.Default(), Growth: 1, Hour: 12, Scenery: scenery}, 23, 60); f.Len() != 0 || f.Width() != 23 {
			t.Errorf("scenery %v: %d pixels are set", scenery, f.Len())
		}
	}
}

func TestATreeAloneIsTheVarietysOwnPicture(t *testing.T) {
	t.Parallel()
	for _, v := range bonsai.Varieties() {
		w, h := art.Size(1.5)
		var p scene.Painter
		got := p.Draw(scene.View{Variety: v, Growth: 0.8, Hour: 23}, w, h)
		if !slices.Equal(got.Pixels(), v.Render(0.8, 1.5).Pixels()) {
			t.Errorf("%s alone is not its picture at noon", v.ID)
		}
	}
}

func TestATreeIsDrawnAtTheScaleAsked(t *testing.T) {
	t.Parallel()
	maple, _ := bonsai.Lookup("maple")
	for _, scale := range []float64{0.5, 0.57, 1, 1.3, 2.875, art.MaxScale} {
		tree := maple.Render(0.7, scale)
		var p scene.Painter
		if got := p.Draw(scene.View{Variety: maple, Growth: 0.7, Scale: scale}, tree.Width(), tree.Height()); !slices.Equal(got.Pixels(), tree.Pixels()) {
			t.Errorf("alone at scale %v, the tree is not its picture", scale)
		}
		w, h := scene.Size(scale)
		got := p.Draw(scene.View{Variety: maple, Growth: 0.7, Hour: art.Noon, Scenery: true, Scale: scale}, w, h)
		x, y := (w-tree.Width())/2, h-tree.Height()-int(math.RoundToEven(scale)) // the floor's front edge is a unit deep
		same := 0
		for _, px := range tree.Pixels() {
			if col, ok := got.Pixel(x+px.X, y+px.Y); ok && col == px.Color {
				same++
			}
		}
		if y < 0 || same < tree.Len()*9/10 {
			t.Errorf("in its scene at scale %v, %d of the tree's %d pixels are in place, %d below the top", scale, same, tree.Len(), y)
		}
	}
}

func TestWhatThePainterKeepsIsWhatItWouldDrawAnew(t *testing.T) {
	t.Parallel()
	vs := bonsai.Varieties()
	sakura := scene.View{Variety: vs[0], Growth: 0.9, Hour: 12, Scenery: true}
	maple := scene.View{Variety: vs[1], Growth: 0.9, Hour: 18, Scenery: true}
	alone, grown, late, small := sakura, sakura, sakura, sakura
	alone.Scenery, grown.Growth, late.Hour, small.Scale = false, 0.95, 22, 1
	views := []scene.View{sakura, late, sakura, small, alone, grown, maple, maple, sakura}
	for at := 1.0; at < 30; at++ { // through calm and gusts
		sakura.Moment.T = at
		views = append(views, sakura)
	}
	var kept scene.Painter
	for k, v := range views {
		w := 96 + 8*(k/5%2)
		var fresh scene.Painter
		if !slices.Equal(kept.Draw(v, w, 66).Pixels(), fresh.Draw(v, w, 66).Pixels()) {
			t.Errorf("view %d differs when the painter drew others before it", k)
		}
	}
}

// brightness returns the mean of a picture's channels over columns x0 to x1.
func brightness(f *art.Frame, x0, x1 int) float64 {
	sum, n := 0, 0
	for _, p := range f.Pixels() {
		if x0 <= p.X && p.X < x1 {
			r, g, b := p.Color.RGB()
			sum += int(r) + int(g) + int(b)
			n += 3
		}
	}
	return float64(sum) / float64(n)
}

func TestNightIsDark(t *testing.T) {
	t.Parallel()
	for _, v := range bonsai.Varieties() {
		var p scene.Painter
		draw := func(hour float64) float64 {
			return brightness(p.Draw(scene.View{Variety: v, Growth: 0.9, Hour: hour, Scenery: true}, 160, 100), 0, 160)
		}
		if noon, night := draw(12), draw(23); night > 0.7*noon {
			t.Errorf("%s: night's brightness is %.0f and noon's %.0f", v.ID, night, noon)
		}
	}
}

func TestTheLanternLightsItsSideOfTheTreeAfterDark(t *testing.T) {
	t.Parallel()
	hedge := art.Variety{
		Draw: func(c *art.Canvas, _ float64) {
			c.Block(art.Block{X1: art.W, Y1: art.H, Tones: art.Tones{0x808080}})
		},
		Air:      func(*art.Canvas, float64, art.Sky) {},
		Backdrop: func(c *art.Canvas, sky art.Sky) { c.Heavens(sky, art.H+5) },
	}
	var p scene.Painter
	sides := func(hour float64) (left, right float64) {
		f := p.Draw(scene.View{Variety: hedge, Hour: hour, Scenery: true}, 96, 66)
		return brightness(f, 0, 24), brightness(f, 72, 96)
	}
	if left, right := sides(12); left != right {
		t.Errorf("at noon the hedge's sides are %.1f and %.1f, want one light", left, right)
	}
	if left, right := sides(23); left < 1.15*right {
		t.Errorf("by night the hedge's sides are %.1f and %.1f, want the lantern's brighter", left, right)
	}
}

func TestAGlimmerShowsOnlyWhileItClimbs(t *testing.T) {
	t.Parallel()
	draw := func(share float64) []art.Pixel {
		var p scene.Painter
		return p.Draw(scene.View{Variety: bonsai.Default(), Growth: 0.5, Glimmer: share}, 96, 60).Pixels()
	}
	if slices.Equal(draw(0), draw(0.4)) || !slices.Equal(draw(0), draw(1)) {
		t.Error("the glimmer is not there halfway, or stays when it is over")
	}
}

func TestTheHourMovesInFiveMinuteSteps(t *testing.T) {
	t.Parallel()
	at := func(h, m int) float64 { return scene.Hour(time.Date(2026, 11, 19, h, m, 30, 0, time.UTC)) }
	if at(18, 30) != 18.5 || at(18, 34) != 18.5 || at(18, 35) <= 18.5 || at(0, 0) != 0 {
		t.Errorf("18:30, 18:34, 18:35, and 0:00 are %v, %v, %v, and %v", at(18, 30), at(18, 34), at(18, 35), at(0, 0))
	}
}
