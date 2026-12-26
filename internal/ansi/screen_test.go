package ansi_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/KrishRVH/pixel-bonsai/art"
	"github.com/KrishRVH/pixel-bonsai/internal/ansi"
)

// A terminal shows what escape codes draw: each cell is its glyph and the colors set when it was written.
type terminal struct {
	cells      [][]string
	x, y       int
	fg, bg     string
	written    int // cells
	unexpected []string
}

func newTerminal(w, h int) *terminal {
	t := &terminal{cells: make([][]string, h)}
	for y := range t.cells {
		t.cells[y] = make([]string, w)
		for x := range w {
			t.cells[y][x] = " "
		}
	}
	return t
}

var token = regexp.MustCompile("\x1b\\[([0-9;]*)([A-Za-z])|.")

func (t *terminal) write(s string) {
	for _, m := range token.FindAllStringSubmatch(s, -1) {
		switch {
		case m[2] == "H":
			row, col, _ := strings.Cut(m[1], ";")
			y, _ := strconv.Atoi(row)
			x, _ := strconv.Atoi(col)
			t.x, t.y = x-1, y-1
		case m[1] == "0":
			t.fg, t.bg = "", ""
		case m[1] == "49":
			t.bg = ""
		case strings.HasPrefix(m[1], "38;"):
			t.fg = m[1]
		case strings.HasPrefix(m[1], "48;"):
			t.bg = m[1]
		case m[2] != "":
			t.unexpected = append(t.unexpected, m[0])
		default:
			t.put(m[0])
		}
	}
}

func (t *terminal) put(glyph string) {
	look := glyph + "|" + t.fg + "|" + t.bg
	switch glyph {
	case " ": // shows the background alone
		look = strings.TrimSuffix(" |"+t.bg, "|")
	case "█": // shows the glyph alone
		look = glyph + "|" + t.fg
	}
	t.cells[t.y][t.x] = look
	t.x++
	t.written++
}

func (t *terminal) String() string {
	rows := make([]string, len(t.cells))
	for y, row := range t.cells {
		rows[y] = strings.Join(row, " ")
	}
	return strings.Join(rows, "\n")
}

// dotted returns a frame of a few pixels that move, change, and vanish with k.
func dotted(k int) *art.Frame {
	c := art.NewCanvas(1)
	for i := range 20 {
		c.Dab(i, 4, a)
	}
	c.Dab(k, 0, b)
	c.Dab(k, 1, c0(k))
	c.Dab(k+2, 0, d)
	c.Dab(5+3*k, 4, d)
	c.Dab(47, 29, c0(k))
	return c.Frame()
}

func c0(k int) art.Color {
	return []art.Color{c, d}[k%2]
}

// whole returns a terminal that shows a frame drawn line by line.
func whole(f *art.Frame, m ansi.Mode) *terminal {
	t := newTerminal(art.W, art.H/2)
	for y, line := range ansi.HalfBlocks(f, m) {
		t.write("\x1b[" + strconv.Itoa(y+1) + ";1H" + line)
	}
	return t
}

func TestAScreenWritesOnlyWhatChangedAndEndsUpWithTheFrame(t *testing.T) {
	t.Parallel()
	for _, m := range []ansi.Mode{ansi.TrueColor, ansi.Color256, ansi.NoColor} {
		s, live := ansi.NewScreen(m), newTerminal(art.W, art.H/2)
		live.write(s.Draw(dotted(0)))
		for k := range 12 {
			f := dotted(k)
			live.written = 0
			live.write(s.Draw(f))
			if want := whole(f, m); live.String() != want.String() {
				t.Fatalf("%v: after frame %d the terminal shows\n%s\nwant\n%s", m, k, live, want)
			}
			if len(live.unexpected) > 0 {
				t.Fatalf("%v: wrote %q", m, live.unexpected)
			}
			if live.written > 60 {
				t.Errorf("%v: frame %d wrote %d cells for a few changes", m, k, live.written)
			}
			if again := s.Draw(f); again != "" {
				t.Errorf("%v: the same frame again writes %q", m, again)
			}
		}
	}
}

func TestAScreenThatForgetsCoversWhateverTheTerminalShows(t *testing.T) {
	t.Parallel()
	f := dotted(1)
	want := whole(f, ansi.TrueColor)
	s := ansi.NewScreen(ansi.TrueColor)
	for _, when := range []string{"a new screen", "a screen that forgets", "a screen of another size"} {
		littered := newTerminal(art.W, art.H/2)
		for y := range art.H / 2 {
			littered.write("\x1b[" + strconv.Itoa(y+1) + ";1H" + strings.Repeat("x", art.W))
		}
		littered.write(s.Draw(f))
		if littered.String() != want.String() {
			t.Errorf("%s leaves the terminal showing\n%s\nwant\n%s", when, littered, want)
		}
		s.Forget()
		if when == "a screen that forgets" {
			s.Draw(art.NewCanvas(2).Frame())
		}
	}
}
