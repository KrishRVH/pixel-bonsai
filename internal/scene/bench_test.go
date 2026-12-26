package scene_test

import (
	"testing"

	"github.com/KrishRVH/pixel-bonsai/art"
	"github.com/KrishRVH/pixel-bonsai/bonsai"
	"github.com/KrishRVH/pixel-bonsai/internal/scene"
)

// BenchmarkPicture draws a pane 200 cells by 54 lines a tenth of a second at a time, as the live view does.
func BenchmarkPicture(b *testing.B) {
	for _, v := range bonsai.Varieties() {
		b.Run(v.ID, func(b *testing.B) {
			var p scene.Painter
			t := 1.0
			for b.Loop() {
				t += 0.1
				p.Draw(scene.View{Variety: v, Growth: 1, Hour: 21, Scenery: true, Moment: art.Moment{T: t}}, 200, 108)
			}
		})
	}
}
