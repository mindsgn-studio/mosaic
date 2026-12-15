// Package grainygradientconf holds the pure-Go parts of the Grainy Gradient:
// its props, defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package grainygradientconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// MaxColors is how many blob colours the shader has slots for.
const MaxColors = 5

// Props mirrors the props of reacticx's GrainyGradient.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 and Height 0 are clamped, not "unset", and
// GrainEnabled is false, where the default turns the grain on).
type Props struct {
	Width          float32 // width in DIPs
	Height         float32 // height in DIPs
	Color0         string  // first blob colour, "#rgb" or "#rrggbb"
	Color1         string  // second blob colour
	Color2         string  // third blob colour
	Color3         string  // fourth blob colour
	Color4         string  // fifth blob colour; "" draws only the first four
	Speed          float64 // animation speed multiplier, 0 to 10
	Amplitude      float64 // how far the blobs wander, 0 to 1
	GrainIntensity float64 // strength of the grain, 0 to 1
	GrainSize      float64 // spacing of the grain in DIPs, 0.1 to 16
	GrainEnabled   bool    // draws the grain
	Brightness     float64 // added to every colour channel, -1 to 1
	Paused         bool    // freezes the animation
}

// Defaults returns the default look: a 320 by 200 DIP field of violet, orange
// and pink blobs under fine grain, reacticx's own colours and speed.
func Defaults() Props {
	return Props{
		Width:          320,
		Height:         200,
		Color0:         "#5b0bb5",
		Color1:         "#7c3aed",
		Color2:         "#fb923c",
		Color3:         "#db2777",
		Color4:         "",
		Speed:          2.9,
		Amplitude:      0.1,
		GrainIntensity: 0.112,
		GrainSize:      1.9,
		GrainEnabled:   true,
		Brightness:     0,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Width > 0) {
		p.Width = d.Width
	}
	if p.Width > 4096 {
		p.Width = 4096
	}
	if !(p.Height > 0) {
		p.Height = d.Height
	}
	if p.Height > 4096 {
		p.Height = 4096
	}
	for _, c := range []struct {
		field *string
		def   string
	}{
		{&p.Color0, d.Color0},
		{&p.Color1, d.Color1},
		{&p.Color2, d.Color2},
		{&p.Color3, d.Color3},
		{&p.Color4, d.Color4},
	} {
		if _, err := kit.ParseHex(*c.field); err != nil {
			*c.field = c.def
		}
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.Amplitude = kit.Clamp(p.Amplitude, 0, 1)
	p.GrainIntensity = kit.Clamp(p.GrainIntensity, 0, 1)
	p.GrainSize = kit.Clamp(p.GrainSize, 0.1, 16)
	p.Brightness = kit.Clamp(p.Brightness, -1, 1)
	return p
}

// Colors resolves the blob colours of already-normalized props, in order,
// skipping empty slots, so the result is 1 to MaxColors long (an all-empty set
// falls back to the default first colour).
func Colors(p Props) []kit.RGB {
	out := make([]kit.RGB, 0, MaxColors)
	for _, hex := range [...]string{p.Color0, p.Color1, p.Color2, p.Color3, p.Color4} {
		if hex == "" {
			continue
		}
		c, err := kit.ParseHex(hex)
		if err != nil {
			continue
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		c, _ := kit.ParseHex(Defaults().Color0)
		out = append(out, c)
	}
	return out
}
