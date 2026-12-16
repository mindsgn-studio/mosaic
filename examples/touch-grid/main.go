// Command touch-grid shows the Touch Grid with a control for its props.
//
//	go run ./examples/touch-grid
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/touchgrid"
)

func demo() {
	spacing := ui.NewSignal(26.0)
	dotSize := ui.NewSignal(4.0)
	radius := ui.NewSignal(130.0)
	opacity := ui.NewSignal(0.18)
	speed := ui.NewSignal(1.0)
	ripples := ui.NewSignal(true)
	paused := ui.NewSignal(false)
	probe := ui.NewSignal(false)
	probeX := ui.NewSignal(190.0)
	probeY := ui.NewSignal(170.0)
	highlight := ui.NewSignal("#ff0000")

	preset := func(label, color string) {
		ui.Button(label).OnClick(func() { highlight.Set(color) })
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(20), s.Gap(20),
	).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Radius(12),
		).Children(func() {
			// Dynamic so toggling the probe rebuilds the grid with it on:
			// a grid at rest asks for no frames to notice the change by.
			ui.Dynamic(func() {
				p := touchgrid.DefaultProps()
				p.Spacing = spacing.Get()
				p.DotSize = dotSize.Get()
				p.Radius = radius.Get()
				p.BaseOpacity = opacity.Get()
				p.Speed = speed.Get()
				p.Ripples = ripples.Get()
				p.Paused = paused.Get()
				p.HighlightColor = highlight.Get()
				if probe.Get() {
					p.Probe = true
					p.ProbeX = probeX.Get()
					p.ProbeY = probeY.Get()
				}
				touchgrid.TouchGrid(p)
			})
		})

		ui.Column().Style(s.Width(280), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text("Touch Grid").Style(s.FontSize(22), s.FontWeight(s.Bold))
			ui.Text("Dots swell and warm under the pointer, spring back on release, and a tap ripples.").
				Style(s.FontSize(13), s.Opacity(0.7))

			ui.Text("Highlight")
			ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
				preset("Red", "#ff0000")
				preset("Sky", "#2e8bff")
				preset("Lilac", "#b57bff")
				preset("Sage", "#2fb48c")
				preset("Butter", "#ffc21a")
				preset("Mono", "#888888")
			})

			ui.Textf("Spacing %.0f", spacing)
			ui.Slider(spacing, 10, 60).Label("Spacing")
			ui.Textf("Dot size %.1f", dotSize)
			ui.Slider(dotSize, 1, 12).Label("Dot size")
			ui.Textf("Radius %.0f", radius)
			ui.Slider(radius, 30, 300).Label("Radius")
			ui.Textf("Base opacity %.2f", opacity)
			ui.Slider(opacity, 0, 0.6).Label("Base opacity")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Checkbox(ripples, "Ripples")
			ui.Checkbox(paused, "Paused")
			ui.Checkbox(probe, "Programmatic probe")
			ui.Show(probe, func() {
				ui.Textf("Probe x %.0f", probeX)
				ui.Slider(probeX, 0, 600).Label("Probe x")
				ui.Textf("Probe y %.0f", probeY)
				ui.Slider(probeY, 0, 500).Label("Probe y")
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Touch Grid",
			Width:   960,
			Height:  640,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
