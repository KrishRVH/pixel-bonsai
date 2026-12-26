package pane

import (
	"math"
	"time"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// How long the tree takes to show what happened to it, in seconds.
const (
	growTime    = 0.7 // to close most of the way to its new age
	glimmerTime = 4.0 // for a glimmer of new growth to climb it
	gustTime    = 5.0 // for the gust that marks a new stage to pass
)

// A life moves the tree on show: it grows from a seed when the pane opens, eases to each new age as tokens arrive
// while a glimmer climbs it, and takes a gust of wind when it reaches a new stage.
type life struct {
	began, last time.Time
	fed, marked time.Time // when tokens last arrived, and when it last reached a new stage
	seen        showing
	stage       art.Stage
	growth      float64 // the age it shows
}

// step moves the life on to a time and returns the age to draw, its moment, and how far a glimmer has climbed. A
// still life shows its true age at once, and nothing moves.
func (l *life) step(s showing, now time.Time, still bool) (growth float64, m art.Moment, glimmer float64) {
	if l.began.IsZero() {
		l.began, l.last, l.seen, l.stage = now, now, s, art.StageAt(s.growth())
	}
	target, stage := s.growth(), art.StageAt(s.growth())
	switched := l.seen.Variety.ID != s.Variety.ID
	if switched {
		l.growth = target // a switch shows the next tree as it stands
	}
	if switched || l.seen.View != s.View {
		l.fed, l.marked = time.Time{}, time.Time{} // the last tree's news
	} else if s.Tokens > l.seen.Tokens {
		l.fed = now
		if stage > l.stage {
			l.marked = now
		}
	}
	l.growth = target + (l.growth-target)*math.Exp(-now.Sub(l.last).Seconds()/growTime)
	if still || math.Abs(l.growth-target) < 0.0005 {
		l.growth = target
	}
	l.last, l.seen, l.stage = now, s, stage
	if still {
		return target, art.Moment{}, 0
	}
	m = art.Moment{T: 1 + now.Sub(l.began).Seconds(), Gust: 0.8 * math.Sin(math.Pi*share(l.marked, now, gustTime))}
	return l.growth, m, share(l.fed, now, glimmerTime)
}

// share returns how much of a span of seconds that began at from has passed, or 0 when it is over or never began.
func share(from, now time.Time, seconds float64) float64 {
	passed := now.Sub(from).Seconds() / seconds
	if from.IsZero() || passed >= 1 {
		return 0
	}
	return max(0, passed)
}
