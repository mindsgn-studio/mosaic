package aurora

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func render(t *testing.T, p Props) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { Aurora(p) }, p.Width, p.Height)
	return tt.Image()
}

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

func TestAuroraDrawsAnOpaqueSky(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 54
	img := render(t, p)

	if a := at(img, 48, 27)[3]; a < 200 {
		t.Fatalf("centre pixel is not opaque: %v", at(img, 48, 27))
	}

	seen := map[[4]uint8]bool{}
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			seen[at(img, x, y)] = true
		}
	}
	if len(seen) < 10 {
		t.Errorf("only %d colours: the aurora is not drawing its sky", len(seen))
	}
}

func TestAuroraColoursChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 36
	classic := render(t, p)
	p.AuroraColor0, p.AuroraColor1, p.AuroraColor2 = "#ff0000", "#00ff00", "#0000ff"
	p.SkyTop, p.SkyBottom = "#ff00ff", "#ffff00"
	custom := render(t, p)
	if at(classic, 32, 18) == at(custom, 32, 18) {
		t.Error("the centre pixel is unchanged by the colours")
	}
}

// TestFullShaderDraws runs the animated shader on the CPU interpreter, which
// catches a uniform name that does not match the shader. The window's own
// renderer is never accelerated in a Tester, so Aurora alone would only ever
// exercise the fallback.
func TestFullShaderDraws(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(16), s.Height(8)).Draw(func(p *ui.Painter, r ui.Rect) {
			paintFull(p, r, DefaultProps(), 0.3)
		})
	}, 16, 8)
	if a := at(tt.Image(), 8, 4)[3]; a == 0 {
		t.Error("the full shader drew nothing")
	}
}
