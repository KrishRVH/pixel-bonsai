package pane

import (
	"testing"
	"time"

	"github.com/KrishRVH/pixel-bonsai/art"
	"github.com/KrishRVH/pixel-bonsai/bonsai"
)

// after returns the time some seconds after noon.
func after(seconds float64) time.Time {
	return noon.Add(time.Duration(seconds * float64(time.Second)))
}

func TestTheTreeGrowsFromASeedToItsAgeWhenThePaneOpens(t *testing.T) {
	t.Parallel()
	var l life
	s := showing{variety(t, "maple"), bonsai.Lifetime, 13e9}
	last := -1.0
	for k := range 100 {
		g, m, glimmer := l.step(s, after(float64(k)/10), false)
		if g < last || g > s.growth() || glimmer != 0 || m.Gust != 0 || m.T <= 0 {
			t.Fatalf("picture %d: age %v after %v, moment %+v, glimmer %v", k, g, last, m, glimmer)
		}
		if k == 0 && g != 0 {
			t.Errorf("it opens at age %v, not a seed", g)
		}
		last = g
	}
	if last != s.growth() {
		t.Errorf("after ten seconds its age is %v, want %v", last, s.growth())
	}
}

func TestTokensSendAGlimmerUpAndANewStageAGust(t *testing.T) {
	t.Parallel()
	var l life
	s := showing{variety(t, "maple"), bonsai.Today, 100e6}
	l.step(s, after(0), false)
	l.step(s, after(20), false)
	s.Tokens += 1e5 // the same stage
	l.step(s, after(21), false)
	if _, m, glimmer := l.step(s, after(23), false); glimmer <= 0 || m.Gust != 0 {
		t.Errorf("two seconds after a few tokens: glimmer %v, gust %v", glimmer, m.Gust)
	}
	if _, _, glimmer := l.step(s, after(26), false); glimmer != 0 {
		t.Errorf("the glimmer goes on: %v", glimmer)
	}
	s.Tokens = 1e9
	l.step(s, after(30), false)
	if _, m, glimmer := l.step(s, after(32), false); glimmer <= 0 || m.Gust <= 0 {
		t.Errorf("two seconds after a new stage: glimmer %v, gust %v", glimmer, m.Gust)
	}
	if _, m, _ := l.step(s, after(36), false); m.Gust != 0 {
		t.Errorf("the gust goes on: %v", m.Gust)
	}
}

func TestSwitchingShowsTheNextTreeWithoutGrowingItOrCallingItNews(t *testing.T) {
	t.Parallel()
	var l life
	l.step(showing{variety(t, "maple"), bonsai.Today, 1e6}, after(0), false)
	l.step(showing{variety(t, "maple"), bonsai.Today, 1e6}, after(20), false)
	sakura := showing{variety(t, "sakura"), bonsai.Today, 9e8}
	if g, m, glimmer := l.step(sakura, after(20.1), false); g != sakura.growth() || m.Gust != 0 || glimmer != 0 {
		t.Errorf("sakura shows at age %v, want %v, with gust %v and glimmer %v", g, sakura.growth(), m.Gust, glimmer)
	}
	life := showing{variety(t, "sakura"), bonsai.Lifetime, 20e9}
	l.step(life, after(20.2), false)
	if _, m, glimmer := l.step(life, after(21), false); m.Gust != 0 || glimmer != 0 {
		t.Errorf("the lifetime view arrives with gust %v and glimmer %v", m.Gust, glimmer)
	}
}

func TestATreeSwitchedToTakesNoNewsFromTheLast(t *testing.T) {
	t.Parallel()
	maple := showing{variety(t, "maple"), bonsai.Today, 1e8}
	for _, next := range []showing{{variety(t, "sakura"), bonsai.Today, 5}, {variety(t, "maple"), bonsai.Lifetime, 20e9}} {
		var l life
		l.step(maple, after(0), false)
		fed := maple
		fed.Tokens = 1e9 // a new stage
		if _, m, glimmer := l.step(fed, after(20), false); m.Gust != 0 || glimmer != 0 {
			t.Fatalf("news starts at gust %v and glimmer %v", m.Gust, glimmer)
		}
		if _, m, glimmer := l.step(next, after(21), false); m.Gust != 0 || glimmer != 0 {
			t.Errorf("%s %s takes gust %v and glimmer %v from the maple", next.Variety.ID, next.View, m.Gust, glimmer)
		}
	}
}

func TestAStillLifeShowsItsAgeAndNeverMoves(t *testing.T) {
	t.Parallel()
	var l life
	s := showing{variety(t, "maple"), bonsai.Today, 1e8}
	for k := range 5 {
		g, m, glimmer := l.step(s, after(float64(k)), true)
		if g != s.growth() || m != (art.Moment{}) || glimmer != 0 {
			t.Errorf("at %d s: age %v, moment %+v, glimmer %v", k, g, m, glimmer)
		}
		s.Tokens *= 2
	}
}
