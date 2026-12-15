// Package voicerecorder is a hold-to-record voice message control for MyGo
// native UI: press and hold the mic, slide toward the leading edge to cancel,
// slide up to lock hands-free, or let go to send.
//
// It is an independent MyGo implementation inspired by SwiftPieces' Voice
// Recorder (SwiftUI, https://swiftpieces.com/docs/components/media/voice-recorder).
// It shares the interaction, not the source.
//
// MyGo has no microphone capture, so the recorder takes a Source. Simulated
// records a speech-like tone for previews; an app that records real audio
// implements Source with its platform's input:
//
//	voicerecorder.VoiceRecorder(voicerecorder.DefaultProps(), voicerecorder.Options{
//		Source: voicerecorder.Simulated{},
//		OnSend: func(r voicerecorder.Recording) { upload(r.Path) },
//	})
//
// It fills the width its parent gives it and is Height tall.
package voicerecorder

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/voicerecorder/voicerecorderconf"
)

// Props are the recorder's visual props; see voicerecorderconf.Props.
type Props = voicerecorderconf.Props

// DefaultProps returns the default look.
func DefaultProps() Props { return voicerecorderconf.Defaults() }

// Messages are the recorder's copy. The zero Messages are the defaults, so set
// only what you want to change.
type Messages struct {
	Record   string // the mic's accessibility label at rest
	Hold     string // the hint after a tap or a hold that was too short
	Slide    string // the hint inside the capsule while holding
	Send     string // the send button's label
	Delete   string // the trash's label
	TooShort string // the hint when a take was shorter than MinDuration
	Stopped  string // the hint when the source ended a take
	Failed   string // the hint when the source could not start
}

// DefaultMessages returns the English copy.
func DefaultMessages() Messages {
	return Messages{
		Record:   "Record voice message",
		Hold:     "Hold to record, release to send",
		Slide:    "Slide to cancel",
		Send:     "Send",
		Delete:   "Delete",
		TooShort: "Hold longer to record",
		Stopped:  "Recording stopped",
		Failed:   "Could not record",
	}
}

// fill returns m with every empty line the default.
func (m Messages) fill() Messages {
	d := DefaultMessages()
	for _, f := range []struct {
		got  *string
		want string
	}{
		{&m.Record, d.Record}, {&m.Hold, d.Hold}, {&m.Slide, d.Slide},
		{&m.Send, d.Send}, {&m.Delete, d.Delete}, {&m.TooShort, d.TooShort},
		{&m.Stopped, d.Stopped}, {&m.Failed, d.Failed},
	} {
		if *f.got == "" {
			*f.got = f.want
		}
	}
	return m
}

// Options are the recorder's non-visual settings: where the sound comes from
// and what to do with it.
type Options struct {
	// Source records the take. Nil is Simulated.
	Source Source
	// OnSend gets each finished take. The file is yours to move, upload or
	// delete.
	OnSend func(Recording)
	// OnCancel runs when a take is discarded: slid away, shorter than
	// MinDuration, or stopped by its source.
	OnCancel func()
	// OnPhase runs when the recorder changes phase. It runs as the grid
	// draws, so do not change signals or the view from it.
	OnPhase func(Phase)
	// Messages replaces any of the copy.
	Messages Messages
}

// VoiceRecorder builds a recorder of fixed props in the view being built.
func VoiceRecorder(props Props, opts Options) {
	VoiceRecorderFunc(func() Props { return props }, opts)
}

// VoiceRecorderFunc builds a recorder whose props come from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// recorder follows them. Height is read once, as it is built, because it sets
// the layout.
func VoiceRecorderFunc(props func() Props, opts Options) {
	m := &machine{opts: opts, msg: opts.Messages.fill()}
	if m.opts.Source == nil {
		m.opts.Source = Simulated{}
	}
	height := voicerecorderconf.Normalize(props()).Height

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Px(float32(height)))).
		Focusable().
		Role(ui.RoleButton).
		Label(m.msg.Record)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		m.frame(p, r, voicerecorderconf.Normalize(props()))
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		m.events = append(m.events, pointerEvent{kind: ev.Kind, at: ui.Point{X: ev.X, Y: ev.Y}})
		el.Repaint()
	})

	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyEscape:
			if m.phase != Idle {
				m.commands = append(m.commands, commandCancel)
				el.Repaint()
				return true
			}
		case ui.KeyEnter:
			if m.phase == Locked {
				m.commands = append(m.commands, commandSend)
				el.Repaint()
				return true
			}
		}
		return false
	})

	ui.OnCleanup(m.dispose)
}

// Phase is what the recorder is doing.
type Phase uint8

const (
	// Idle is at rest.
	Idle Phase = iota
	// Holding records while the mic is held.
	Holding
	// Locked records hands-free.
	Locked
)

