// Command metal shows the Metal border with a control for its props.
//
//	go run ./examples/metal
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/metal"
)

func demo() {
	speed := ui.NewSignal(1.0)
	width := ui.NewSignal(5.0)
	glow := ui.NewSignal(0.35)
	sheen := ui.NewSignal(0.35)
	bevel := ui.NewSignal(0.6)
	bands := ui.NewSignal(3.0)
	sharpness := ui.NewSignal(2.2)
	paused := ui.NewSignal(false)
	colors := ui.NewSignal([6]string{"#28304a", "#9fe8ff", "#ffffff", "#ffc2d8", "#8f7bd6", "#2b2740"})

	palette := func(label string, list [6]string) {
		ui.Button(label).OnClick(func() { colors.Set(list) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		metal.MetalFunc(func() metal.Props {
			p := metal.DefaultProps()
			p.Width, p.Height = 140, 140
			p.BorderRadius = 70
			p.BorderWidth = width.Peek()
			p.Glow = glow.Peek()
			p.Sheen = sheen.Peek()
			p.Bevel = bevel.Peek()
			p.Bands = bands.Peek()
			p.Sharpness = sharpness.Peek()
			p.Speed = speed.Peek()
			p.Paused = paused.Peek()
			c := colors.Peek()
			p.Color0, p.Color1, p.Color2, p.Color3, p.Color4, p.Color5 = c[0], c[1], c[2], c[3], c[4], c[5]
			return p
		}, func() {
			ui.Box().Style(
				s.Width(132), s.Height(132), s.Radius(66),
				s.Background(s.Hex("#101018")),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Text("♥").Style(s.FontSize(44), s.TextColor(s.Hex("#ffffff")))
			})
		})

		ui.Row().Style(s.Gap(6)).Children(func() {
			palette("Chromatic", [6]string{"#28304a", "#9fe8ff", "#ffffff", "#ffc2d8", "#8f7bd6", "#2b2740"})
			palette("Silver", [6]string{"#3c4148", "#c2cad2", "#ffffff", "#8d959e", "#eef2f6", "#454b52"})
			palette("Gold", [6]string{"#4a3410", "#c79b45", "#fff6d0", "#e0b25c", "#fffbe8", "#553d16"})
			palette("Copper", [6]string{"#3d1f12", "#b96a45", "#ffd9c0", "#8e4529", "#ffe6d6", "#42231a"})
			palette("Oil", [6]string{"#1a1140", "#00e5ff", "#f3e9ff", "#ff2fd0", "#7b3bff", "#1d1235"})
		})

		ui.Column().Style(s.Width(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Border width %.1f", width)
			ui.Slider(width, 1, 16).Label("Border width")
			ui.Textf("Glow %.2f", glow)
			ui.Slider(glow, 0, 2).Label("Glow")
			ui.Textf("Sheen %.2f", sheen)
			ui.Slider(sheen, 0, 2).Label("Sheen")
			ui.Textf("Bevel %.2f", bevel)
			ui.Slider(bevel, 0, 1).Label("Bevel")
			ui.Textf("Bands %.1f", bands)
			ui.Slider(bands, 0.5, 8).Label("Bands")
			ui.Textf("Sharpness %.1f", sharpness)
			ui.Slider(sharpness, 0.5, 6).Label("Sharpness")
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
			Title:   "Metal",
			Width:   760,
			Height:  820,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
