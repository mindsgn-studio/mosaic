// Package diatextconf holds the pure-Go parts of Dia Text: its props,
// defaults, clamping, easing, text list and sweep-gradient sampling. It does
// not import MyGo, so `go test` runs it anywhere.
package diatextconf

import (
	"math"
	"strings"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// The animation constants from reacticx's dia-text/const.ts.
const (
	ExitDuration  = 260.0 // milliseconds
	EnterDuration = 380.0 // milliseconds
	SwapShift     = 12.0  // DIPs
)

// Props mirrors the props of reacticx's DiaText. reacticx's text prop takes a
// string or an array of strings; here the first three words are Text, Text2
// and Text3, and empty ones are skipped.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Text      string  // the first word, or the only word
	Text2     string  // the second word; empty skips it
	Text3     string  // the third word; empty skips it
	Color0    string  // first sweep colour, "#rgb" or "#rrggbb"
	Color1    string  // second sweep colour
	Color2    string  // third sweep colour
	Color3    string  // fourth sweep colour
	Color4    string  // fifth sweep colour
	BaseColor string  // the resting text colour
	Duration  float64 // sweep length in milliseconds, 50 to 20000
	Delay     float64 // wait before the sweep in milliseconds, 0 to 10000
	Loop      bool    // repeats the sweep, and cycles the words when there are several
	LoopDelay float64 // wait after a sweep in milliseconds, 0 to 10000
	BandRatio float64 // sweep band width as a fraction of the text width, 0.05 to 1
	AutoPlay  bool    // runs the sweep; false shows the resting colour
	FontSize  float64 // font size in DIPs, 8 to 400
	Speed     float64 // animation speed multiplier, 0 to 10
	Paused    bool    // freezes the animation
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Text:      "Dia Text",
		Color0:    "#c679c4",
		Color1:    "#fa3d1d",
		Color2:    "#ffb005",
		Color3:    "#e1e1fe",
		Color4:    "#0358f7",
		BaseColor: "#111111",
		Duration:  1500,
		LoopDelay: 500,
		BandRatio: 0.34,
		AutoPlay:  true,
		FontSize:  48,
		Speed:     1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if p.Text == "" && p.Text2 == "" && p.Text3 == "" {
		p.Text = d.Text
	}
	for i, c := range []*string{&p.Color0, &p.Color1, &p.Color2, &p.Color3, &p.Color4} {
		if _, err := kit.ParseHex(*c); err != nil {
			*c = []string{d.Color0, d.Color1, d.Color2, d.Color3, d.Color4}[i]
		}
	}
	if _, err := kit.ParseHex(p.BaseColor); err != nil {
		p.BaseColor = d.BaseColor
	}
	p.Duration = kit.Clamp(p.Duration, 50, 20000)
	p.Delay = kit.Clamp(p.Delay, 0, 10000)
	p.LoopDelay = kit.Clamp(p.LoopDelay, 0, 10000)
	p.BandRatio = kit.Clamp(p.BandRatio, 0.05, 1)
	p.FontSize = kit.Clamp(p.FontSize, 8, 400)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Texts is the non-empty words in order. If all are empty it returns one
// empty string, so callers always have a word to draw.
func Texts(p Props) []string {
	out := make([]string, 0, 3)
	for _, s := range []string{p.Text, p.Text2, p.Text3} {
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// TextKey identifies the current list of words, so a change resets the cycle.
func TextKey(p Props) string {
	return strings.Join(Texts(p), "\x00")
}

// EaseInOutCubic is reacticx's Easing.inOut(Easing.cubic).
func EaseInOutCubic(t float64) float64 {
	t = kit.Clamp(t, 0, 1)
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - u*u*u/2
}

// SwapEase is reacticx's cubic-bezier(0.22, 1, 0.36, 1) for the word swap.
func SwapEase(x float64) float64 {
	x = kit.Clamp(x, 0, 1)
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		if bezier(mid, 0.22, 0.36) < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return bezier((lo+hi)/2, 1, 1)
}

func bezier(t, p1, p2 float64) float64 {
	mt := 1 - t
	return 3*mt*mt*t*p1 + 3*mt*t*t*p2 + t*t*t
}

// SweepStripWidth is the gradient strip's width: width*2 + band.
func SweepStripWidth(width, band float64) float64 { return width*2 + band }

// SweepStartOffset is where the strip starts: -(width + band).
func SweepStartOffset(width, band float64) float64 { return -(width + band) }

// SampleGradient samples reacticx's sweep gradient at pos in strip
// coordinates. It returns the colour and an alpha of 0 or 1: base colour
// before the band, the sweep colours across the band, transparent after it.
func SampleGradient(colors []kit.RGB, base kit.RGB, width, band, pos float64) (kit.RGB, float64) {
	if width <= 0 || pos < 0 || pos > SweepStripWidth(width, band) {
		return kit.RGB{}, 0
	}
	if pos < width {
		return base, 1
	}
	if pos > width+band {
		return kit.RGB{}, 0
	}
	if len(colors) == 0 {
		return base, 1
	}
	if len(colors) == 1 || band <= 0 {
		return colors[0], 1
	}
	t := kit.Clamp((pos-width)/band, 0, 1)
	idx := t * float64(len(colors)-1)
	i := int(math.Floor(idx))
	if i >= len(colors)-1 {
		return colors[len(colors)-1], 1
	}
	frac := float32(idx - float64(i))
	return kit.Mix(colors[i], colors[i+1], frac), 1
}