// String names the phase.
func (p Phase) String() string {
	switch p {
	case Holding:
		return "holding"
	case Locked:
		return "locked"
	default:
		return "idle"
	}
}

// axis is what a held finger is dragging toward.
type axis uint8

const (
	axisNone axis = iota
	axisCancel
	axisLock
)

// pointerEvent is a pointer event waiting for the next draw, which has the
// frame's time.
type pointerEvent struct {
	kind ui.PointerEventKind
	at   ui.Point
}

// command is a key or cleanup asking for something between frames.
type command uint8

const (
	commandSend command = iota + 1
	commandCancel
)

// machine is one recorder's state. The view makes it once; Draw advances it.
type machine struct {
	opts   Options
	msg    Messages
	phase  Phase
	reduce bool
	last   time.Time

	events   []pointerEvent
	commands []command

	pending  bool
	downAt   ui.Point
	downTime time.Time
	moved    float64
	axis     axis
	slide    float64 // toward the leading edge
	stretch  float64 // up the lock lane
	armed    bool    // past the discard threshold
	side     float64 // the control's height, set each frame
	width    float64 // the control's width, set each frame

	take    *take
	elapsed float64
	level   float64
	peaks   []float64

	swell   float64 // 0 to 1, the mic's press
	melt    float64 // the capsule on its way home
	breathe float64
	hint    string
	hintFor float64
}

const (
	holdDelay = 180 * time.Millisecond
	lockReach = 56.0
)

// frame draws one frame and advances the recorder.
func (m *machine) frame(p *ui.Painter, r ui.Rect, pr Props) {
	now := p.Now()
	dt := 0.0
	if !m.last.IsZero() {
		dt = math.Min(math.Max(now.Sub(m.last).Seconds(), 0), 0.1)
	}
	m.last = now
	m.side = pr.Height
	m.width = float64(r.W)
	m.reduce = p.ReduceMotion()

	m.process(pr, r)
	if m.pending && now.Sub(m.downTime) >= holdDelay && m.moved < 10 {
		m.begin()
	}
	m.readTake(pr)
	m.advance(dt)
	m.draw(p, r, pr)
	if m.active() {
		p.AnimationFrame()
	}
}

// process runs the queued commands and pointer events.
func (m *machine) process(pr Props, r ui.Rect) {
	for _, c := range m.commands {
		switch c {
		case commandSend:
			m.send(pr)
		case commandCancel:
			m.discard(true)
		}
	}
	m.commands = m.commands[:0]
	for _, ev := range m.events {
		switch ev.kind {
		case ui.PointerPress:
			m.press(ev.at, r, pr)
		case ui.PointerMove:
			m.move(ev.at)
		case ui.PointerRelease:
			m.release(pr)
		case ui.PointerCancel:
			m.interrupt()
		}
	}
	m.events = m.events[:0]
}

// press starts a hold, or acts on a locked take's buttons.
func (m *machine) press(at ui.Point, r ui.Rect, pr Props) {
	side := float32(pr.Height)
	switch m.phase {
	case Locked:
		switch {
		case at.X >= r.X+r.W-side:
			m.send(pr)
		case at.X <= r.X+side:
			m.discard(true)
		}
	case Holding:
		// A second press has no job while the first is held.
	default:
		if at.X < r.X+r.W-side {
			return // the mic is at the trailing end
		}
		m.pending = true
		m.downAt = at
		m.downTime = m.last
		m.moved = 0
		m.axis = axisNone
		m.slide, m.stretch, m.armed = 0, 0, false
	}
}

// move tracks a held finger: toward the leading edge to cancel, up to lock.
func (m *machine) move(at ui.Point) {
	if m.pending {
		if distance(at, m.downAt) > 10 {
			m.pending = false // a drag, not a hold: let it be a scroll
		}
		return
	}
	if m.phase != Holding {
		return
	}
	dx := float64(m.downAt.X - at.X) // toward the leading edge, in LTR
	dy := float64(m.downAt.Y - at.Y) // up
	d := math.Hypot(dx, dy)

	if m.axis == axisNone && d > 10 {
		if dy >= dx && dy > 0 {
			m.axis = axisLock
		} else if dx > 0 {
			m.axis = axisCancel
		}
	} else if m.axis != axisNone && d < 6 {
		m.axis = axisNone
	}

	switch m.axis {
	case axisCancel:
		m.slide = math.Max(dx, 0)
		m.stretch = 0
		reach := m.cancelReach()
		m.armed = m.slide >= reach
		if m.slide >= reach*1.7 {
			m.discard(true)
		}
	case axisLock:
		m.stretch = math.Min(math.Max(dy, 0), lockReach)
		m.slide = 0
		m.armed = false
		if m.stretch >= lockReach {
			m.setPhase(Locked)
			m.axis = axisNone
			m.stretch = 0
		}
	default:
		m.slide, m.stretch, m.armed = 0, 0, false
	}
}

