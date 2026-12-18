package wavescrawler

import "github.com/egoist/mygo/ui/shader"

// waveShader sweeps the first image into the second along a wavy displacement
// that curls around the centre, with red, green and blue sampled separately.
// It is written in MyGo's shader language (Go syntax, forked from Ebitengine's
// Kage) and runs on the GPU.
var waveShader = shader.MustCompile(`package main

var Progress float
var Amplitude float
var Waves float
var ColorSeparation float

func sample0(pos vec2, rs vec2) vec4 {
	isz := image0Size()
	fit := max(rs.x/isz.x, rs.y/isz.y)
	src := isz * fit
	off := (src - rs) * 0.5
	return image0Sample((pos+off)/fit)
}

func sample1(pos vec2, rs vec2) vec4 {
	isz := image1Size()
	fit := max(rs.x/isz.x, rs.y/isz.y)
	src := isz * fit
	off := (src - rs) * 0.5
	return image1Sample((pos+off)/fit)
}

func compute(p vec2, prog float, center vec2) float {
	o := p*sin(prog*Amplitude) - center
	l := length(o)
	if l < 0.0001 {
		return 0.0
	}
	dotProduct := clamp(dot(o/l, vec2(1.0, 0.0)), -1.0, 1.0)
	theta := acos(dotProduct) * Waves
	return (exp(cos(theta)) - 2.0*cos(4.0*theta) + pow(sin((2.0*theta-3.14159265358979323846)/24.0), 5.0)) / 10.0
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	inv := 1.0 - Progress
	disp := compute(uv, Progress, vec2(0.5, 0.5))

	toOff := vec2(inv*disp, inv*disp)
	to := sample1((uv+toOff)*rs, rs)

	rOff := vec2(Progress*disp*(1.0-ColorSeparation), Progress*disp*(1.0-ColorSeparation))
	gOff := vec2(Progress*disp, Progress*disp)
	bOff := vec2(Progress*disp*(1.0+ColorSeparation), Progress*disp*(1.0+ColorSeparation))
	fr := sample0((uv+rOff)*rs, rs)
	fg := sample0((uv+gOff)*rs, rs)
	fb := sample0((uv+bOff)*rs, rs)

	r := to.x*Progress + fr.x*inv
	g := to.y*Progress + fg.y*inv
	b := to.z*Progress + fb.z*inv
	return vec4(r, g, b, 1.0)
}
`)
