// Command flexi-button shows Flexi Button with a control for its props.
//
//	go run ./examples/flexi-button
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/flexibutton"
)

func demo() {
	collapsedWidth := ui.NewSignal(40.0)
	expandedWidth := ui.NewSignal(120.0)
	text := ui.NewSignal("Clear All")
	background := ui.NewSignal("#3a3f4b")
	expanded := ui.NewSignal(false)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	swatch := func(name, hex string) {
		ui.Button(name).OnClick(func() { background.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(16), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(360), s.Height(150),
			s.Radius(16),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			flexibutton.FlexiButtonFunc(func() flexibutton.Props {
				p := flexibutton.DefaultProps()
				p.CollapsedWidth = float32(collapsedWidth.Peek())
				p.ExpandedWidth = float32(expandedWidth.Peek())
				p.Text = text.Peek()
				p.BackgroundColor = background.Peek()
				p.Expanded = expanded.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			}, flexibutton.Options{OnPress: func(v bool) { expanded.Set(v) }})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch("Slate", "#3a3f4b")
			swatch("Indigo", "#4f46e5")
			swatch("Rose", "#9f1239")
			swatch("Forest", "#166534")
		})

		ui.Column().Style(s.Width(360), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Text("Text")
			ui.TextInput(text).Label("Text")
			ui.Textf("Collapsed width %.0f", collapsedWidth)
			ui.Slider(collapsedWidth, 24, 100).Label("Collapsed width")
			ui.Textf("Expanded width %.0f", expandedWidth)
			ui.Slider(expandedWidth, 80, 300).Label("Expanded width")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Checkbox(expanded, "Expanded")
			ui.Checkbox(paused, "Paused")
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Flexi Button",
			Width:   640,
			Height:  640,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
