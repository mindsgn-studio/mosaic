// Command animated-chip shows Animated Chip with a control for its props.
//
//	go run ./examples/animated-chip
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/animatedchip"
)

func demo() {
	label0 := ui.NewSignal("Home")
	label1 := ui.NewSignal("Search")
	label2 := ui.NewSignal("Profile")
	label3 := ui.NewSignal("")
	selected := ui.NewSignal(0.0)
	gap := ui.NewSignal(8.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)
	activeColor := ui.NewSignal("#2563eb")
	inactiveColor := ui.NewSignal("#1a1a1a")
	labelColor := ui.NewSignal("#ffffff")

	swatch := func(sig *ui.Signal[string], label, hex string) {
		ui.Button(label).OnClick(func() { sig.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(520), s.Height(110),
			s.Radius(16), s.Padding(16),
			s.Background(s.RGBA(17, 17, 19, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			animatedchip.AnimatedChipFunc(func() animatedchip.Props {
				p := animatedchip.DefaultProps()
				p.Label0 = label0.Peek()
				p.Label1 = label1.Peek()
				p.Label2 = label2.Peek()
				p.Label3 = label3.Peek()
				p.Selected = selected.Peek()
				p.Gap = gap.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				p.ActiveColor = activeColor.Peek()
				p.InactiveColor = inactiveColor.Peek()
				p.LabelColor = labelColor.Peek()
				return p
			}, animatedchip.Options{OnSelect: func(i int) { selected.Set(float64(i)) }})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch(activeColor, "Active blue", "#2563eb")
			swatch(activeColor, "Active rose", "#e11d48")
			swatch(activeColor, "Active white", "#ffffff")
			swatch(labelColor, "Label ink", "#111111")
			swatch(labelColor, "Label paper", "#f6f3ec")
		})
		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch(inactiveColor, "Inactive charcoal", "#1a1a1a")
			swatch(inactiveColor, "Inactive slate", "#334155")
		})

		ui.Column().Style(s.Width(360), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Label 1")
			ui.TextInput(label0).Label("Label 1")
			ui.Text("Label 2")
			ui.TextInput(label1).Label("Label 2")
			ui.Text("Label 3")
			ui.TextInput(label2).Label("Label 3")
			ui.Text("Label 4")
			ui.TextInput(label3).Label("Label 4")
			ui.Textf("Selected %.0f", selected)
			ui.Slider(selected, 0, 3).Label("Selected")
			ui.Textf("Gap %.0f", gap)
			ui.Slider(gap, 0, 40).Label("Gap")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Animated Chip",
			Width:   680,
			Height:  820,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
