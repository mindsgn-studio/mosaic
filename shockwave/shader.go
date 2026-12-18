package shockwave

import "github.com/egoist/mygo/ui/shader"

// shockwaveShader distorts the first image into the second with a expanding
// ring of lensing that separates the colour channels. It is written in MyGo's
// shader language (Go syntax, forked from Ebitengine's Kage) and runs on the
// GPU.
var shockwaveShader = shader.MustCompile(`package main

var Time float
var Origin vec2
var ShockStrength float
var LensingSpread float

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

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	origin := Origin / rs

	t := clamp(Time, 0.0, 1.0)
	radius := 1.41421356237 * t
	circle := radius - distance(origin, uv)
	factor := ShockStrength * sin(t*3.14159265) * pow(clamp(1.0-abs(circle), 0.0, 1.0), 20.0)

	delta := origin - uv
	dl := length(delta) + 0.000001
	dir := delta / dl

	d0 := LensingSpread * factor * dir * rs
	d1 := (LensingSpread * 1.2) * factor * dir * rs
	d2 := (LensingSpread * 1.5) * factor * dir * rs

	a := vec4(
		sample0(pos+d0, rs).x,
		sample0(pos+d1, rs).y,
		sample0(pos+d2, rs).z,
		1.0,
	)
	b := vec4(
		sample1(pos+d0, rs).x,
		sample1(pos+d1, rs).y,
		sample1(pos+d2, rs).z,
		1.0,
	)

	mixT := clamp(t+circle*5.0, 0.0, 1.0)
	col := mix(a, b, mixT)
	return vec4(col.x, col.y, col.z, 1.0)
}
`)
