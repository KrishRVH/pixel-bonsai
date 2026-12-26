package cli

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"io"
	"slices"

	"github.com/KrishRVH/pixel-bonsai/art"
	"github.com/KrishRVH/pixel-bonsai/internal/scene"
)

// gifRate is the frames a second of an animated picture. A GIF counts its delays in hundredths of a second.
const gifRate = 10

// animate writes the picture as a looping GIF that starts at p.at.
func (p *picture) animate(w io.Writer, v art.Variety) error {
	var painter scene.Painter
	frames := make([]*art.Frame, max(1, int(p.seconds*gifRate)))
	for k := range frames {
		frames[k] = p.draw(&painter, v, p.at+float64(k)/gifRate)
	}
	pal := newPalette(frames)
	out := gif.GIF{}
	for k, f := range frames {
		var shown *art.Frame
		disposal := byte(gif.DisposalBackground)
		if p.scenery { // each frame covers the last, so it needs only the pixels that changed
			disposal = gif.DisposalNone
			if k > 0 {
				shown = frames[k-1]
			}
		}
		out.Image = append(out.Image, pal.draw(f, shown, p.zoom))
		out.Delay = append(out.Delay, 100/gifRate)
		out.Disposal = append(out.Disposal, disposal)
	}
	if err := gif.EncodeAll(w, &out); err != nil {
		return fmt.Errorf("encode gif: %w", err)
	}
	return nil
}

// A palette is a GIF's colors: transparent first, then the 255 the frames use most. Every other color takes the
// nearest of them.
type palette struct {
	colors color.Palette
	index  map[art.Color]uint8
}

func newPalette(frames []*art.Frame) palette {
	uses := map[art.Color]int{}
	for _, f := range frames {
		for _, px := range f.Pixels() {
			uses[px.Color]++
		}
	}
	all := make([]art.Color, 0, len(uses))
	for c := range uses {
		all = append(all, c)
	}
	slices.SortFunc(all, func(a, b art.Color) int { return cmp.Or(cmp.Compare(uses[b], uses[a]), cmp.Compare(a, b)) })
	pal := palette{colors: color.Palette{color.NRGBA{}}, index: map[art.Color]uint8{}}
	for _, c := range all {
		if len(pal.colors) < 256 {
			pal.colors = append(pal.colors, opaque(c))
		}
		if len(pal.colors) == 256 {
			break
		}
	}
	solid := pal.colors[1:]
	for _, c := range all {
		pal.index[c] = uint8(1 + solid.Index(opaque(c))) //nolint:gosec // A palette has at most 256 colors.
	}
	return pal
}

func opaque(c art.Color) color.NRGBA {
	r, g, b := c.RGB()
	return color.NRGBA{R: r, G: g, B: b, A: 0xff}
}

// draw returns a frame's image. It leaves the pixels that are the same in the frame already shown, if any, transparent.
func (p palette) draw(f, shown *art.Frame, zoom int) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, f.Width()*zoom, f.Height()*zoom), p.colors)
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			c, ok := f.Pixel(x/zoom, y/zoom)
			if ok && shown != nil {
				was, _ := shown.Pixel(x/zoom, y/zoom)
				ok = was != c
			}
			if ok {
				img.Pix[y*img.Stride+x] = p.index[c]
			}
		}
	}
	return img
}
