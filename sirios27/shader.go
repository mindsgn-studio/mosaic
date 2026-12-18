package sirios27

import "github.com/egoist/mygo/ui/shader"

// siriShader is the full Siri iOS 27 wave: up to eight glowing strands whose
// colours come from the rainbow spectrum or three custom colours. It is
// written in MyGo's shader language (Go syntax, forked from Ebitengine's
// Kage) and runs on the GPU.
var siriShader = shader.MustCompile(`package main

var Time float
var Level float
var Amplitude float
var Thickness float
var HueShift float
var Exposure float
var StrandCount float
var UsePalette float
var Color0 vec3
var Color1 vec3
var Color2 vec3

func spectrum(t float) vec3 {
	return vec3(
		0.5+0.5*cos(6.283185307179586*(t+0.00)),
		0.5+0.5*cos(6.283185307179586*(t+0.33)),
		0.5+0.5*cos(6.283185307179586*(t+0.67)),
	)
}

func tint(t float) vec3 {
	if UsePalette > 0.5 {
		f := fract(t)
		s := f * 2.0
		if s < 1.0 {
			return mix(Color0, Color1, s)
		}
		return mix(Color1, Color2, s-1.0)
	}
	return spectrum(t)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := (pos - rs*0.5) / rs.y

	e := 0.06 + Level*0.94
	env := pow(max(cos(uv.x*3.141592653589793*1.3), 0.0), 2.9)

	col := vec3(0.0, 0.0, 0.0)
	count := max(1.0, StrandCount)

	for i := 0; i < 8; i++ {
		fi := float(i)
		// A fractional StrandCount fades the next strand in instead of popping.
		weight := clamp(count-fi, 0.0, 1.0)
		ph := fi * 1.7
		freq := 2.0 + fi*0.35
		spd := 1.4 + fi*1.2
		w := sin(uv.x*freq+Time*spd+ph)*0.60 + sin(uv.x*freq*1.1-Time*spd*0.7+ph*1.7)*0.40
		amp := (0.1 + 0.02*e) * env * Amplitude
		y := w * amp
		d := abs(uv.y - y)
		thick := (0.001 + 0.05*e) * (0.35 + env) * Thickness
		g := thick / (d + thick*0.45)
		g = g * g
		h := fi/count + uv.x*0.30 + Time*0.04 + HueShift
		col = col + tint(h)*g*env*weight
	}

	col = col * (0.45 + 0.7*e)
	col = vec3(
		1.0-exp(-col.x*Exposure),
		1.0-exp(-col.y*Exposure),
		1.0-exp(-col.z*Exposure),
	)
	a := clamp(max(col.x, max(col.y, col.z)), 0.0, 1.0)
	return vec4(col*a, a)
}
`)

// fallbackShader is a still, cheap wave for CPU renderers: two fixed strands,
// no loop, no time. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var Level float
var Amplitude float
var Thickness float
var UsePalette float
var Color0 vec3
var Color1 vec3

func spectrum(t float) vec3 {
	return vec3(
		0.5+0.5*cos(6.283185307179586*(t+0.00)),
		0.5+0.5*cos(6.283185307179586*(t+0.33)),
		0.5+0.5*cos(6.283185307179586*(t+0.67)),
	)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := (pos - rs*0.5) / rs.y
	e := 0.06 + Level*0.94
	env := pow(max(cos(uv.x*3.141592653589793*1.3), 0.0), 2.9)
	thick := (0.001 + 0.05*e) * (0.35 + env) * Thickness

	y0 := sin(uv.x*2.0)*0.60*env*Amplitude*(0.1+0.02*e)
	y1 := sin(uv.x*2.35+1.7)*0.40*env*Amplitude*(0.1+0.02*e)
	g0 := thick / (abs(uv.y-y0) + thick*0.45)
	g1 := thick / (abs(uv.y-y1) + thick*0.45)
	c0 := spectrum(uv.x*0.30)
	c1 := spectrum(0.5 + uv.x*0.30)
	if UsePalette > 0.5 {
		c0 = Color0
		c1 = Color1
	}
	col := (c0*g0*g0 + c1*g1*g1) * env * (0.45 + 0.7*e)
	col = vec3(
		1.0-exp(-col.x*1.45),
		1.0-exp(-col.y*1.45),
		1.0-exp(-col.z*1.45),
	)
	a := clamp(max(col.x, max(col.y, col.z)), 0.0, 1.0)
	return vec4(col*a, a)
}
`)
