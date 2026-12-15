// Command chrome-backdrop shows the Chrome Backdrop with a control for its props.
//
//	go run ./examples/chrome-backdrop
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/chrome"
)

func demo() {
	// The state the controls set; the backdrop reads it for every frame.
	variant := ui.NewSignal(chrome.VariantStudio)
	radius := ui.NewSignal(16.0)
	baseOpacity := ui.NewSignal(1.0)
	intensity := ui.NewSignal(1.0)
	grain := ui.NewSignal(0.012)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	accent := ui.NewSignal("#1A5766")
	base := ui.NewSignal("#080F14")

	preset := func(label, a, b string) {
		ui.Button(label).OnClick(func() { accent.Set(a); base.Set(b) })
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.SpaceEvenly), s.Gap(20),
	).Children(func() {

		chrome.ChromeBackdropFunc(func() chrome.Props {
			p := chrome.DefaultProps()
			p.Width = 440 // read once, as the backdrop is built
			p.Height = 280
			p.BorderRadius = radius.Peek()
			p.Variant = variant.Peek()
			p.BaseOpacity = baseOpacity.Peek()
			p.Intensity = intensity.Peek()
			p.Grain = grain.Peek()
			p.Speed = speed.Peek()
			p.AccentColor = accent.Peek()
			p.BaseColor = base.Peek()
			p.Paused = paused.Peek()
			return p
		}, func() {
			ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text("Chrome Backdrop").Style(s.FontSize(26), s.FontWeight(s.Bold))
				ui.Text("liquid metal, drifting").Style(s.FontSize(13), s.Opacity(0.7))
			})
		})

		ui.Column().Style(s.Width(320), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text("Chrome Backdrop").Style(s.FontSize(22), s.FontWeight(s.Bold))

			ui.Row().Style(s.Gap(6)).Children(func() {
				for _, v := range []struct {
					label string
					value float64
				}{
					{"Solid", chrome.VariantSolid},
					{"Studio", chrome.VariantStudio},
					{"Pool", chrome.VariantPool},
					{"Grid", chrome.VariantGrid},
				} {
					v := v
					ui.Button(v.label).OnClick(func() { variant.Set(v.value) })
				}
			})

			ui.Row().Style(s.Gap(6)).Children(func() {
				preset("Teal", "#1A5766", "#080F14")
				preset("Violet", "#5b2a86", "#0b0614")
				preset("Ember", "#8a3b12", "#140804")
				preset("Rose", "#7a1f3d", "#14040a")
			})

			ui.Textf("Border radius %.0f", radius)
			ui.Slider(radius, 0, 140).Label("Border radius")

			ui.Textf("Base opacity %.2f", baseOpacity)
			ui.Slider(baseOpacity, 0, 1).Label("Base opacity")

			ui.Textf("Intensity %.2f", intensity)
			ui.Slider(intensity, 0, 4).Label("Intensity")

			ui.Textf("Grain %.3f", grain)
			ui.Slider(grain, 0, 0.2).Label("Grain")

			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")

			ui.Button("Pause / resume").OnClick(func() {
				paused.Update(func(v bool) bool { return !v })
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Chrome Backdrop",
			Width:   1000,
			Height:  720,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
