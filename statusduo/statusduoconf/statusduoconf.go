// Package statusduoconf holds the pure-Go timeline and poses of Circular
// Status Bar iPhone Duo: props, defaults, clamping and the pose maths for the
// signal bars, Wi-Fi glyph, battery and orbiting arc. It does not import
// MyGo, so `go test` runs it anywhere.
package statusduoconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Timeline constants from reacticx's conf.ts.
const (
	TimelineLength = 3.2
	ViewBoxX       = 340.0
	ViewBoxY       = 169.5
	ViewBoxW       = 600.0
	ViewBoxH       = 380.0
	RingX          = 640.0
	RingY          = 359.5
	RingRadius     = 109.0
	LineWidth      = 16.0
	SwapAt         = 1.38
	SignalCount    = 4
	SignalWidth    = 23.5
	SignalFirstX   = 376.0
	SignalGap      = 38.5
	SignalBaseY    = 410.0
	WifiStartX     = 623.0
	WifiStartY     = 360.0
	WifiEndScale   = 0.81
	WifiArcWidth   = 18.0
	BatteryHeight  = 92.0
	BatteryRadius  = 34.0
	BatteryStartW  = 178.0
	BatteryStartX  = 832.5
	BatteryEndW    = 16.0
	BatteryEndX    = RingX + RingRadius
	BatteryCapW    = 12.0
	BatteryCapH    = 28.0
	BatteryCapGap  = 3.5
	ArcStartLength = BatteryHeight - LineWidth
	ArcEndLength   = 464.0
)

var signalHeights = [SignalCount]float64{44, 59, 76, 93}

// Props mirrors the props of reacticx's CircularStatusBarIphoneDuo, plus
// Paused for the port.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Size               float32 // width in DIPs; height is 380/600 of it, 80 to 1200
	Color              string  // glyph colour, "#rgb" or "#rrggbb"
	Speed              float64 // timeline speed multiplier, 0 to 10
	Loop               bool    // repeats the timeline
	LoopDelay          float64 // hold at the end of the timeline in milliseconds, 0 to 10000
	AutoPlay           bool    // runs the timeline; false holds the start pose
	Reverse            bool    // with Loop, alternates forward and back
	AccessibilityLabel string  // spoken description of the glyph
	Paused             bool    // freezes the timeline
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Size:               320,
		Color:              "#FFFFFF",
		Speed:              1,
		Loop:               true,
		LoopDelay:          533,
		AutoPlay:           true,
		AccessibilityLabel: "Cellular signal and battery morph into a ring around Wi-Fi",
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Size > 0) {
		p.Size = d.Size
	}
	if p.Size < 80 {
		p.Size = 80
	}
	if p.Size > 1200 {
		p.Size = 1200
	}
	if _, err := kit.ParseHex(p.Color); err != nil {
		p.Color = d.Color
	}
	if p.AccessibilityLabel == "" {
		p.AccessibilityLabel = d.AccessibilityLabel
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.LoopDelay = kit.Clamp(p.LoopDelay, 0, 10000)
	return p
}

// HeightFor is the component height for a width.
func HeightFor(size float64) float64 { return size * ViewBoxH / ViewBoxW }

// Progress is the timeline position from 0 to 1 at clock seconds, given the
// port's loop, hold and reverse settings.
func Progress(clock float64, pr Props) float64 {
	if !pr.AutoPlay {
		return 0
	}
	if clock < 0 {
		clock = 0
	}
	hold := pr.LoopDelay / 1000
	if !pr.Loop {
		return kit.Clamp(clock/TimelineLength, 0, 1)
	}
	if !pr.Reverse {
		cycle := TimelineLength + hold
		t := math.Mod(clock, cycle)
		return kit.Clamp(t/TimelineLength, 0, 1)
	}
	cycle := 2 * (TimelineLength + hold)
	t := math.Mod(clock, cycle)
	switch {
	case t < TimelineLength:
		return t / TimelineLength
	case t < TimelineLength+hold:
		return 1
	case t < 2*TimelineLength+hold:
		return 1 - (t-TimelineLength-hold)/TimelineLength
	default:
		return 0
	}
}

// SignalPose is one cellular bar's position and height at timeline seconds.
type SignalPose struct {
	CX, CY, Height float64
}

// WifiPose is the Wi-Fi glyph's position and scale.
type WifiPose struct {
	CX, CY, Scale float64
}

// BatteryPose is the battery body's rectangle and cap.
type BatteryPose struct {
	CX, CY, Width, Height, CapX, CapScale float64
}

// ArcPose is the orbiting arc's centre, angle, curvature and length.
type ArcPose struct {
	CX, CY, Angle, Curvature, Length float64
}

// Cubic is one cubic Bezier curve of the arc.
type Cubic struct {
	X0, Y0, C1X, C1Y, C2X, C2Y, X1, Y1 float64
}

func phase(time, start, end float64) float64 {
	return math.Min(1, math.Max(0, (time-start)/(end-start)))
}

func smoother(t float64) float64 {
	return t * t * t * (t*(t*6-15) + 10)
}

func bump(t float64) float64 {
	rise := t * (1 - t)
	return 64 * rise * rise * rise
}

func warp(t float64) float64 {
	const onset = 0.16
	var eased float64
	if t < onset {
		eased = (t * t) / (2 * onset)
	} else {
		eased = t - onset/2
	}
	return eased / (1 - onset/2)
}

func springResponse(t, damping float64) float64 {
	const decay = 6.5
	natural := decay / damping
	damped := natural * math.Sqrt(1-damping*damping)
	return 1 - math.Exp(-decay*t)*(math.Cos(damped*t)+(decay/damped)*math.Sin(damped*t))
}

