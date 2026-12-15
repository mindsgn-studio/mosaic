# Unstable Orb

A reusable **MyGo native UI** component: a soft, drifting orb of three
hue-shiftable colours, its surface distorted by 3D simplex noise. It is a port
of [reacticx's Unstable Orb](https://www.reacticx.com/components/unstable_orb)
(React Native + Skia) to Go, drawn by MyGo's GPU shader pipeline.

No webview, no cgo, no JavaScript.

## Run the demo

Requires Go 1.27.3+ and a machine with a GPU (macOS, Windows or Linux).

```sh
go mod tidy
go run ./examples/unstable-orb
```

The window shows the orb above a control for each prop: colour presets,
colour shift, intensity, speed and pause.

## Use it

```go
import "github.com/mindsgn-studio/mosaic/unstable"

p := unstable.DefaultProps() // the zero Props is not the default look
p.Width = 360
p.Height = 240
p.Intensity = 0.6
p.ColorShift = 10
p.Color1 = "#ed5d1f"
p.Color2 = "#FFD84D"
p.Color3 = "#9c4f03"
unstable.Orb(p)
```

For props that change while the app runs, use `OrbFunc`. It runs for every
frame the orb draws, so read `ui.Signal`s with `Peek`:

```go
intensity := ui.NewSignal(0.6)
paused := ui.NewSignal(false)

unstable.OrbFunc(func() unstable.Props {
	p := unstable.DefaultProps()
	p.Width = 360 // read once, as the orb is built
	p.Height = 240
	p.Intensity = intensity.Peek()
	p.Paused = paused.Peek()
	return p
})
```

## Props

| Prop | Type | Default | Range | Meaning |
| --- | --- | --- | --- | --- |
| `Width` | `float32` | `200` | 1 to 4096 | Orb width in DIPs. Read once, at build time. |
| `Height` | `float32` | `200` | 1 to 4096 | Orb height in DIPs. Read once, at build time. |
| `ColorShift` | `float64` | `0` | -360 to 360 | Hue rotation of the three colours, in degrees. |
| `Intensity` | `float64` | `0.2` | 0 to 3 | Distortion of the orb's surface (reacticx's intensity). |
| `Background` | `string` | `"#000000"` | hex | Background colour. Black leaves the corners transparent. |
| `Color1` | `string` | `"#9C43FE"` | hex | First orb colour (reacticx's `colors[0]`). |
| `Color2` | `string` | `"#4CC2E9"` | hex | Second orb colour (`colors[1]`). |
| `Color3` | `string` | `"#101499"` | hex | Third orb colour (`colors[2]`). |
| `Speed` | `float64` | `1` | 0 to 10 | Animation speed. Changing it never makes the orb jump. |
| `Paused` | `bool` | `false` | | Freezes the animation. |

Out-of-range values are clamped by `Normalize`; a malformed colour falls back
to its default.

## Notes

- **GPU**: the orb is one fragment shader. 3D simplex noise shapes the sphere,
  two moving lights give it depth, and a YIQ hue rotation tints the colours.
- **CPU renderers**: where MyGo draws on the CPU (a VM without a GPU,
  `ui.Tester`), shaders run interpreted and slowly, so the orb draws a still,
  cheap sphere once instead, with no animation.
- **Intensity**: reacticx eases it over 400 ms with reanimated; this port
  applies it immediately, so a slider follows your finger exactly.
- **No time jumps**: the animation clock counts a stalled frame for at most
  100 ms.

## Test

```sh
go test ./unstable/...
```

## Layout

```
unstable/
  unstable.go              the component: Orb / OrbFunc
  shader.go                the MyGo shader (full) and the CPU fallback
  unstable_test.go         render tests
  unstableconf/
    unstableconf.go        props, defaults, clamping, colour parsing
    unstableconf_test.go
examples/unstable-orb/
  main.go                  the runnable demo
```

Ported from [reacticx](https://github.com/rit3zh/reacticx) (Unstable Orb),
reimplemented for MyGo. The original's source was read for its props, maths and
look; this is not a line-by-line copy.
