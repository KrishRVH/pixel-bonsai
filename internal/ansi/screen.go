package ansi

import (
	"strconv"
	"strings"

	"github.com/KrishRVH/pixel-bonsai/art"
)

// bridge is the longest run of unchanged cells a screen draws again between two changed ones: it takes fewer bytes
// than moving the cursor past them.
const bridge = 3

// A Screen keeps the frame a terminal shows at its top left, and draws the next by writing only the cells that
// changed. A tree in a breeze changes a few dozen cells of thousands.
type Screen struct {
	mode  Mode
	w, h  int // in cells
	cells []cell
	known bool // whether the terminal shows cells
}

// NewScreen returns a screen of a color depth. What its terminal shows is not known yet.
func NewScreen(m Mode) *Screen {
	return &Screen{mode: m}
}

// Forget makes the next frame write every cell, blank ones too, whatever the terminal shows by then.
func (s *Screen) Forget() {
	s.known = false
}

// Draw returns the escape codes that turn what the terminal shows into a frame, or "" when it shows it already.
func (s *Screen) Draw(f *art.Frame) string {
	w, h := f.Width(), f.Height()/2
	if w != s.w || h != s.h {
		s.w, s.h, s.cells, s.known = w, h, make([]cell, w*h), false
	}
	var b strings.Builder
	p := pen{mode: s.mode}
	for row := range h {
		s.drawRow(&b, &p, f, row)
	}
	s.known = true
	if p.hasFg || p.hasBg {
		b.WriteString(reset)
	}
	return b.String()
}

// drawRow writes a row's changed cells, moving the cursor to each run of them.
func (s *Screen) drawRow(b *strings.Builder, p *pen, f *art.Frame, row int) {
	shown := s.cells[row*s.w : (row+1)*s.w]
	cursor := -1 // the column the cursor stands at, or -1 when it is elsewhere
	for x := range shown {
		next := cellAt(f, x, row)
		if s.known && next == shown[x] {
			continue
		}
		if cursor < 0 || x-cursor > bridge {
			b.WriteString("\x1b[" + strconv.Itoa(row+1) + ";" + strconv.Itoa(x+1) + "H")
			cursor = x
		}
		for ; cursor < x; cursor++ {
			p.draw(b, shown[cursor])
		}
		p.draw(b, next)
		shown[x] = next
		cursor++
	}
}
