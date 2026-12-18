---
name: use-mosaic
description: Use mosaic's MyGo UI components in an app: find a component, call it, set its props, animate it from signals, and run its demo.
---

# Use mosaic

mosaic is a Go library of native UI components for [MyGo](https://mygo.run), ported from
[reacticx](https://github.com/rit3zh/reacticx). One Go package per component, drawn by MyGo
(no webview, no cgo). This skill is for *using* the library; to add a component, use
`port-component` instead.

## 1. Find a component

`website/src/registry/index.ts` is the single list. Each entry has the slug, the Go package,
the Go function, the props and the reacticx origin:

| Slug | Import | Function | Looks like |
| --- | --- | --- | --- |
| `nebula-orb` | `github.com/mindsgn-studio/mosaic/nebula` | `nebula.Orb` | a sphere of swirling nebula colour |
| `spectral-wave` | `github.com/mindsgn-studio/mosaic/spectral` | `spectral.Wave` | a rounded card of moving spectral colour |
| `metal` | `github.com/mindsgn-studio/mosaic/metal` | `metal.Metal` | a rounded metallic border around content |
| `siri-ios-27` | `github.com/mindsgn-studio/mosaic/sirios27` | `sirios27.SiriIOS27` | glowing strands of colour waving in the dark |
| `apple-intelligence` | `github.com/mindsgn-studio/mosaic/appleintelligence` | `appleintelligence.AppleIntelligence` | a glowing glass panel with a wavy colour border |
| `shockwave` | `github.com/mindsgn-studio/mosaic/shockwave` | `shockwave.Shockwave` | an image transition through a lensing shockwave ring |
| `skia-ripple` | `github.com/mindsgn-studio/mosaic/skiaripple` | `skiaripple.SkiaRipple` | an image that ripples when tapped |
| `wave-scrawler` | `github.com/mindsgn-studio/mosaic/wavescrawler` | `wavescrawler.WaveScrawler` | an image carousel that sweeps through a curling wave |
| `animated-text` | `github.com/mindsgn-studio/mosaic/animatedtext` | `animatedtext.AnimatedText` | text whose characters stagger in and out |
| `circular-text` | `github.com/mindsgn-studio/mosaic/circulartext` | `circulartext.CircularText` | text set around a turning circle |
| `curved-marquee` | `github.com/mindsgn-studio/mosaic/curvedmarquee` | `curvedmarquee.CurvedMarquee` | text scrolling along a curved path |
| `dia-text` | `github.com/mindsgn-studio/mosaic/diatext` | `diatext.DiaText` | text revealed by a sweeping gradient band |
| `animated-chip` | `github.com/mindsgn-studio/mosaic/animatedchip` | `animatedchip.AnimatedChip` | pill chips whose selected chip expands |
| `animated-theme-toggle` | `github.com/mindsgn-studio/mosaic/themedtoggle` | `themedtoggle.ThemeToggle` | a sun that morphs into a crescent moon |
| `aura-lift` | `github.com/mindsgn-studio/mosaic/auralift` | `auralift.AuraLift` | a glass card that lifts with a glowing aura |
| `border-beam` | `github.com/mindsgn-studio/mosaic/borderbeam` | `borderbeam.BorderBeam` | a beam travelling around a rounded border |
| `circular-status-bar-iphone-duo` | `github.com/mindsgn-studio/mosaic/statusduo` | `statusduo.StatusDuo` | status-bar glyphs that morph into a ring |
| `elastic-slider` | `github.com/mindsgn-studio/mosaic/elasticslider` | `elasticslider.ElasticSlider` | a slider that stretches past its ends |
| `flexi-button` | `github.com/mindsgn-studio/mosaic/flexibutton` | `flexibutton.FlexiButton` | a pill that expands from a bell into a label |
| `gooey-switch` | `github.com/mindsgn-studio/mosaic/gooeyswitch` | `gooeyswitch.GooeySwitch` | a switch with a stretching blob and bridge |
| `hamburger` | `github.com/mindsgn-studio/mosaic/hamburger` | `hamburger.Hamburger` | three bars that fold into a cross |

The full, current list is the `components` array in `website/src/registry/index.ts`.

Each package also has a `XFunc` (e.g. `nebula.OrbFunc`) that takes `func() Props` instead of
`Props`. Read the package's doc comment (`go doc ./spectral`) and its `<x>conf` package for
the defaults and ranges: that is the source of truth, and the website entry copies it.

## 2. Call it

Components build into the view being built, like `ui.Text`, and return nothing. Wrap them in
a `ui.Row()`/`ui.Column()` to position them:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/spectral"
)

func view() {
	p := spectral.DefaultProps() // always start here: the zero Props is not the default
	p.Width = 320
	p.Height = 72
	p.BorderRadius = 24
	spectral.Wave(p)
}

// ...
// Content: ui.View(view),
```

## 3. Set props

- Start from `DefaultProps()`. Values outside a range are clamped by the component's
  `Normalize`; a bad colour falls back to the default.
- Colours are hex strings (`"#rgb"` or `"#rrggbb"`). An empty colour means "derive it" or
  "unset" (the prop's doc comment says which).
- Size props (`Size`, `Width`, `Height`) are **read once**, when the component is built,
  because they set the layout. Every other prop is live.
- Anything that animates has `Paused`, and most have `Speed`. `Paused` freezes the phase but
  keeps the frame loop running, so resuming shows at once.

## 4. Follow signals

For props that change while the app runs, use `XFunc` and read signals with `Peek`:

```go
speed := ui.NewSignal(1.0)
paused := ui.NewSignal(false)

spectral.WaveFunc(func() spectral.Props {
	p := spectral.DefaultProps()
	p.Width = 320 // read once, as the wave is built
	p.Speed = speed.Peek()
	p.Paused = paused.Peek()
	return p
})

ui.Slider(speed, 0, 4).Label("Speed")
```

## 5. Run and check

```sh
go run ./examples/<slug>     # a window with the component and a control per prop
go test ./...                # the pure-Go cores (conf packages), no window
make check                   # everything CI runs, including the website and e2e
```

## Pitfalls

- **Shaders are GPU-only.** On a CPU renderer (a VM without a GPU, `ui.Tester`) components
  draw a cheap still fallback instead of the full effect. Do not judge the look from a
  headless render.
- **DIPs, not pixels.** Sizes are in device-independent pixels; MyGo scales them.
- **No style prop.** MyGo styles an element; wrap the component in a container and style
  that.
- **Reduced motion.** Animated website previews stop when the visitor prefers reduced
  motion; on the desktop the app decides.
