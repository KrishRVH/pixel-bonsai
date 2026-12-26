package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"strconv"
	"strings"

	"github.com/KrishRVH/pixel-bonsai/art"
	"github.com/KrishRVH/pixel-bonsai/bonsai"
	"github.com/KrishRVH/pixel-bonsai/internal/ansi"
	"github.com/KrishRVH/pixel-bonsai/internal/scene"
)

// A picture is what the render command's flags ask for.
type picture struct {
	variety string
	growth  float64
	scale   float64
	scenery bool
	hour    float64
	at      float64
	format  string
	colors  string
	zoom    int
	seconds float64
}

func (p *picture) flags(fs *flag.FlagSet) {
	fs.StringVar(&p.variety, "variety", bonsai.Default().ID, "variety: "+strings.Join(bonsai.IDs(), ", "))
	fs.Float64Var(&p.growth, "growth", -1, "age from 0 (seed) to 1 (venerable); required")
	fs.Float64Var(&p.scale, "scale", 1, fmt.Sprintf("canvas scale from %g to %g", art.MinScale, art.MaxScale))
	fs.BoolVar(&p.scenery, "scenery", false, "draw the place the tree stands in, as a 16:9 picture")
	fs.Float64Var(&p.hour, "hour", art.Noon, "the time of day that lights the scenery, from 0 to 24")
	fs.Float64Var(&p.at, "at", 0, "seconds since the wind began to blow; 0 is a still picture")
	fs.StringVar(&p.format, "format", "ansi", "ansi (half blocks), json, png, or gif (animated)")
	fs.StringVar(&p.colors, "color", ansi.TrueColor.String(), "ansi colors: truecolor, 256, or none")
	fs.IntVar(&p.zoom, "zoom", 1, "png and gif pixels per tree pixel, from 1 to 64")
	fs.Float64Var(&p.seconds, "seconds", 6, "how long a gif runs, up to 60")
}

func (p *picture) check() error {
	switch {
	case !(p.growth >= 0 && p.growth <= 1): // also refuses NaN
		return errors.New("--growth must be from 0 to 1")
	case !(p.scale >= art.MinScale && p.scale <= art.MaxScale):
		return fmt.Errorf("--scale must be from %g to %g", art.MinScale, art.MaxScale)
	case !(p.hour >= 0 && p.hour <= 24):
		return errors.New("--hour must be from 0 to 24")
	case !(p.at >= 0 && p.at <= 1e6):
		return errors.New("--at must be from 0 to 1000000")
	case p.zoom < 1 || p.zoom > 64:
		return errors.New("--zoom must be from 1 to 64")
	case !(p.seconds > 0 && p.seconds <= 60):
		return errors.New("--seconds must be over 0 and at most 60")
	}
	return nil
}

// render prints one picture. It needs no terminal, usage logs, or garden, so any program can draw the tree.
func (a App) render(args []string) error {
	fs := a.flags("render", "pixel-bonsai render --growth G [--variety ID] [--scale S] [--scenery] [--format ansi|json|png|gif]")
	var p picture
	p.flags(fs)
	if err := parseNone(fs, args); err != nil {
		return err
	}
	v, ok := bonsai.Lookup(p.variety)
	if !ok {
		return usageError{fmt.Errorf("unknown variety %q: use %s", p.variety, strings.Join(bonsai.IDs(), ", "))}
	}
	if err := p.check(); err != nil {
		return usageError{err}
	}
	mode, err := ansi.ParseMode(p.colors)
	if err != nil {
		return usageError{err}
	}
	write, ok := map[string]func(io.Writer) error{
		"ansi": func(w io.Writer) error {
			_, err := fmt.Fprintln(w, strings.Join(ansi.HalfBlocks(p.frame(v, p.at), mode), "\n"))
			return err
		},
		"json": func(w io.Writer) error {
			f := p.frame(v, p.at)
			return json.NewEncoder(w).Encode(frameJSON{f.Width(), f.Height(), v.ID, art.StageAt(p.growth).String(), pixelsJSON(f.Pixels())})
		},
		"png": func(w io.Writer) error { return png.Encode(w, zoomed{p.frame(v, p.at), p.zoom}) },
		"gif": func(w io.Writer) error { return p.animate(w, v) },
	}[p.format]
	if !ok {
		return usageError{fmt.Errorf("unknown format %q: use ansi, json, png, or gif", p.format)}
	}
	if err := write(a.Stdout); err != nil {
		return fmt.Errorf("write frame: %w", err)
	}
	return nil
}

// frame draws the picture at a moment.
func (p *picture) frame(v art.Variety, at float64) *art.Frame {
	return p.draw(new(scene.Painter), v, at)
}

func (p *picture) draw(painter *scene.Painter, v art.Variety, at float64) *art.Frame {
	w, h := art.Size(p.scale)
	if p.scenery {
		w, h = scene.Size(p.scale)
	}
	view := scene.View{Variety: v, Growth: p.growth, Moment: art.Moment{T: at}, Hour: p.hour, Scenery: p.scenery, Scale: p.scale}
	return painter.Draw(view, w, h)
}

// frameJSON is render's JSON output: the canvas size, the variety and stage, and the set pixels as [x, y, "rrggbb"]
// in row-major order from the top left.
type frameJSON struct {
	Width   int        `json:"width"`
	Height  int        `json:"height"`
	Variety string     `json:"variety"`
	Stage   string     `json:"stage"`
	Pixels  pixelsJSON `json:"pixels"`
}

type pixelsJSON []art.Pixel

// MarshalJSON implements [json.Marshaler], writing each pixel as a compact array.
func (ps pixelsJSON) MarshalJSON() ([]byte, error) {
	out := make([]byte, 0, len(ps)*18+2)
	out = append(out, '[')
	for k, p := range ps {
		if k > 0 {
			out = append(out, ',')
		}
		out = append(out, '[')
		out = strconv.AppendInt(out, int64(p.X), 10)
		out = append(out, ',')
		out = strconv.AppendInt(out, int64(p.Y), 10)
		out = append(out, ",\""...)
		out = append(out, p.Color.Hex()...)
		out = append(out, "\"]"...)
	}
	return append(out, ']'), nil
}

// zoomed shows a frame with each pixel zoom pixels square.
type zoomed struct {
	f    *art.Frame
	zoom int
}

func (z zoomed) ColorModel() color.Model { return z.f.ColorModel() }

func (z zoomed) Bounds() image.Rectangle {
	return image.Rect(0, 0, z.f.Width()*z.zoom, z.f.Height()*z.zoom)
}

func (z zoomed) At(x, y int) color.Color { return z.f.At(x/z.zoom, y/z.zoom) }
