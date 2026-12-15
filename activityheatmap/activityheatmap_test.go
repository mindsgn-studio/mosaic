package activityheatmap

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/activityheatmap/activityheatmapconf"
)

// sampleDays is a few weeks of practice, a different amount each day.
func sampleDays(now time.Time) []Day {
	var out []Day
	for i := 0; i < 28; i++ {
		out = append(out, Day{Date: now.AddDate(0, 0, -i), Value: float64((i * 7) % 60)})
	}
	return out
}

// near reports whether c is close to r, g, b, allowing for antialiasing.
func near(c color.Color, r, g, b uint8) bool {
	cr, cg, cb, _ := c.RGBA()
	return abs(int(cr>>8)-int(r)) < 12 && abs(int(cg>>8)-int(g)) < 12 && abs(int(cb>>8)-int(b)) < 12
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestDrawsTheAccent(t *testing.T) {
	p := DefaultProps()
	p.Weeks = 4
	tt := ui.NewTester(func() {
		ActivityHeatmap(p, Data{Days: sampleDays(time.Now())})
	}, 400, 320)
	img := tt.Image()
	found := false
	for y := 0; y < img.Bounds().Dy() && !found; y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if near(img.At(x, y), 0xff, 0x3b, 0x30) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Errorf("no accent pixel: the top-level day did not draw")
	}
}

func TestClickSelectsADay(t *testing.T) {
	p := DefaultProps()
	p.Weeks = 4
	now := time.Now()
	m := activityheatmapconf.Build(Data{Days: sampleDays(now)}, int(p.Weeks), now)
	l := activityheatmapconf.MakeLayout(p, p.ShowsSummary, p.ShowsLegend)
	tt := ui.NewTester(func() {
		ActivityHeatmap(p, Data{Days: sampleDays(now)})
	}, 400, 320)
	box, ok := tt.Find(accessibilityLabel(m))
	if !ok {
		t.Fatalf("the heatmap is not found by its label")
	}
	before := tt.Image()
	x, y, w, h := l.CellRect(m.LastIndex)
	tt.ClickAt(ui.Point{X: box.X + float32(x+w/2), Y: box.Y + float32(y+h/2)})
	tt.Frame()
	after := tt.Image()
	if bytes.Equal(before.Pix, after.Pix) {
		t.Errorf("clicking a day changed nothing: no selection or callout")
	}
}
