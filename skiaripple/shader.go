package skiaripple

import "github.com/egoist/mygo/ui/shader"

// rippleShader displaces the image along the direction of a tap by a decaying
// sine wave that spreads out from the tap point. It is written in MyGo's
// shader language (Go syntax, forked from Ebitengine's Kage) and runs on the
// GPU.
var rippleShader = shader.MustCompile(`package main

var Time float
var Origin vec2
var Amplitude float
var Frequency float
var Decay float
var Speed float

func sample(pos vec2, rs vec2) vec4 {
	isz := image0Size()
	fit := max(rs.x/isz.x, rs.y/isz.y)
	src := isz * fit
	off := (src - rs) * 0.5
	return image0Sample((pos+off)/fit)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	dist := distance(pos, Origin)
	delay := dist / max(Speed, 0.001)
	t := max(0.0, Time-delay)

	ripple := Amplitude * sin(Frequency*t) * exp(-Decay*t)
	n := vec2(0.0, 0.0)
	if dist > 0.001 {
		n = (pos - Origin) / dist
	}
	newPos := pos + ripple*n
	c := sample(newPos, rs)
	brightness := 0.3 * (ripple / max(Amplitude, 0.001)) * c.w
	a := c.w
	r := clamp(c.x+brightness, 0.0, a)
	g := clamp(c.y+brightness, 0.0, a)
	b := clamp(c.z+brightness, 0.0, a)
	return vec4(r, g, b, a)
}
`)
