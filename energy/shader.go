package energy

import "github.com/egoist/mygo/ui/shader"

// orbShader is the Energy Orb: a glowing core whose ripples pulse outward,
// blended between three colours, with reacticx's SkSL ported to MyGo's shader
// language (Go syntax, forked from Ebitengine's Kage). It runs on the GPU.
//
// The original multiplies the clock by Speed inside the shader; here Speed is
// in the clock, so Time already includes it.
var orbShader = shader.MustCompile(`package main

var Time float
var Intensity float
var GlowRadius float
var Color0 vec3
var Color1 vec3
var Color2 vec3

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	// Centred, and scaled by the height, as in the original.
	uv := (pos - rs*0.5) / rs.y
	r := length(uv)

	// Ripples travelling outward, and the glow that fades past GlowRadius.
	wave := sin(r*2-Time)*0.5 + 0.5
	glow := smoothstep(GlowRadius, 0.2, r) * wave * Intensity

	// Two slow mixes between the three colours.
	t1 := sin(Time*0.8+r*6)*0.5 + 0.5
	t2 := sin(Time*0.5+r*3)*0.5 + 0.5

	col := mix(mix(Color0, Color1, t1), Color2, t2) * glow
	col = col + mix(Color0, Color2, 0.5)*smoothstep(0.55, 0.3, r)*0.26

	alpha := smoothstep(0.6, 0.2, r) * glow

	// Premultiplied, as MyGo's shaders return colour (the original returns
	// straight colour).
	return vec4(col*alpha, alpha)
}
`)
