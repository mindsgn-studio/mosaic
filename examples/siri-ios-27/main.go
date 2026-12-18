// Command siri-ios-27 shows Siri iOS 27 with a control for its props.
//
//	go run ./examples/siri-ios-27
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/sirios27"
)

func demo() {
	speed := ui.NewSignal(1.0)
	level := ui.NewSignal(0.5)
	amplitude := ui.NewSignal(1.0)
	thickness := ui.NewSignal(1.0)
	strands := ui.NewSignal(4.0)
	hueShift := ui.NewSignal(0.0)
	exposure := ui.NewSignal(1.45)
	paused := ui.NewSignal(false)
	colors := ui.NewSignal([3]string{"", "", ""})

	palette := func(label, a, b, c string) {
		ui.Button(label).OnClick(func() { colors.Set([3]string{a, b, c}) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
	).Children(func() {
		ui.Box().Style(
			s.Width(480), s.Height(230), s.Radius(24),
			s.Background(s.Hex("#050509")),
		).Children(func() {
			sirios27.SiriIOS27Func(func() sirios27.Props {
				p := sirios27.DefaultProps()
				p.Width, p.Height = 480, 230
				p.Speed = speed.Peek()
				p.Level = level.Peek()
				p.Amplitude = amplitude.Peek()
				p.Thickness = thickness.Peek()
				p.StrandCount = strands.Peek()
				p.HueShift = hueShift.Peek()
				p.Exposure = exposure.Peek()
				p.Paused = paused.Peek()
				c := colors.Peek()
				p.Color0, p.Color1, p.Color2 = c[0], c[1], c[2]
				return p
			})
		})

		ui.Row().Style(s.Gap(6)).Children(func() {
			palette("Rainbow", "", "", "")
			palette("Ocean", "#00c6ff", "#0072ff", "#00ffa3")
			palette("Sunset", "#ff6a00", "#ee0979", "#ffd200")
			palette("Mint", "#2af598", "#08aeea", "#2af598")
			palette("Violet", "#fa71cd", "#c471f5", "#7873f5")
		})

		ui.Column().Style(s.Width(480), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Level %.2f", level)
			ui.Slider(level, 0, 1).Label("Level")
			ui.Textf("Amplitude %.2f", amplitude)
			ui.Slider(amplitude, 0, 2).Label("Amplitude")
			ui.Textf("Thickness %.2f", thickness)
			ui.Slider(thickness, 0.1, 3).Label("Thickness")
			ui.Textf("Strands %.1f", strands)
			ui.Slider(strands, 1, 8).Label("Strand count")
			ui.Textf("Hue shift %.2f", hueShift)
			ui.Slider(hueShift, -1, 1).Label("Hue shift")
			ui.Textf("Exposure %.2f", exposure)
			ui.Slider(exposure, 0.1, 4).Label("Exposure")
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
			Title:   "Siri iOS 27",
			Width:   760,
			Height:  860,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