func spring(time, start, end, damping float64) float64 {
	linear := phase(time, start, end)
	if linear <= 0 {
		return 0
	}
	if linear >= 1 {
		return 1
	}
	amount := warp(linear)
	return springResponse(amount, damping) + (1-springResponse(1, damping))*smoother(amount)
}

func cubic(a, b, c, d, t float64) float64 {
	u := 1 - t
	return u*u*u*a + 3*u*u*t*b + 3*u*t*t*c + t*t*t*d
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// SignalPoseAt is signal bar index's pose at timeline seconds.
func SignalPoseAt(index int, time float64) SignalPose {
	rank := float64(SignalCount - 1 - index)
	collapse := spring(time, 0.9+rank*0.065, 1.42+rank*0.035, 0.66)
	height := lerp(signalHeights[index], SignalWidth, collapse)
	fromX := SignalFirstX + float64(index)*SignalGap
	fromY := SignalBaseY - height/2
	slot := (120 - float64(index)*20) * math.Pi / 180
	toX := RingX + RingRadius*math.Cos(slot)
	toY := RingY + RingRadius*math.Sin(slot)
	takeoff := 1.84 + rank*0.055
	travel := spring(time, takeoff, takeoff+1.1, 0.78)
	return SignalPose{
		CX:     cubic(fromX, fromX, toX+12, toX, travel),
		CY:     cubic(fromY, 556, 566, toY, travel),
		Height: height,
	}
}

// WifiPoseAt is the Wi-Fi glyph's pose at timeline seconds.
func WifiPoseAt(time float64) WifiPose {
	settle := spring(time, 1.4, 2.3, 0.74)
	return WifiPose{
		CX:    lerp(WifiStartX, RingX, settle),
		CY:    WifiStartY,
		Scale: lerp(1, WifiEndScale, settle),
	}
}

// BatteryPoseAt is the battery's pose at timeline seconds.
func BatteryPoseAt(time float64) BatteryPose {
	squeeze := spring(time, 0.8, 1.38, 0.72)
	cx := lerp(BatteryStartX, BatteryEndX, squeeze)
	width := lerp(BatteryStartW, BatteryEndW, squeeze)
	height := BatteryHeight + math.Max(0, BatteryEndW-width)*0.6
	return BatteryPose{
		CX:       cx,
		CY:       RingY,
		Width:    width,
		Height:   height,
		CapX:     cx + width/2 + BatteryCapGap,
		CapScale: 1 - smoother(phase(time, 0.62, 0.95)),
	}
}

func orbitAngle(time float64) float64 {
	return 35*bump(phase(time, 1.38, 1.7)) + (-450)*spring(time, 1.4, 3.15, 0.78)
}

func softAbs(v, softness float64) float64 {
	return math.Sqrt(v*v+softness*softness) - softness
}

// ArcPoseAt is the orbiting arc's pose at timeline seconds.
func ArcPoseAt(time float64) ArcPose {
	angle := orbitAngle(time)
	const step = 1.0 / 500
	velocity := (orbitAngle(time+step) - orbitAngle(time-step)) / (2 * step)
	fling := 48 * math.Tanh((2e-5*velocity*velocity)/48)
	radius := RingRadius + fling
	radians := angle * math.Pi / 180
	return ArcPose{
		CX:        RingX + radius*math.Cos(radians),
		CY:        RingY + radius*math.Sin(radians),
		Angle:     angle + 0.012*velocity,
		Curvature: spring(time, 1.38, 1.8, 0.85) / radius,
		Length: lerp(ArcStartLength, ArcEndLength, spring(time, 1.8, 3.1, 0.72)) +
			0.02*softAbs(velocity, 60),
	}
}

// TraceArc returns the cubic curves that draw the orbiting arc.
func TraceArc(pose ArcPose) []Cubic {
	theta := pose.Angle * math.Pi / 180
	cos, sin := math.Cos(theta), math.Sin(theta)
	flat := math.Abs(pose.Curvature) < 1e-9
	segments := int(math.Max(1, math.Ceil(math.Abs(pose.Curvature*pose.Length)/(math.Pi/2))))
	step := pose.Length / float64(segments)
	var handle float64
	if flat {
		handle = step / 3
	} else {
		handle = ((4.0 / 3.0) * math.Tan(pose.Curvature*step/4)) / pose.Curvature
	}
	point := func(s float64) (float64, float64) {
		half := math.Sin(pose.Curvature * s / 2)
		x := 0.0
		if !flat {
			x = (-2 * half * half) / pose.Curvature
		}
		y := s
		if !flat {
			y = math.Sin(pose.Curvature*s) / pose.Curvature
		}
		return pose.CX + x*cos - y*sin, pose.CY + x*sin + y*cos
	}
	tangent := func(s float64) (float64, float64) {
		phi := pose.Curvature * s
		return -math.Sin(phi)*cos - math.Cos(phi)*sin, -math.Sin(phi)*sin + math.Cos(phi)*cos
	}
	curves := make([]Cubic, 0, segments)
	from := -pose.Length / 2
	for i := 0; i < segments; i++ {
		to := from + step
		x0, y0 := point(from)
		x1, y1 := point(to)
		tx0, ty0 := tangent(from)
		tx1, ty1 := tangent(to)
		curves = append(curves, Cubic{
			X0: x0, Y0: y0,
			C1X: x0 + tx0*handle, C1Y: y0 + ty0*handle,
			C2X: x1 - tx1*handle, C2Y: y1 - ty1*handle,
			X1: x1, Y1: y1,
		})
		from = to
	}
	return curves
}
