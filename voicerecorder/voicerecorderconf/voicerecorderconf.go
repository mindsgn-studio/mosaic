// Package voicerecorderconf holds the pure-Go parts of the Voice Recorder: its
// props, defaults, clamping, time formatting and waveform maths. It does not
// import MyGo, so `go test` runs it anywhere.
package voicerecorderconf

import (
	"fmt"
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the Voice Recorder's visual props.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Height 0 is clamped to 44, not read as "unset").
type Props struct {
	Height         float64 // control height and mic diameter in DIPs, 44 to 200
	Accent         string  // the recording mic, send button and countdown, "#rgb" or "#rrggbb"
	AccentInk      string  // glyphs and digits on Accent
	LabelColor     string  // mic glyph at rest, time, hints; "" is the theme's text
	SecondaryColor string  // slide hint and lock glyphs; "" is the theme's muted text
	BarsColor      string  // live level bars; "" is the theme's text
	BarWidth       float64 // width of one bar in DIPs, 1 to 20
	BarSpacing     float64 // gap between bars in DIPs, 0 to 20
	MinDuration    float64 // shortest take sent, in seconds, 0 to MaxDuration
	MaxDuration    float64 // longest take, in seconds, 1 to 3600
}

// Defaults returns the default look.
func Defaults() Props {
	return Props{
		Height:      52,
		Accent:      "#ff0000",
		AccentInk:   "#141414",
		BarWidth:    3,
		BarSpacing:  2,
		MinDuration: 0.6,
		MaxDuration: 300,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	p.Height = kit.Clamp(p.Height, 44, 200)
	p.BarWidth = kit.Clamp(p.BarWidth, 1, 20)
	p.BarSpacing = kit.Clamp(p.BarSpacing, 0, 20)
	p.MaxDuration = kit.Clamp(p.MaxDuration, 1, 3600)
	p.MinDuration = kit.Clamp(p.MinDuration, 0, 60)
	if p.MinDuration > p.MaxDuration {
		p.MinDuration = p.MaxDuration
	}
	if _, err := kit.ParseHex(p.Accent); err != nil {
		p.Accent = d.Accent
	}
	if _, err := kit.ParseHex(p.AccentInk); err != nil {
		p.AccentInk = d.AccentInk
	}
	for _, c := range []*string{&p.LabelColor, &p.SecondaryColor, &p.BarsColor} {
		if *c != "" {
			if _, err := kit.ParseHex(*c); err != nil {
				*c = ""
			}
		}
	}
	return p
}

// FormatTime writes seconds as a clock: 0:07, 12:34, and 1:02:07 past an hour.
func FormatTime(seconds float64) string {
	if seconds < 0 || math.IsNaN(seconds) {
		seconds = 0
	}
	total := int(seconds)
	h, m, s := total/3600, total/60%60, total%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

// Level is a chunk of mono samples' loudness from 0 to 1: its root mean square,
// scaled so ordinary speech fills most of the range.
func Level(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, v := range samples {
		sum += float64(v) * float64(v)
	}
	rms := math.Sqrt(sum / float64(len(samples)))
	return kit.Clamp(rms*3, 0, 1)
}

// Peak is a chunk's loudest sample as a magnitude from 0 to 1.
func Peak(samples []float32) float64 {
	var peak float64
	for _, v := range samples {
		if a := math.Abs(float64(v)); a > peak {
			peak = a
		}
	}
	return kit.Clamp(peak, 0, 1)
}

// Downsample fits peaks into at most n values, keeping the loudest of each
// stretch so a long take keeps its shape.
func Downsample(peaks []float64, n int) []float64 {
	if n <= 0 {
		return nil
	}
	if len(peaks) <= n {
		return append([]float64(nil), peaks...)
	}
	out := make([]float64, n)
	for i := range out {
		from := i * len(peaks) / n
		to := (i + 1) * len(peaks) / n
		if to <= from {
			to = from + 1
		}
		var max float64
		for _, v := range peaks[from:to] {
			if v > max {
				max = v
			}
		}
		out[i] = max
	}
	return out
}

// Bars is how many bars fit in width: whole bars and gaps, the first bar's
// width included.
func Bars(width, barWidth, spacing float64) int {
	if width <= 0 || barWidth <= 0 {
		return 0
	}
	return int((width + spacing) / (barWidth + spacing))
}
