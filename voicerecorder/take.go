package voicerecorder

import (
	"errors"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/mindsgn-studio/mosaic/voicerecorder/voicerecorderconf"
)

// Recording is a finished take.
//
// Path is a WAV file in the system's temporary directory that is yours to
// upload, move or delete. (SwiftPieces writes AAC .m4a; MyGo encodes WAV.)
// Duration is in seconds, and Samples is loudness from 0 to 1 at about 20 a
// second, at most 160, ready to draw as a waveform.
type Recording struct {
	Path     string
	Duration float64
	Samples  []float64
}

// take collects one recording while its capture streams in on a goroutine.
// The view reads snapshots as it draws; nothing here touches MyGo.
type take struct {
	mu       sync.Mutex
	cap      Capture
	rate     int
	perPeak  int
	samples  []float32
	chunk    []float32
	peaks    []float64
	level    float64
	stopped  bool
	done     bool
	err      error
	finished chan struct{}

	finishOnce sync.Once
	closeOnce  sync.Once
}

// startTake begins a take from src.
func startTake(src Source) (*take, error) {
	cap, err := src.Start()
	if err != nil {
		return nil, err
	}
	rate := cap.Rate()
	if rate <= 0 {
		cap.Close()
		return nil, errors.New("voicerecorder: the source has no sample rate")
	}
	t := &take{
		cap:      cap,
		rate:     rate,
		perPeak:  max(rate/20, 1), // 20 peaks a second
		finished: make(chan struct{}),
	}
	go t.run()
	return t, nil
}

func (t *take) run() {
	buf := make([]float32, 2048)
	for {
		n, err := t.cap.Read(buf)
		if n > 0 {
			t.add(buf[:n])
		}
		if err != nil {
			t.finish(err)
			return
		}
		t.mu.Lock()
		stopped := t.stopped
		t.mu.Unlock()
		if stopped {
			t.finish(nil)
			return
		}
	}
}

// add keeps the samples, and the peak and level of every 50 ms.
func (t *take) add(samples []float32) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stopped {
		return
	}
	t.samples = append(t.samples, samples...)
	t.chunk = append(t.chunk, samples...)
	for len(t.chunk) >= t.perPeak {
		part := t.chunk[:t.perPeak]
		t.peaks = append(t.peaks, voicerecorderconf.Peak(part))
		if lvl := voicerecorderconf.Level(part); lvl > t.level {
			t.level = lvl
		} else {
			t.level *= 0.75
		}
		t.chunk = t.chunk[t.perPeak:]
	}
}

func (t *take) finish(err error) {
	t.finishOnce.Do(func() {
		t.mu.Lock()
		t.done = true
		t.err = err
		t.mu.Unlock()
		close(t.finished)
	})
}

// snapshot is what the view draws: the length so far, the level, the last
// maxPeaks peaks, and whether the source ended.
func (t *take) snapshot(maxPeaks int) (elapsed, level float64, peaks []float64, done bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	elapsed = float64(len(t.samples)) / float64(t.rate)
	level = t.level
	from := max(len(t.peaks)-maxPeaks, 0)
	peaks = append([]float64(nil), t.peaks[from:]...)
	return elapsed, level, peaks, t.done
}

// closeAndWait stops the capture and returns everything recorded. A capture
// that does not unblock gives back what it had after two seconds.
func (t *take) closeAndWait() (samples []float32, rate int, peaks []float64) {
	t.closeOnce.Do(func() { t.cap.Close() })
	select {
	case <-t.finished:
	case <-time.After(2 * time.Second):
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stopped = true
	return t.samples, t.rate, t.peaks
}

// saveWAV writes samples as a mono WAV in the temporary directory.
func saveWAV(samples []float32, rate int) (string, error) {
	f, err := os.CreateTemp("", "mosaic-voice-*.wav")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if err := audio.NewSound(rate, 1, samples).WriteWAV(f); err != nil {
		f.Close()
		os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}
