// Command aura-lift shows Aura Lift with a control for its props.
//
//	go run ./examples/aura-lift
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/auralift"
)

func demo() {
	width := ui.NewSignal(300.0)
	height := ui.NewSignal(168.0)
	radius := ui.NewSignal(24.0)
	duration := ui.NewSignal(2000.0)
	label := ui.NewSignal("Aura Lift")
	tint := ui.NewSignal("#8fd6ff")
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)
	lifts := ui.NewSignal(0.0)

	swatch := func(name, hex string) {
		ui.Button(name).OnClick(func() { tint.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(420), s.Height(260),
			s.Radius(20),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			auralift.AuraLiftFunc(func() auralift.Props {
				p := auralift.DefaultProps()
				p.Width = float32(width.Peek())
				p.Height = float32(height.Peek())
				p.Radius = float32(radius.Peek())
				p.Duration = duration.Peek()
				p.Label = label.Peek()
				p.TintColor = tint.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			}, auralift.Options{OnLift: func() { lifts.Update(func(v float64) float64 { return v + 1 }) }})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch("Cool", "#8fd6ff")
			swatch("Rose", "#ff9fb8")
			swatch("Lemon", "#ffe9a8")
			swatch("Mint", "#9df5c8")
		})

		ui.Column().Style(s.Width(360), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Label")
			ui.TextInput(label).Label("Label")
			ui.Textf("Width %.0f", width)
			ui.Slider(width, 160, 360).Label("Width")
			ui.Textf("Height %.0f", height)
			ui.Slider(height, 96, 200).Label("Height")
			ui.Textf("Radius %.0f", radius)
			ui.Slider(radius, 0, 80).Label("Radius")
			ui.Textf("Duration %.0f ms", duration)
			ui.Slider(duration, 400, 5000).Label("Duration")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(paused, "Paused")
			ui.Textf("Lifts %.0f", lifts)
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Aura Lift",
			Width:   680,
			Height:  820,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
