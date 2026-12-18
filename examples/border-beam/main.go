// Command border-beam shows Border Beam with a control for its props.
//
//	go run ./examples/border-beam
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/borderbeam"
)

func demo() {
	width := ui.NewSignal(360.0)
	height := ui.NewSignal(190.0)
	radius := ui.NewSignal(16.0)
	borderWidth := ui.NewSignal(1.5)
	glow := ui.NewSignal(18.0)
	duration := ui.NewSignal(5.0)
	beamLength := ui.NewSignal(0.36)
	intensity := ui.NewSignal(1.0)
	ambient := ui.NewSignal(0.12)
	label := ui.NewSignal("Border Beam")
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)
	color0 := ui.NewSignal("#ff3c78")
	color1 := ui.NewSignal("#ff9a3c")
	color2 := ui.NewSignal("#7cf25a")
	color3 := ui.NewSignal("#28c8ff")
	color4 := ui.NewSignal("#7a5cff")
	color5 := ui.NewSignal("#ff3c78")

	palette := func(name string, colors [6]string) {
		ui.Button(name).OnClick(func() {
			color0.Set(colors[0])
			color1.Set(colors[1])
			color2.Set(colors[2])
			color3.Set(colors[3])
			color4.Set(colors[4])
			color5.Set(colors[5])
		})
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(520), s.Height(280),
			s.Radius(20),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			borderbeam.BorderBeamFunc(func() borderbeam.Props {
				p := borderbeam.DefaultProps()
				p.Width = float32(width.Peek())
				p.Height = float32(height.Peek())
				p.Radius = float32(radius.Peek())
				p.BorderWidth = borderWidth.Peek()
				p.Glow = glow.Peek()
				p.Duration = duration.Peek()
				p.BeamLength = beamLength.Peek()
				p.Color0 = color0.Peek()
				p.Color1 = color1.Peek()
				p.Color2 = color2.Peek()
				p.Color3 = color3.Peek()
				p.Color4 = color4.Peek()
				p.Color5 = color5.Peek()
				p.Intensity = intensity.Peek()
				p.Ambient = ambient.Peek()
				p.Label = label.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			palette("Default", [6]string{"#ff3c78", "#ff9a3c", "#7cf25a", "#28c8ff", "#7a5cff", "#ff3c78"})
			palette("Sunset", [6]string{"#ff7a18", "#ff3d77", "#ffb005", "#ffe29a", "#7a2cff", "#ff7a18"})
			palette("Ocean", [6]string{"#00c2ff", "#0358f7", "#7b61ff", "#b8f2ff", "#0a7f6b", "#00c2ff"})
			palette("Mono", [6]string{"#ffffff", "#bdbdbd", "#8a8a8a", "#e8e8e8", "#5c5c5c", "#ffffff"})
		})

		ui.Column().Style(s.Width(420), s.Gap(5), s.Align(s.Stretch)).Children(func() {
			ui.Text("Label")
			ui.TextInput(label).Label("Label")
			ui.Textf("Duration %.1f s", duration)
			ui.Slider(duration, 0.5, 12).Label("Duration")
			ui.Textf("Beam length %.2f", beamLength)
			ui.Slider(beamLength, 0.05, 1).Label("Beam length")
			ui.Textf("Border width %.1f", borderWidth)
			ui.Slider(borderWidth, 0.5, 8).Label("Border width")
			ui.Textf("Glow %.0f", glow)
			ui.Slider(glow, 0, 48).Label("Glow")
			ui.Textf("Intensity %.2f", intensity)
			ui.Slider(intensity, 0, 3).Label("Intensity")
			ui.Textf("Ambient %.2f", ambient)
			ui.Slider(ambient, 0, 1).Label("Ambient")
			ui.Textf("Radius %.0f", radius)
			ui.Slider(radius, 0, 60).Label("Radius")
			ui.Textf("Width %.0f", width)
			ui.Slider(width, 200, 460).Label("Width")
			ui.Textf("Height %.0f", height)
			ui.Slider(height, 100, 240).Label("Height")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Border Beam",
			Width:   760,
			Height:  940,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
