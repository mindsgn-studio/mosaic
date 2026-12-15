// Command mesh-gradient shows the Mesh Gradient with a control for its props.
//
//	go run ./examples/mesh-gradient
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/mesh"
)

func demo() {
	speed := ui.NewSignal(1.0)
	noise := ui.NewSignal(0.15)
	blur := ui.NewSignal(0.4)
	contrast := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(10),
	).Children(func() {
		mesh.MeshGradientFunc(func() mesh.Props {
			p := mesh.DefaultProps()
			p.Width = 360
			p.Height = 240
			p.Speed = speed.Peek()
			p.Noise = noise.Peek()
			p.Blur = blur.Peek()
			p.Contrast = contrast.Peek()
			p.Paused = paused.Peek()
			return p
		})

		ui.Button("Pause / resume").OnClick(func() {
			paused.Update(func(v bool) bool { return !v })
		})

		ui.Textf("Speed %.2f", speed)
		ui.Slider(speed, 0, 4).Label("Speed").Style(s.Width(360))
		ui.Textf("Noise %.3f", noise)
		ui.Slider(noise, 0, 1).Label("Noise").Style(s.Width(360))
		ui.Textf("Blur %.2f", blur)
		ui.Slider(blur, 0, 1).Label("Blur").Style(s.Width(360))
		ui.Textf("Contrast %.2f", contrast)
		ui.Slider(contrast, 0, 2).Label("Contrast").Style(s.Width(360))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Mesh Gradient",
			Width:   640,
			Height:  720,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
