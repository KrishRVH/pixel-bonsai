package art_test

import (
	"testing"

	"github.com/KrishRVH/pixel-bonsai/art"
)

func get(t *testing.T, c *art.Canvas, i, j int) art.Color {
	t.Helper()
	col, ok := c.Get(i, j)
	if !ok {
		t.Fatalf("pixel (%d, %d) is not set", i, j)
	}
	return col
}

func TestShadeStaysOnThePaletteAndGlazeGoesOverIt(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(1)
	c.Put(3, 3, tones, 3)
	c.Dim(3, 3, 1)
	if got := get(t, c, 3, 3); got != tones[2] {
		t.Errorf("a tone of shadow gives %v, want the next tone down, %v", got, tones[2])
	}
	c.Dim(3, 3, 40)
	if got := get(t, c, 3, 3); got != tones[0] {
		t.Errorf("deep shadow gives %v, want the darkest tone", got)
	}
	c.Put(4, 4, art.Tones{0x000000}, 0)
	c.Glaze(4, 4, 0xffffff, 0.5)
	c.Glaze(4, 4, 0xff0000, 0.25)
	if got := get(t, c, 4, 4); got != 0x808080 {
		t.Errorf("glazes meet as %v, want the stronger alone", got)
	}
	c.Dim(9, 9, 1)
	c.Glaze(9, 9, 0xffffff, 1)
	if c.Has(9, 9) || c.Frame().Len() != 2 {
		t.Error("a shadow or a glaze sets a pixel nothing painted")
	}
}

func TestASceneReachesPastTheTreesCanvas(t *testing.T) {
	t.Parallel()
	c := art.NewScene(100, 60, 20, 10, 2)
	if x0, y0, x1, y1 := c.Bounds(); x0 != -10 || y0 != -5 || x1 != 40 || y1 != 25 {
		t.Errorf("bounds are %v, %v to %v, %v", x0, y0, x1, y1)
	}
	c.Dab(-20, -10, 0x111111)
	c.Dab(-21, 0, 0x222222)
	c.Dab(80, 0, 0x222222)
	f := c.Frame()
	if col, ok := f.Pixel(0, 0); !ok || col != 0x111111 || f.Len() != 1 {
		t.Errorf("the corner is %v, and %d pixels are set, want 1", col, f.Len())
	}
}

func TestADrawingIsLitOverItsBackdrop(t *testing.T) {
	t.Parallel()
	back := art.NewCanvas(1)
	back.Dab(0, 0, 0x202020)
	back.Dab(1, 0, 0x202020)
	c := art.NewCanvas(1)
	c.Dab(1, 0, 0xffffff)
	c.Shine(2, 0, 0xffffff)
	c.Glaze(0, 0, 0x000000, 1)
	f := c.Develop(back.Frame(), func(_, _ int, col art.Color) art.Color { return col.Under(0x0000ff) })
	for x, want := range []art.Color{0x000000, 0x0000ff, 0xffffff} {
		if got, _ := f.Pixel(x, 0); got != want {
			t.Errorf("pixel %d is %v, want %v: a glaze on the backdrop, a lit pixel, and one that shines", x, got, want)
		}
	}
}

func TestALayerOverlaysWhereItIsKept(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(1)
	layer := c.Layer()
	layer.Put(1, 1, tones, 1)
	layer.Put(5, 1, tones, 1)
	c.Overlay(layer, func(i, _ int) bool { return i < 2 })
	if got := get(t, c, 1, 1); got != tones[1] || c.Has(5, 1) {
		t.Errorf("the overlay brought %v, and pixel 5: %v", got, c.Has(5, 1))
	}
}

var leaves = art.Foliage{Tones: tones, Leaves: []art.Stamp{art.NewStamp("+#", "#-")}}

