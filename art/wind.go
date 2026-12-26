package art

import "math"

// A Moment is when a drawing is seen. The zero moment is a still picture: no wind, and falling things caught mid-air.
type Moment struct {
	T    float64 // seconds since the picture came alive; 0 is still
	Gust float64 // wind on top of the breeze, from 0 to 1, for a moment worth marking
}

// Moment returns the moment the canvas draws.
func (c *Canvas) Moment() Moment { return c.moment }

// swayPeriod is how long a clump takes to swing out and back, in seconds.
const swayPeriod = 1.4

// stir is the least wind that moves anything.
const stir = 0.18

// breeze returns the wind at x units, from 0 for calm to 1.
func (m Moment) breeze(x float64) float64 {
	if m.T == 0 {
		return 0
	}
	t := m.T - x*0.03 // a gust takes about a second and a half to cross a tree
	gust := Smooth((Grain(t/3.1, 0, 901)-0.42)*3.2) * (0.55 + 0.45*Grain(t/1.3, 0, 902))
	if gust += m.Gust; gust < stir {
		return 0
	}
	return Clamp(gust)
}

// Calm reports whether no wind touches a tree at the moment. A tree then stands as it does in a still picture, whatever
// moves in the air around it.
func (m Moment) Calm() bool {
	for x := range W + 1 {
		if m.breeze(float64(x)) > 0 {
			return false
		}
	}
	return true
}

// Breeze returns the wind at x units at the canvas's moment, from 0 for calm to 1. Gusts cross the scene from the
// left, with calm between them.
func (c *Canvas) Breeze(x float64) float64 {
	return c.moment.breeze(x)
}

// Sway returns how many pixels the wind moves a clump at (x, y) at the canvas's moment. A clump goes up and
// downwind, drops, and comes back, a little after the clump upwind of it, so a gust rolls through a crown.
func (c *Canvas) Sway(x, y float64, salt int) (di, dj int) {
	b := c.Breeze(x)
	if b == 0 {
		return 0, 0
	}
	phase := c.moment.T/swayPeriod - x*0.035 + y*0.02 + 0.22*Noise(salt, 7, 903)
	reach := max(1, int(math.RoundToEven(b*c.scale*0.45)))
	switch f := phase - math.Floor(phase); {
	case f < 0.25:
		return reach, -1
	case f < 0.5:
		return reach, 0
	}
	return 0, 0
}

// A Drift is a thing that falls through the air over and over: a petal, a leaf, a snowflake.
type Drift struct {
	X, Y   float64 // where it lets go, in units
	Floor  float64 // the height it lands at
	Speed  float64 // units it falls a second
	Wander float64 // units it swings to either side
	Rest   float64 // seconds it lies where it landed before it falls again
	Salt   int
}

// Fall returns where a drifting thing is at a moment: its point in units, how far round its tumble it has turned, in
// turns, and whether it has landed. Each fall lands somewhere else.
func (d Drift) Fall(m Moment) (at Point, turn float64, landed bool) {
	drop := (d.Floor - d.Y) / d.Speed
	cycle := drop + d.Rest
	t := m.T/cycle + Noise(d.Salt, 11, 904)
	round := math.Floor(t)
	age := (t - round) * cycle
	fell := min(age, drop)
	phase := Noise(d.Salt, int(round), 905) * 2 * math.Pi
	x := d.X + (Noise(d.Salt, int(round), 906)-0.5)*3*d.Wander
	x += fell * d.Speed * 0.35 // the breeze carries it right as it falls
	x += d.Wander * math.Sin(fell*1.7+phase)
	return Point{x, d.Y + fell*d.Speed}, fell*0.9 + phase, age >= drop
}
