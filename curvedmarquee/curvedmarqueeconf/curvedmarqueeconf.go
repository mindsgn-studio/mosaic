// Package curvedmarqueeconf holds the pure-Go parts of Curved Marquee: its
// props, defaults, clamping, text spacing, offset wrapping and quadratic
// Bezier path maths. It does not import MyGo, so `go test` runs it anywhere.
package curvedmarqueeconf

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// The SVG viewBox and path constants from reacticx's curved-marquee/const.ts.
const (
	ViewBoxWidth  = 1040.0
	ViewBoxHeight = 190.0
	PathStartX    = -100.0
	PathEndX      = 1140.0
	PathControlX  = 500.0
	PathY         = 50.0
)

// Props mirrors the props of reacticx's CurvedMarquee.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Text      string  // the text that scrolls along the curve
	Speed     float64 // scroll speed in path units a second, 0 to 5000
	Curve     float64 // control point offset in path units, -2000 to 2000
	Direction string  // "left" or "right"
	TextColor string  // text colour, "#rgb" or "#rrggbb"
	FontSize  float64 // font size in path units, 8 to 400
	Copies    float64 // how many copies of the text to lay along the path, 1 to 200
	Paused    bool    // freezes the scroll
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Text:      "⟣ REACTICX ⟢ 🤍",
		Speed:     500,
		Curve:     -500,
		Direction: "left",
		TextColor: "#ffffff",
		FontSize:  100,
		Copies:    50,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if p.Text == "" {
		p.Text = d.Text
	}
	p.Speed = kit.Clamp(p.Speed, 0, 5000)
	p.Curve = kit.Clamp(p.Curve, -2000, 2000)
	if p.Direction != "right" {
		p.Direction = "left"
	}
	if _, err := kit.ParseHex(p.TextColor); err != nil {
		p.TextColor = d.TextColor
	}
	p.FontSize = kit.Clamp(p.FontSize, 8, 400)
	p.Copies = kit.Clamp(p.Copies, 1, 200)
	return p
}

// NormalizeText strips trailing whitespace and appends a non-breaking space,
// as reacticx does so the repeated text has a gap between copies.
func NormalizeText(s string) string {
	return strings.TrimRightFunc(s, unicode.IsSpace) + "\u00A0"
}

// UTF16Len counts JavaScript string length: UTF-16 code units, so an emoji
// counts as two. reacticx uses text.length for its spacing.
func UTF16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// Spacing is reacticx's wrap distance: text.length * 2 * (fontSize * 2).
func Spacing(text string, fontSize float64) float64 {
	return float64(UTF16Len(text)) * 2 * (fontSize * 2)
}

// Copies is how many copies of the text to lay along the path: at least
// Copies, and enough to cover 1800 path units plus two.
func Copies(text string, fontSize, copies float64) int {
	spacing := Spacing(text, fontSize)
	need := 1
	if spacing > 0 {
		need = int(math.Ceil(1800/spacing)) + 2
	}
	n := int(math.Round(copies))
	if n < need {
		n = need
	}
	if n < 1 {
		n = 1
	}
	return n
}

// AdvanceOffset moves the scroll offset by speed*dt and wraps it into
// (-spacing, 0], as reacticx's frame callback does.
func AdvanceOffset(offset, speed, dt, spacing float64, direction string) float64 {
	if spacing <= 0 {
		return 0
	}
	distance := speed * dt
	if direction == "right" {
		offset += distance
	} else {
		offset -= distance
	}
	offset = math.Mod(offset, spacing)
	if offset > 0 {
		offset -= spacing
	}
	return offset
}

// PathPoint is the quadratic Bezier point at t (0 to 1).
func PathPoint(curve, t float64) (x, y float64) {
	mt := 1 - t
	cy := PathY + curve
	x = mt*mt*PathStartX + 2*mt*t*PathControlX + t*t*PathEndX
	y = mt*mt*PathY + 2*mt*t*cy + t*t*PathY
	return x, y
}

type pathSample struct {
	dist, x, y, angle float64
}

// Path is a sampled quadratic Bezier, ready to place glyphs along it.
type Path struct {
	samples []pathSample
	total   float64
}

// NewPath samples the curve at 256 points and records cumulative length.
func NewPath(curve float64) *Path {
	const n = 256
	p := &Path{samples: make([]pathSample, n+1)}
	prevX, prevY := PathPoint(curve, 0)
	p.samples[0] = pathSample{x: prevX, y: prevY, angle: tangentAngle(curve, 0)}
	dist := 0.0
	for i := 1; i <= n; i++ {
		t := float64(i) / n
		x, y := PathPoint(curve, t)
		dist += math.Hypot(x-prevX, y-prevY)
		p.samples[i] = pathSample{dist: dist, x: x, y: y, angle: tangentAngle(curve, t)}
		prevX, prevY = x, y
	}
	p.total = dist
	return p
}

// Length is the path's arc length in viewBox units.
func (p *Path) Length() float64 { return p.total }

// At returns the point and tangent angle (degrees) at distance d along the
// path. Distances outside the path clamp to its ends.
func (p *Path) At(d float64) (x, y, angle float64) {
	if len(p.samples) == 0 {
		return 0, 0, 0
	}
	if d <= 0 {
		s := p.samples[0]
		return s.x, s.y, s.angle
	}
	if d >= p.total {
		s := p.samples[len(p.samples)-1]
		return s.x, s.y, s.angle
	}
	i := sort.Search(len(p.samples), func(i int) bool { return p.samples[i].dist >= d })
	if i <= 0 {
		s := p.samples[0]
		return s.x, s.y, s.angle
	}
	a, b := p.samples[i-1], p.samples[i]
	span := b.dist - a.dist
	if span <= 0 {
		return b.x, b.y, b.angle
	}
	f := (d - a.dist) / span
	return a.x + (b.x-a.x)*f, a.y + (b.y-a.y)*f, a.angle + (b.angle-a.angle)*f
}

func tangentAngle(curve, t float64) float64 {
	cy := PathY + curve
	dx := 2*(1-t)*(PathControlX-PathStartX) + 2*t*(PathEndX-PathControlX)
	dy := 2*(1-t)*(cy-PathY) + 2*t*(PathY-cy)
	return math.Atan2(dy, dx) * 180 / math.Pi
}
