// Package waveconf holds the pure-Go parts of the Spectral Wave: its props,
// defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package waveconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's SpectralWave.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 is clamped, not "unset").
type Props struct {
	Width            float32 // wave width in DIPs
	Height           float32 // wave height in DIPs
	BorderRadius     float64 // corner radius in DIPs
	Iterations       float64 // pattern iterations, 0 to 16 (fractions blend smoothly)
	Scale            float64 // zoom of the pattern, 0.1 to 4
	WavelengthOffset float64 // base wavelength in nanometres, 300 to 800
	WavelengthRange  float64 // wavelength spread across the pattern, 0 to 400
	Speed            float64 // animation speed multiplier, 0 to 10
	TimeScale        float64 // time multiplier inside the pattern, 0 to 5
	BorderWidth      float64 // border thickness in DIPs, 0 to 100
	BorderColor      string  // border colour, "#rgb" or "#rrggbb"
	BorderGlow       float64 // strength of the glow inside the border, 0 to 4
	GlowRadius       float64 // width of the glow in DIPs, 0 to 100
	Brightness       float64 // brightness of the wave, 0 to 3
	Color0           string  // first custom colour; all three set replaces the spectrum
	Color1           string  // middle custom colour
	Color2           string  // last custom colour
	Paused           bool    // freezes the animation
}

// Defaults returns the default look: a 300 by 60 DIP pill of spectral waves.
func Defaults() Props {
	return Props{
		Width:            300,
		Height:           60,
		BorderRadius:     100,
		Iterations:       6,
		Scale:            1.2,
		WavelengthOffset: 500,
		WavelengthRange:  80,
		Speed:            1,
		TimeScale:        0.6,
		BorderWidth:      0,
		BorderColor:      "#c0c0c0",
		BorderGlow:       0,
		GlowRadius:       12,
		Brightness:       1,
		Color0:           "",
		Color1:           "",
		Color2:           "",
		Paused:           false,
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
	p.BorderRadius = kit.Clamp(p.BorderRadius, 0, 2048)
	p.Iterations = kit.Clamp(p.Iterations, 0, 16)
	p.Scale = kit.Clamp(p.Scale, 0.1, 4)
	p.WavelengthOffset = kit.Clamp(p.WavelengthOffset, 300, 800)
	p.WavelengthRange = kit.Clamp(p.WavelengthRange, 0, 400)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.TimeScale = kit.Clamp(p.TimeScale, 0, 5)
	p.BorderWidth = kit.Clamp(p.BorderWidth, 0, 100)
	p.BorderGlow = kit.Clamp(p.BorderGlow, 0, 4)
	p.GlowRadius = kit.Clamp(p.GlowRadius, 0, 100)
	p.Brightness = kit.Clamp(p.Brightness, 0, 3)
	if _, err := kit.ParseHex(p.BorderColor); err != nil {
		p.BorderColor = d.BorderColor
	}
	for _, c := range []*string{&p.Color0, &p.Color1, &p.Color2} {
		if *c != "" {
			if _, err := kit.ParseHex(*c); err != nil {
				*c = ""
			}
		}
	}
	return p
}

// Palette resolves the custom colours of already-normalized props. ok is
// false unless all three are set and valid, in which case the wave draws the
// spectral palette instead.
func Palette(p Props) (c0, c1, c2 kit.RGB, ok bool) {
	var e0, e1, e2 error
	c0, e0 = kit.ParseHex(p.Color0)
	c1, e1 = kit.ParseHex(p.Color1)
	c2, e2 = kit.ParseHex(p.Color2)
	return c0, c1, c2, e0 == nil && e1 == nil && e2 == nil
}
