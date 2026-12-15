package chrome

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func render(t *testing.T, p Props, children ...func()) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { ChromeBackdrop(p, children...) }, p.Width, p.Height)
	return tt.Image()
}

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

// A Tester's renderer is never accelerated, so render only exercises the
// fallback; renderFull draws the animated shader directly.
func renderFull(t *testing.T, p Props, phase float64) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		// A black background makes a transparent pixel of the shader black.
		ui.Box().Style(s.Width(p.Width), s.Height(p.Height), s.Background(s.RGB(0, 0, 0))).Draw(func(pt *ui.Painter, r ui.Rect) {
			paintFull(pt, r, p, phase)
		})
	}, p.Width, p.Height)
	return tt.Image()
}

func distinct(img *image.RGBA) int {
	seen := map[[4]uint8]bool{}
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			seen[at(img, x, y)] = true
		}
	}
	return len(seen)
}

func differ(a, b *image.RGBA) bool {
	for y := 0; y < a.Rect.Dy(); y++ {
		for x := 0; x < a.Rect.Dx(); x++ {
			if at(a, x, y) != at(b, x, y) {
				return true
			}
		}
	}
	return false
}

func TestBackdropFillsItsBox(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 64
	img := render(t, p)

	if a := at(img, 48, 32)[3]; a != 255 {
		t.Fatalf("the centre is not opaque: %v", at(img, 48, 32))
	}
	if n := distinct(img); n < 20 {
		t.Errorf("only %d colours: the backdrop is not drawing its pattern", n)
	}
}

func TestColoursChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	original := render(t, p)
	p.AccentColor, p.BaseColor = "#ff0000", "#00ff00"
	custom := render(t, p)
	if !differ(original, custom) {
		t.Error("the colours changed nothing")
	}
}

func TestBaseOpacityChangesAlpha(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	p.Intensity = 0 // no brightness to push the alpha up
	p.BaseOpacity = 1
	opaque := at(render(t, p), 32, 32)
	p.BaseOpacity = 0.2
	thin := at(render(t, p), 32, 32)
	if opaque == thin {
		t.Errorf("BaseOpacity changed nothing: %v", opaque)
	}
}

func TestRadiusClipsTheCorner(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	square := render(t, p)
	p.BorderRadius = 20
	round := render(t, p)
	if at(square, 1, 1) == at(round, 1, 1) {
		t.Error("the corner looks the same with and without BorderRadius")
	}
}

func TestChildrenDrawOver(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 64
	img := render(t, p, func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(255, 0, 0)))
	})
	c := at(img, 48, 32)
	if c[0] < 200 || c[1] > 60 || c[2] > 60 {
		t.Errorf("the child did not draw in the centre: %v", c)
	}
}

// TestFullShaderDraws runs the animated shader on the CPU interpreter, which
// catches a uniform name that does not match the shader.
func TestFullShaderDraws(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	if got := at(renderFull(t, p, 1.3), 32, 32); got == [4]uint8{0, 0, 0, 255} {
		t.Error("the full shader drew nothing")
	}
}

func TestVariantsDiffer(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	var last *image.RGBA
	for _, v := range []float64{VariantSolid, VariantStudio, VariantPool, VariantGrid} {
		p.Variant = v
		img := renderFull(t, p, 1.3)
		if last != nil && !differ(last, img) {
			t.Errorf("variant %v looks the same as the one before it", v)
		}
		last = img
	}
}

func TestTimeChangesThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	p.Variant = VariantPool
	if !differ(renderFull(t, p, 0), renderFull(t, p, 5)) {
		t.Error("the pool did not change over time")
	}
}
