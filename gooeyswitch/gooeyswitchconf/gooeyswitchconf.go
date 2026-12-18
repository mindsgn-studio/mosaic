// Package gooeyswitchconf holds the pure-Go parts of Gooey Switch: its props,
// defaults, clamping, blob geometry and spring step. It does not import MyGo,
// so `go test` runs it anywhere.
package gooeyswitchconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's GooeySwitch. The original groups
// deformation, connector and animation settings in objects; here they are
// flat fields. Gooey is kept for parity but MyGo has no blur filter, so the
// port draws crisp merged shapes.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Active          bool    // starts on
	Size            float32 // switch width in DIPs, 80 to 400; height is 0.6 of it
	InactiveColor   string  // blob colour when off
	ActiveColor     string  // blob colour when on
	TrackColor      string  // side blobs, bridge and outer blob colour
	IconTint        string  // check and cross colour
	ToggleThreshold float64 // progress above which a drag turns the switch on, 0 to 1
	IsDisabled      bool    // ignores clicks and drags and draws at half opacity
	ShowIcons       bool    // draws the check and cross
	Gooey           float64 // blur threshold strength, 0 to 100; kept for parity
	StretchX        float64 // blob width stretch at mid travel, 1 to 2
	SquishY         float64 // blob height squish at mid travel, 0.4 to 1
	SideBlobScale   float64 // side blob radius as a fraction of the main blob, 0.4 to 1.2
	ConnectorShow   bool    // draws the bridge between the side blobs
	ConnectorHeight float64 // bridge height as a fraction of switch height, 0.1 to 0.8
	ConnectorOffset float64 // bridge vertical offset in DIPs, -40 to 40
	Speed           float64 // spring speed multiplier, 0 to 10
	Paused          bool    // freezes the spring animation
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Size:            200,
		InactiveColor:   "#9CA3AF",
		ActiveColor:     "#34D399",
		TrackColor:      "#1F2937",
		IconTint:        "#FFFFFF",
		ToggleThreshold: 0.5,
		ShowIcons:       true,
		Gooey:           35,
		StretchX:        1.18,
		SquishY:         0.88,
		SideBlobScale:   0.82,
		ConnectorShow:   true,
		ConnectorHeight: 0.35,
		Speed:           1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Size > 0) {
		p.Size = d.Size
	}
	p.Size = float32(kit.Clamp(float64(p.Size), 80, 400))
	if _, err := kit.ParseHex(p.InactiveColor); err != nil {
		p.InactiveColor = d.InactiveColor
	}
	if _, err := kit.ParseHex(p.ActiveColor); err != nil {
		p.ActiveColor = d.ActiveColor
	}
	if _, err := kit.ParseHex(p.TrackColor); err != nil {
		p.TrackColor = d.TrackColor
	}
	if _, err := kit.ParseHex(p.IconTint); err != nil {
		p.IconTint = d.IconTint
	}
	p.ToggleThreshold = kit.Clamp(p.ToggleThreshold, 0, 1)
	p.Gooey = kit.Clamp(p.Gooey, 0, 100)
	p.StretchX = kit.Clamp(p.StretchX, 1, 2)
	p.SquishY = kit.Clamp(p.SquishY, 0.4, 1)
	p.SideBlobScale = kit.Clamp(p.SideBlobScale, 0.4, 1.2)
	p.ConnectorHeight = kit.Clamp(p.ConnectorHeight, 0.1, 0.8)
	p.ConnectorOffset = kit.Clamp(p.ConnectorOffset, -40, 40)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Interp maps t across evenly spaced points and returns the matching value.
func Interp(t float64, points, values []float64) float64 {
	if len(points) == 0 || len(points) != len(values) {
		return 0
	}
	if t <= points[0] {
		return values[0]
	}
	for i := 1; i < len(points); i++ {
		if t <= points[i] {
			span := points[i] - points[i-1]
			if span == 0 {
				return values[i]
			}
			f := (t - points[i-1]) / span
			return values[i-1] + (values[i]-values[i-1])*f
		}
	}
	return values[len(values)-1]
}

// MainRadii returns the main blob's horizontal and vertical radii at progress.
func MainRadii(progress float64, p Props) (rx, ry float64) {
	blobR := float64(p.Size) * 0.22
	pts := []float64{0, 0.2, 0.5, 0.8, 1}
	rx = blobR * Interp(progress, pts, []float64{
		1, 1 + (p.StretchX-1)*0.6, p.StretchX, 1 + (p.StretchX-1)*0.6, 1,
	})
	ry = blobR * Interp(progress, pts, []float64{
		1, 1 - (1-p.SquishY)*0.6, p.SquishY, 1 - (1-p.SquishY)*0.6, 1,
	})
	return rx, ry
}

// Bridge returns the connector's left edge, width and height at progress.
func Bridge(progress, mainX float64, p Props) (x, w, h float64) {
	size := float64(p.Size)
	leftX := size * 0.28
	rightX := size * 0.72
	if progress <= 0.5 {
		x = leftX
		w = mainX - leftX
	} else {
		x = mainX
		w = rightX - mainX
	}
	if w < 0 {
		w = 0
	}
	stretch := Interp(progress, []float64{0, 0.25, 0.5, 0.75, 1}, []float64{0.6, 1, 0.8, 1, 0.6})
	h = size * 0.6 * p.ConnectorHeight * stretch
	return x, w, h
}

// IconTransform returns the icon container's horizontal offset from the
// switch centre and its scale at progress.
func IconTransform(progress float64, p Props) (dx, sx, sy float64) {
	size := float64(p.Size)
	dx = Interp(progress, []float64{0, 1}, []float64{-size * 0.22, size * 0.22})
	sx = Interp(progress, []float64{0, 0.2, 0.5, 0.8, 1}, []float64{1, 1.08, 1.12, 1.08, 1})
	sy = Interp(progress, []float64{0, 0.2, 0.5, 0.8, 1}, []float64{1, 0.94, 0.9, 0.94, 1})
	return dx, sx, sy
}

// ActiveIcon returns the check's opacity and scale at progress.
func ActiveIcon(progress float64) (opacity, scale float64) {
	opacity = kit.Clamp((progress-0.6)/0.4, 0, 1)
	scale = Interp(progress, []float64{0.6, 1}, []float64{0.5, 1})
	return opacity, scale
}

// InactiveIcon returns the cross's opacity and scale at progress.
func InactiveIcon(progress float64) (opacity, scale float64) {
	opacity = 1 - kit.Clamp(progress/0.4, 0, 1)
	scale = Interp(progress, []float64{0, 0.4}, []float64{1, 0.5})
	return opacity, scale
}

// SpringStep advances a damped spring one step toward target, with reacticx's
// defaults: damping 15, stiffness 120, mass 0.8. It returns the new position
// and velocity, snapped when settled.
func SpringStep(pos, vel, target, dt, speed float64) (float64, float64) {
	if dt <= 0 || speed <= 0 {
		return pos, vel
	}
	const damping, stiffness, mass = 15.0, 120.0, 0.8
	dt *= speed
	// Substep so a long frame stays stable.
	steps := int(math.Ceil(dt / (1.0 / 120.0)))
	if steps < 1 {
		steps = 1
	}
	h := dt / float64(steps)
	for i := 0; i < steps; i++ {
		a := (-stiffness*(pos-target) - damping*vel) / mass
		vel += a * h
		pos += vel * h
	}
	if math.Abs(pos-target) < 0.001 && math.Abs(vel) < 0.001 {
		return target, 0
	}
	return pos, vel
}
