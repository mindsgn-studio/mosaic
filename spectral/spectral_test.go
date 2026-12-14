package spectral

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func render(t *testing.T, p Props) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { Wave(p) }, p.Width, p.Height)
	return tt.Image()
}

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

func TestWaveDrawsAColourfulRoundedCard(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 40
	p.BorderRadius = 14
	img := render(t, p)

	centre := at(img, 48, 20)
	if centre[3] < 200 {
		t.Fatalf("centre pixel is not opaque: %v", centre)
	}

	seen := map[[4]uint8]bool{}
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			seen[at(img, x, y)] = true
		}
	}
	if len(seen) < 20 {
		t.Errorf("only %d colours: the wave is not drawing its pattern", len(seen))
	}

	// The corners are cut by BorderRadius: with no radius the corner is
	// painted, with a radius it is not.
	flat := p
	flat.BorderRadius = 0
	if at(img, 0, 0) == at(render(t, flat), 0, 0) {
		t.Error("the corner looks the same with and without BorderRadius")
	}
}

func TestCustomColoursChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	spectral := render(t, p)
	p.Color0, p.Color1, p.Color2 = "#ff0000", "#00ff00", "#0000ff"
	custom := render(t, p)
	if at(spectral, 32, 16) == at(custom, 32, 16) {
		t.Error("the centre pixel is unchanged by the custom palette")
	}
}

func TestBorderChangesTheEdge(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	p.BorderRadius = 10
	plain := render(t, p)
	p.BorderWidth = 6
	p.BorderColor = "#ffffff"
	bordered := render(t, p)
	if at(plain, 32, 1) == at(bordered, 32, 1) {
		t.Error("the top edge is unchanged by a 6 DIP border")
	}
}

// TestFullShaderDraws runs the animated shader on the CPU interpreter, which
// catches a uniform name that does not match the shader. The window's own
// renderer is never accelerated in a Tester, so Wave alone would only ever
// exercise the fallback.
func TestFullShaderDraws(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(16), s.Height(8)).Draw(func(p *ui.Painter, r ui.Rect) {
			pr := DefaultProps()
			pr.Iterations = 0
			paintFull(p, r, pr, 0.3)
		})
	}, 16, 8)
	if a := at(tt.Image(), 8, 4)[3]; a == 0 {
		t.Error("the full shader drew nothing")
	}
}