// release finishes a hold: send it, or discard it as too short or armed.
func (m *machine) release(pr Props) {
	if m.pending {
		m.pending = false
		m.hint, m.hintFor = m.msg.Hold, 2.2
		return
	}
	if m.phase != Holding {
		return
	}
	switch {
	case m.armed:
		m.discard(true)
	case m.elapsed < pr.MinDuration:
		m.discard(false)
		m.hint, m.hintFor = m.msg.TooShort, 2.2
	default:
		m.send(pr)
	}
}

// begin starts a take.
func (m *machine) begin() {
	t, err := startTake(m.opts.Source)
	if err != nil {
		m.hint, m.hintFor = m.msg.Failed, 2.2
		m.pending = false
		return
	}
	m.take = t
	m.setPhase(Holding)
	m.pending = false
	m.elapsed, m.level, m.peaks = 0, 0, nil
	m.slide, m.stretch, m.armed = 0, 0, false
	m.hint, m.hintFor = "", 0
}

// readTake follows the source, and ends the take at the maximum.
func (m *machine) readTake(pr Props) {
	if m.take == nil {
		return
	}
	elapsed, level, peaks, done := m.take.snapshot(160)
	m.elapsed, m.level, m.peaks = elapsed, level, peaks
	if done {
		m.interrupt()
		return
	}
	if m.elapsed >= pr.MaxDuration {
		m.send(pr)
	}
}

// send finishes the take and hands it to OnSend.
func (m *machine) send(pr Props) {
	if m.take == nil {
		return
	}
	samples, rate, peaks := m.take.closeAndWait()
	m.take = nil
	m.setPhase(Idle)
	m.melt = 1
	m.slide, m.stretch, m.armed = 0, 0, false
	m.elapsed, m.level, m.peaks = 0, 0, nil

	duration := float64(len(samples)) / float64(rate)
	if duration < pr.MinDuration {
		m.hint, m.hintFor = m.msg.TooShort, 2.2
		return
	}
	path, err := saveWAV(samples, rate)
	if err != nil {
		m.hint, m.hintFor = m.msg.Failed, 2.2
		return
	}
	if m.opts.OnSend != nil {
		m.opts.OnSend(Recording{Path: path, Duration: duration, Samples: voicerecorderconf.Downsample(peaks, 160)})
	}
}

// discard throws the take away; notify runs OnCancel.
func (m *machine) discard(notify bool) {
	was := m.phase
	if m.take != nil {
		m.take.closeAndWait()
		m.take = nil
	}
	m.setPhase(Idle)
	m.melt = 1
	m.slide, m.stretch, m.armed = 0, 0, false
	m.elapsed, m.level, m.peaks = 0, 0, nil
	if notify && was != Idle && m.opts.OnCancel != nil {
		m.opts.OnCancel()
	}
}

// interrupt stops a take the source ended, keeping what played out.
func (m *machine) interrupt() {
	if m.take == nil {
		return
	}
	m.take.closeAndWait()
	m.take = nil
	m.setPhase(Idle)
	m.melt = 1
	m.slide, m.stretch, m.armed = 0, 0, false
	m.hint, m.hintFor = m.msg.Stopped, 2.2
	if m.opts.OnCancel != nil {
		m.opts.OnCancel()
	}
}

// dispose stops a take when the view goes away.
func (m *machine) dispose() {
	if m.take != nil {
		m.take.closeAndWait()
		m.take = nil
	}
	m.setPhase(Idle)
}

// setPhase changes the phase and tells OnPhase.
func (m *machine) setPhase(p Phase) {
	if m.phase == p {
		return
	}
	m.phase = p
	if m.opts.OnPhase != nil {
		m.opts.OnPhase(p)
	}
}

// advance moves the eased values on.
func (m *machine) advance(dt float64) {
	target := 0.0
	if m.phase != Idle {
		target = 1
	}
	if m.reduce {
		m.swell = target
	} else {
		m.swell += (target - m.swell) * math.Min(dt*18, 1)
	}
	if m.melt > 0 {
		m.melt = math.Max(m.melt-dt/0.25, 0)
	}
	m.breathe += dt
	if m.hintFor > 0 {
		m.hintFor -= dt
		if m.hintFor <= 0 {
			m.hint = ""
		}
	}
}

// active reports whether another frame is needed.
func (m *machine) active() bool {
	return m.pending || m.phase != Idle || m.melt > 0 || m.hintFor > 0
}

// cancelReach is how far toward the leading edge a discard arms.
func (m *machine) cancelReach() float64 {
	return math.Max(math.Min(110, (float64(m.width)-m.side)*0.42), 40)
}

// distance is the length of b-a.
func distance(a, b ui.Point) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}
