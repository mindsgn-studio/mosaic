package voicerecorder

import (
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
)

// fakeSource is a capture that hands over one chunk, then waits for Close.
type fakeSource struct {
	rate  int
	chunk []float32
}

func (f *fakeSource) Start() (Capture, error) {
	return &fakeCapture{rate: f.rate, buf: f.chunk, done: make(chan struct{})}, nil
}

type fakeCapture struct {
	rate int
	buf  []float32
	pos  int
	done chan struct{}
	once sync.Once
}

func (c *fakeCapture) Rate() int { return c.rate }

func (c *fakeCapture) Read(dst []float32) (int, error) {
	if c.pos < len(c.buf) {
		n := copy(dst, c.buf[c.pos:])
		c.pos += n
		return n, nil
	}
	<-c.done
	return 0, io.EOF
}

func (c *fakeCapture) Close() error {
	c.once.Do(func() { close(c.done) })
	return nil
}

// tone is seconds of a quiet sine at rate.
func tone(rate int, seconds float64) []float32 {
	n := int(float64(rate) * seconds)
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(0.5 * float64(i%20) / 20)
	}
	return out
}

type result struct {
	sent   []Recording
	cancel int
}

func mount(t *testing.T, src Source, modify func(*Props)) (*ui.Tester, *result) {
	t.Helper()
	var got result
	p := DefaultProps()
	if modify != nil {
		modify(&p)
	}
	tt := ui.NewTester(func() {
		VoiceRecorder(p, Options{
			Source:   src,
			OnSend:   func(r Recording) { got.sent = append(got.sent, r) },
			OnCancel: func() { got.cancel++ },
		})
	}, 320, 52)
	return tt, &got
}

func TestHoldAndReleaseSendsAWAV(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	tt, got := mount(t, src, nil)
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.Advance(250 * time.Millisecond)
	time.Sleep(20 * time.Millisecond) // the capture goroutine has the chunk
	tt.ReleaseButton(mic, 0)
	tt.Advance(500 * time.Millisecond)

	if len(got.sent) != 1 {
		t.Fatalf("sent %d recordings, want 1", len(got.sent))
	}
	rec := got.sent[0]
	if rec.Duration < 0.9 || rec.Duration > 1.1 {
		t.Errorf("duration = %v, want about 1", rec.Duration)
	}
	if len(rec.Samples) == 0 {
		t.Error("no waveform samples")
	}
	data, err := os.ReadFile(rec.Path)
	if err != nil {
		t.Fatalf("reading the take: %v", err)
	}
	if _, err := audio.DecodeSound(data); err != nil {
		t.Errorf("the take is not a WAV audio reads: %v", err)
	}
	os.Remove(rec.Path)
	if got.cancel != 0 {
		t.Errorf("cancel ran %d times", got.cancel)
	}
}

func TestQuickTapOnlyHints(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	tt, got := mount(t, src, nil)
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.ReleaseButton(mic, 0)
	tt.Advance(300 * time.Millisecond)

	if len(got.sent) != 0 || got.cancel != 0 {
		t.Errorf("a tap sent %d and cancelled %d, want none", len(got.sent), got.cancel)
	}
}

func TestTooShortIsDiscardedWithoutCancel(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 0.1)}
	tt, got := mount(t, src, nil)
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.Advance(250 * time.Millisecond)
	tt.ReleaseButton(mic, 0)
	tt.Advance(300 * time.Millisecond)

	if len(got.sent) != 0 {
		t.Errorf("a short take was sent: %v", got.sent)
	}
	if got.cancel != 0 {
		t.Errorf("a short take ran OnCancel %d times, want 0", got.cancel)
	}
}

func TestSlideToCancel(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	tt, got := mount(t, src, nil)
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.Advance(250 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 120, Y: 26})
	tt.ReleaseButton(ui.Point{X: 120, Y: 26}, 0)
	tt.Advance(300 * time.Millisecond)

	if len(got.sent) != 0 {
		t.Errorf("a cancelled take was sent: %v", got.sent)
	}
	if got.cancel != 1 {
		t.Errorf("OnCancel ran %d times, want 1", got.cancel)
	}
}

func TestSlideUpLocksThenSendButtonSends(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	tt, got := mount(t, src, nil)
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.Advance(250 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 300, Y: -40})
	tt.ReleaseButton(ui.Point{X: 300, Y: -40}, 0)
	tt.Advance(100 * time.Millisecond)
	time.Sleep(20 * time.Millisecond)

	if len(got.sent) != 0 || got.cancel != 0 {
		t.Fatalf("locking sent %d and cancelled %d, want neither yet", len(got.sent), got.cancel)
	}

	// Locked, the mic is the send button.
	tt.PressButton(mic, 0, 1)
	tt.ReleaseButton(mic, 0)
	tt.Advance(500 * time.Millisecond)

	if len(got.sent) != 1 {
		t.Fatalf("send button sent %d recordings, want 1", len(got.sent))
	}
	os.Remove(got.sent[0].Path)
}

func TestMaximumSendsByItself(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	tt, got := mount(t, src, func(p *Props) { p.MaxDuration = 0.5 })
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.Advance(250 * time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	tt.Advance(100 * time.Millisecond)

	if len(got.sent) != 1 {
		t.Fatalf("the maximum sent %d recordings, want 1", len(got.sent))
	}
	os.Remove(got.sent[0].Path)
}

func TestPhaseCallback(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	var phases []Phase
	tt := ui.NewTester(func() {
		VoiceRecorder(DefaultProps(), Options{
			Source:  src,
			OnSend:  func(Recording) {},
			OnPhase: func(p Phase) { phases = append(phases, p) },
		})
	}, 320, 52)
	mic := ui.Point{X: 300, Y: 26}

	tt.PressButton(mic, 0, 1)
	tt.Advance(250 * time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	tt.ReleaseButton(mic, 0)
	tt.Advance(500 * time.Millisecond)

	if len(phases) < 2 || phases[0] != Holding || phases[len(phases)-1] != Idle {
		t.Errorf("phases = %v, want Holding then Idle", phases)
	}
}

func TestPressAwayFromTheMicDoesNothing(t *testing.T) {
	src := &fakeSource{rate: 16000, chunk: tone(16000, 1)}
	tt, got := mount(t, src, nil)

	tt.ClickAt(ui.Point{X: 60, Y: 26})
	tt.Advance(300 * time.Millisecond)

	if len(got.sent) != 0 || got.cancel != 0 {
		t.Errorf("a press away from the mic sent %d and cancelled %d", len(got.sent), got.cancel)
	}
	if tt.FrameRequested() {
		t.Error("a press away from the mic started an animation")
	}
}

func TestSimulatedRecordsARealTone(t *testing.T) {
	src := Simulated{Rate: 1000}
	cap, err := src.Start()
	if err != nil {
		t.Fatal(err)
	}
	defer cap.Close()
	buf := make([]float32, 200)
	if n, err := cap.Read(buf); n != len(buf) || err != nil {
		t.Fatalf("Read = %d, %v", n, err)
	}
	var loud bool
	for _, v := range buf {
		if v != 0 {
			loud = true
		}
	}
	if !loud {
		t.Error("the simulated source is silent")
	}
}