func TestAClumpIsLitFromTheUpperLeft(t *testing.T) {
	t.Parallel()
	c := art.NewCanvas(3)
	c.Clump(art.Clump{X: 24, Y: 15, RX: 5, RY: 4}, leaves)
	level := func(x, y float64) (sum float64) {
		i0, j0 := c.Cell(x, y)
		for j := j0 - 3; j <= j0+3; j++ {
			for i := i0 - 3; i <= i0+3; i++ {
				col, _ := c.Get(i, j)
				sum += float64(col >> 20)
			}
		}
		return sum
	}
	if upper, lower := level(22.4, 13.6), level(25.8, 16.6); upper < 1.5*lower {
		t.Errorf("the upper left sums to %v and the lower right to %v", upper, lower)
	}
}

func TestTheWindMovesAClumpWholeAndAStillPictureNotAtAll(t *testing.T) {
	t.Parallel()
	draw := func(at float64) map[[2]int]art.Color {
		c := art.NewCanvas(2).At(art.Moment{T: at})
		c.Clump(art.Clump{X: 24, Y: 15, RX: 3, RY: 3}, leaves)
		out := map[[2]int]art.Color{}
		for _, p := range c.Frame().Pixels() {
			out[[2]int{p.X, p.Y}] = p.Color
		}
		return out
	}
	still := draw(0)
	moved := 0
	for at := 0.1; at < 30; at += 0.1 {
		di, dj := art.NewCanvas(2).At(art.Moment{T: at}).Sway(24, 15, 0)
		if di != 0 || dj != 0 {
			moved++
		}
		now := draw(at)
		if len(now) != len(still) {
			t.Fatalf("at %.1f s the clump has %d pixels, not %d", at, len(now), len(still))
		}
		for p, col := range still {
			if now[[2]int{p[0] + di, p[1] + dj}] != col {
				t.Fatalf("at %.1f s the clump changed shape as it moved by (%d, %d)", at, di, dj)
			}
		}
	}
	if moved < 20 || moved > 200 {
		t.Errorf("the clump is off its place in %d of 300 pictures: want gusts with calm between", moved)
	}
}

func TestADriftingThingFallsLandsAndStartsAgain(t *testing.T) {
	t.Parallel()
	d := art.Drift{X: 20, Y: 5, Floor: 28, Speed: 4, Wander: 1.5, Rest: 3, Salt: 4}
	falls, landed := 0, 0
	last := 0.0
	for at := 0.0; at < 60; at += 0.1 {
		p, _, down := d.Fall(art.Moment{T: at})
		if p.Y < d.Y || p.Y > d.Floor+1e-9 || down != (p.Y > d.Floor-1e-9) {
			t.Fatalf("at %.1f s it is at %v, landed: %v", at, p, down)
		}
		if p.Y < last {
			falls++
		}
		if down {
			landed++
		}
		last = p.Y
	}
	if falls < 5 || landed < 100 {
		t.Errorf("it fell %d times and lay %d of 600 pictures", falls, landed)
	}
}

func TestTheSkyRunsSmoothlyRoundTheClock(t *testing.T) {
	t.Parallel()
	if a, b := art.SkyAt(0), art.SkyAt(24); a.High != b.High || a.Light != b.Light || a.Dark != b.Dark {
		t.Error("midnight is not one sky")
	}
	if noon := art.SkyAt(art.Noon); noon.Light != 0xffffff || noon.Dark != 0 {
		t.Errorf("noon has light %v and dark %v, want plain daylight", noon.Light, noon.Dark)
	}
	last := art.SkyAt(0)
	for h := 1.0 / 12; h <= 24; h += 1.0 / 12 {
		s := art.SkyAt(h)
		for _, pair := range [][2]art.Color{{last.High, s.High}, {last.Low, s.Low}, {last.Light, s.Light}} {
			if d := apart(pair[0], pair[1]); d > 24 {
				t.Errorf("at %.2f a color jumps by %d", h, d)
			}
		}
		last = s
	}
}

// apart returns the largest difference between two colors' channels.
func apart(a, b art.Color) int {
	ar, ag, ab := a.RGB()
	br, bg, bb := b.RGB()
	d := 0
	for _, c := range [][2]uint8{{ar, br}, {ag, bg}, {ab, bb}} {
		d = max(d, int(max(c[0], c[1])-min(c[0], c[1])))
	}
	return d
}
