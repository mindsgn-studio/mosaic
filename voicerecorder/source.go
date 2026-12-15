package voicerecorder

import (
	"io"
	"math"
	"sync"
	"time"
)

// Source is where a take's sound comes from: the microphone, a file, or
// Simulated for previews and tests.
//
// MyGo has no microphone capture of its own, so the recorder takes any Source:
// an app that records real audio implements Start with its platform's input
// (or a native module) and returns a Capture of mono float32 samples.
type Source interface {
	// Start begins a take.
	Start() (Capture, error)
}

// Capture is one take's stream of mono samples in [-1, 1].
//
// Read blocks until it has some samples, the capture ends (io.EOF), or Close
// is called, and Close must unblock a blocked Read.
type Capture interface {
	// Rate is the samples a second.
	Rate() int
	// Read fills buf with the next samples and returns how many it wrote.
	Read(buf []float32) (int, error)
	// Close stops the capture and releases the device.
	Close() error
}

// Simulated is a Source that records no microphone and needs no permission: a
// deterministic speech-like tone, phrases with short pauses, at Rate samples a
// second (16000 when 0). It is paced to real time, so a take lasts as long as
// it is held. Use it in previews, tests and demos, and plug in a real Source
// for actual voice messages.
type Simulated struct {
	Rate int
}

// Start begins a simulated take.
func (s Simulated) Start() (Capture, error) {
	rate := s.Rate
	if rate <= 0 {
		rate = 16000
	}
	return &simulatedCapture{rate: rate, start: time.Now(), done: make(chan struct{})}, nil
}

type simulatedCapture struct {
	rate   int
	start  time.Time
	n      int
	done   chan struct{}
	closed bool
	mu     sync.Mutex
}

func (c *simulatedCapture) Rate() int { return c.rate }

func (c *simulatedCapture) Read(buf []float32) (int, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return 0, io.EOF
	}
	base := c.n
	c.n += len(buf)
	done := c.done
	c.mu.Unlock()

	for i := range buf {
		t := float64(base+i) / float64(c.rate)
		buf[i] = float32(speech(t))
	}

	// Pace to real time, as a microphone does.
	ahead := time.Duration(float64(c.n)/float64(c.rate)*float64(time.Second)) - time.Since(c.start)
	if ahead > 0 {
		select {
		case <-time.After(ahead):
		case <-done:
			return 0, io.EOF
		}
	}
	return len(buf), nil
}

func (c *simulatedCapture) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		close(c.done)
	}
	return nil
}

// speech is a deterministic voice-like signal at t seconds: syllables inside
// phrases, with pauses between them.
func speech(t float64) float64 {
	cycle := math.Mod(t, 3.4)
	var gate float64
	switch {
	case cycle < 2.4:
		gate = 1
	case cycle < 2.9:
		gate = 0
	default:
		gate = 0.55
	}
	if gate == 0 {
		return 0
	}
	syllable := 0.5 + 0.5*math.Sin(2*math.Pi*3.3*t)
	env := gate * (0.18 + 0.62*syllable*syllable)
	tone := 0.62*math.Sin(2*math.Pi*150*t) + 0.24*math.Sin(2*math.Pi*300*t) + 0.1*math.Sin(2*math.Pi*450*t)
	return env * tone
}
