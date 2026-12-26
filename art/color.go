package art

import "math"

// A Color is an opaque 24-bit RGB color, written 0xRRGGBB.
type Color uint32

// Tones are colors ordered from shadow to lit. Good tones shift hue as they climb, as a painter's do: shadows lean to
// blue or violet, and lights to cream or gold.
type Tones []Color

// RGB returns the color made of three channels.
func RGB(r, g, b uint8) Color {
	return Color(r)<<16 | Color(g)<<8 | Color(b)
}

// RGB returns the color's red, green, and blue channels.
func (c Color) RGB() (r, g, b uint8) {
	return uint8(c >> 16 & 0xff), uint8(c >> 8 & 0xff), uint8(c & 0xff)
}

// Hex returns the color as six lowercase hex digits, "rrggbb".
func (c Color) Hex() string {
	const digits = "0123456789abcdef"
	var out [6]byte
	for k := range out {
		out[k] = digits[(c>>(20-4*k))&0xf]
	}
	return string(out[:])
}

// String returns [Color.Hex], so colors read as hex in test failures and logs.
func (c Color) String() string {
	return c.Hex()
}

// Mix returns the color a fraction t of the way from a to b.
func Mix(a, b Color, t float64) Color {
	ar, ag, ab := a.RGB()
	br, bg, bb := b.RGB()
	return RGB(mixChannel(ar, br, t), mixChannel(ag, bg, t), mixChannel(ab, bb, t))
}

func mixChannel(p, q uint8, t float64) uint8 {
	return channel(float64(p) + (float64(q)-float64(p))*t)
}

func channel(v float64) uint8 {
	return uint8(max(0, min(255, math.RoundToEven(v))))
}

// Under returns the color as it looks under light of another color: white leaves it alone, and a deep blue is
// moonlight.
func (c Color) Under(light Color) Color {
	r, g, b := c.RGB()
	lr, lg, lb := light.RGB()
	return RGB(channel(float64(r)*float64(lr)/255), channel(float64(g)*float64(lg)/255), channel(float64(b)*float64(lb)/255))
}

// Level returns the level among the tones for shade s in [0, 1], 0 shadow and 1 lit.
func (t Tones) Level(s float64) float64 {
	return s*float64(len(t)) - 0.5
}

// Blend returns the tones a fraction amount of the way to another run of as many, as paper takes on lamplight.
func (t Tones) Blend(to Tones, amount float64) Tones {
	out := make(Tones, len(t))
	for k, tone := range t {
		out[k] = Mix(tone, to[k], amount)
	}
	return out
}

// Toward returns the tones each mixed a fraction amount of the way to a color, as distance fades them into haze.
func (t Tones) Toward(col Color, amount float64) Tones {
	out := make(Tones, len(t))
	for k, tone := range t {
		out[k] = Mix(tone, col, amount)
	}
	return out
}
