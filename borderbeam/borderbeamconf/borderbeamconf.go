// Package borderbeamconf holds the pure-Go parts of Border Beam: its props,
// defaults, clamping, palette mixing and rounded-rectangle perimeter. It
// does not import MyGo, so `go test` runs it anywhere.
package borderbeamconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// MaxColors is the number of palette stops, as in reacticx.
const MaxColors = 6

// Props mirrors the props of reacticx's BorderBeam. reacticx wraps children;
// here the component draws its own dark glass card with a Label and the
// beam around it.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width       float32 // card width in DIPs, 80 to 1200
	Height      float32 // card height in DIPs, 48 to 800
	Radius      float32 // corner radius in DIPs, 0 to 200
	BorderWidth float64 // core border width in DIPs, 0.25 to 20
	Glow        float64 // halo reach in DIPs, 0 to 80
	Duration    float64 // one trip around the border in seconds, 0.1 to 60
	BeamLength  float64 // beam arc as a fraction of the perimeter, 0.02 to 1
	Color0      string  // first palette colour
	Color1      string  // second palette colour
	Color2      string  // third palette colour
	Color3      string  // fourth palette colour
	Color4      string  // fifth palette colour
	Color5      string  // sixth palette colour
	Intensity   float64 // beam brightness, 0 to 3
	Ambient     float64 // resting border brightness, 0 to 1
	Label       string  // text in the card
	Speed       float64 // animation speed multiplier, 0 to 10
	Paused      bool    // freezes the beam
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Width:       320,
		Height:      180,
		Radius:      16,
		BorderWidth: 1.5,
		Glow:        18,
		Duration:    5,
		BeamLength:  0.36,
		Color0:      "#ff3c78",
		Color1:      "#ff9a3c",
		Color2:      "#7cf25a",
		Color3:      "#28c8ff",
		Color4:      "#7a5cff",
		Color5:      "#ff3c78",
		Intensity:   1,
		Ambient:     0.12,
		Label:       "Border Beam",
		Speed:       1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Width > 0) {
		p.Width = d.Width
	}
	if p.Width < 80 {
		p.Width = 80
	}
	if p.Width > 1200 {
		p.Width = 1200
	}
	if !(p.Height > 0) {
		p.Height = d.Height
	}
	if p.Height < 48 {
		p.Height = 48
	}
	if p.Height > 800 {
		p.Height = 800
	}
	if p.Radius < 0 {
		p.Radius = 0
	}
	if p.Radius > 200 {
		p.Radius = 200
	}
	if p.Label == "" {
		p.Label = d.Label
	}
	for i, c := range []*string{&p.Color0, &p.Color1, &p.Color2, &p.Color3, &p.Color4, &p.Color5} {
		if _, err := kit.ParseHex(*c); err != nil {
			*c = []string{d.Color0, d.Color1, d.Color2, d.Color3, d.Color4, d.Color5}[i]
		}
	}
	p.BorderWidth = kit.Clamp(p.BorderWidth, 0.25, 20)
	p.Glow = kit.Clamp(p.Glow, 0, 80)
	p.Duration = kit.Clamp(p.Duration, 0.1, 60)
	p.BeamLength = kit.Clamp(p.BeamLength, 0.02, 1)
	p.Intensity = kit.Clamp(p.Intensity, 0, 3)
	p.Ambient = kit.Clamp(p.Ambient, 0, 1)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Fract is x modulo 1, for positive x.
func Fract(x float64) float64 {
	return x - math.Floor(x)
}

// Smoothstep is the GLSL smoothstep between edge0 and edge1.
func Smoothstep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		return 0
	}
	t := kit.Clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

// Window is the beam's angular brightness at angle position a, in 0..1,
// with the sweep at sweep and half-arc arc. It matches the shader's
// squared smoothstep window.
func Window(a, sweep, arc float64) float64 {
	da := math.Abs(Fract(a-sweep+0.5) - 0.5)
	w := 1 - Smoothstep(0, math.Max(arc, 0.001), da)
	return w * w
}

// Arc is the shader's half-arc: half the beam length.
func Arc(beamLength float64) float64 {
	return math.Max(beamLength, 0.02) * 0.5
}

// Palette mixes the palette stops across t from 0 to 1, as the shader does:
// each stop fades in over the span from the previous stop.
func Palette(colors []kit.RGB, t float64) kit.RGB {
	if len(colors) == 0 {
		return kit.RGB{1, 1, 1}
	}
	t = kit.Clamp(t, 0, 1)
	c := colors[0]
	for i := 1; i < len(colors); i++ {
		prev := float64(i-1) / float64(len(colors)-1)
		pos := float64(i) / float64(len(colors)-1)
		c = kit.Mix(c, colors[i], float32(Smoothstep(prev, pos, t)))
	}
	return c
}

// Perimeter returns points going clockwise around a rounded rectangle of
// width w and height h with corner radius r, starting at its left edge and
// closing back on the first point. segments is rounded to a multiple of 4.
func Perimeter(w, h, r float64, segments int) [][2]float64 {
	if segments < 8 {
		segments = 8
	}
	segments = (segments / 4) * 4
	r = kit.Clamp(r, 0, math.Min(w, h)/2)
	perArc := segments / 4
	step := (math.Pi / 2) / float64(perArc)
	type arc struct {
		cx, cy, start float64
	}
	arcs := []arc{
		{r, r, math.Pi},           // top-left: left to top
		{w - r, r, 1.5 * math.Pi}, // top-right: top to right
		{w - r, h - r, 0},         // bottom-right: right to bottom
		{r, h - r, 0.5 * math.Pi}, // bottom-left: bottom to left
	}
	pts := make([][2]float64, 0, segments+1)
	for _, a := range arcs {
		for i := 0; i < perArc; i++ {
			ang := a.start + float64(i)*step
			pts = append(pts, [2]float64{a.cx + r*math.Cos(ang), a.cy + r*math.Sin(ang)})
		}
	}
	pts = append(pts, pts[0])
	return pts
}
