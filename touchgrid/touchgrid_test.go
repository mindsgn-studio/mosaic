package touchgrid

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// mount makes a grid filling a 320×240 test window.
func mount(t *testing.T, props Props) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() { TouchGrid(props) }, 320, 240)
}

func TestDragKeepsFramesUntilItRests(t *testing.T) {
	tt := mount(t, DefaultProps())

	tt.PressButton(ui.Point{X: 160, Y: 120}, 0, 1)
	if !tt.FrameRequested() {
		t.Fatal("a pressed grid asked for no frame")
	}
	tt.Advance(100 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 200, Y: 140})
	tt.ReleaseButton(ui.Point{X: 200, Y: 140}, 0)

	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("the grid never came to rest after a drag")
	}
}

func TestTapSendsARippleThenRests(t *testing.T) {
	tt := mount(t, DefaultProps())

	tt.ClickAt(ui.Point{X: 160, Y: 120})
	if !tt.FrameRequested() {
		t.Fatal("a tap asked for no frame")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("the ripple never played out")
	}
}

func TestNoRippleWhenRipplesAreOff(t *testing.T) {
	p := DefaultProps()
	p.Ripples = false
	tt := mount(t, p)

	tt.ClickAt(ui.Point{X: 160, Y: 120})
	if tt.FrameRequested() {
		t.Error("a tap asked for a frame with ripples off")
	}
}

func TestReduceMotionRestsToo(t *testing.T) {
	tt := mount(t, DefaultProps())
	tt.SetReduceMotion(true)

	tt.ClickAt(ui.Point{X: 160, Y: 120})
	if !tt.FrameRequested() {
		t.Fatal("a bloom asked for no frame")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("the bloom never played out")
	}
}

func TestPausedKeepsFrames(t *testing.T) {
	p := DefaultProps()
	p.Paused = true
	tt := mount(t, p)

	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("a paused grid should keep frames so unpausing shows at once")
	}
}

func TestProbeHoldsAndReleases(t *testing.T) {
	p := DefaultProps()
	p.Probe = true
	p.ProbeX, p.ProbeY = 160, 120
	tt := mount(t, p)

	if !tt.FrameRequested() {
		t.Fatal("a probe asked for no frame")
	}
	tt.Advance(500 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Fatal("a holding probe stopped asking for frames")
	}
}
