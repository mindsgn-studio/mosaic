// Command gooey-switch shows Gooey Switch with a control for its props.
//
//	go run ./examples/gooey-switch
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/gooeyswitch"
)

func demo() {
	active := ui.NewSignal(false)
	inactiveColor := ui.NewSignal("#9CA3AF")
	activeColor := ui.NewSignal("#34D399")
	trackColor := ui.NewSignal("#1F2937")
	iconTint := ui.NewSignal("#FFFFFF")
	threshold := ui.NewSignal(0.5)
	disabled := ui.NewSignal(false)
	showIcons := ui.NewSignal(true)
	gooey := ui.NewSignal(35.0)
	stretchX := ui.NewSignal(1.18)
	squishY := ui.NewSignal(0.88)
	sideBlobScale := ui.NewSignal(0.82)
	connectorShow := ui.NewSignal(true)
	connectorHeight := ui.NewSignal(0.35)
	connectorOffset := ui.NewSignal(0.0)
	speed := ui.NewSignal(1.0)
	paused := ui.NewSignal(false)

	swatch := func(sig *ui.Signal[string], name, hex string) {
		ui.Button(name).OnClick(func() { sig.Set(hex) })
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(24), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(360), s.Height(170),
			s.Radius(16),
			s.Background(s.RGBA(11, 13, 20, 1)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			gooeyswitch.GooeySwitchFunc(func() gooeyswitch.Props {
				p := gooeyswitch.DefaultProps()
				p.Active = active.Peek()
				p.InactiveColor = inactiveColor.Peek()
				p.ActiveColor = activeColor.Peek()
				p.TrackColor = trackColor.Peek()
				p.IconTint = iconTint.Peek()
				p.ToggleThreshold = threshold.Peek()
				p.IsDisabled = disabled.Peek()
				p.ShowIcons = showIcons.Peek()
				p.Gooey = gooey.Peek()
				p.StretchX = stretchX.Peek()
				p.SquishY = squishY.Peek()
				p.SideBlobScale = sideBlobScale.Peek()
				p.ConnectorShow = connectorShow.Peek()
				p.ConnectorHeight = connectorHeight.Peek()
				p.ConnectorOffset = connectorOffset.Peek()
				p.Speed = speed.Peek()
				p.Paused = paused.Peek()
				return p
			}, gooeyswitch.Options{OnToggle: func(v bool) { active.Set(v) }})
		})

		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			swatch(activeColor, "On mint", "#34D399")
			swatch(activeColor, "On sky", "#38BDF8")
			swatch(activeColor, "On rose", "#FB7185")
			swatch(inactiveColor, "Off gray", "#9CA3AF")
			swatch(inactiveColor, "Off sand", "#D6C7A1")
			swatch(trackColor, "Track ink", "#1F2937")
			swatch(trackColor, "Track plum", "#3B1D4A")
			swatch(iconTint, "Icon white", "#FFFFFF")
			swatch(iconTint, "Icon ink", "#111827")
		})

		ui.Column().Style(s.Width(400), s.Gap(5), s.Align(s.Stretch)).Children(func() {
			ui.Textf("Toggle threshold %.2f", threshold)
			ui.Slider(threshold, 0, 1).Label("Toggle threshold")
			ui.Textf("Gooey %.0f", gooey)
			ui.Slider(gooey, 0, 100).Label("Gooey")
			ui.Textf("Stretch X %.2f", stretchX)
			ui.Slider(stretchX, 1, 1.6).Label("Stretch X")
			ui.Textf("Squish Y %.2f", squishY)
			ui.Slider(squishY, 0.6, 1).Label("Squish Y")
			ui.Textf("Side blob scale %.2f", sideBlobScale)
			ui.Slider(sideBlobScale, 0.4, 1.2).Label("Side blob scale")
			ui.Textf("Connector height %.2f", connectorHeight)
			ui.Slider(connectorHeight, 0.1, 0.8).Label("Connector height")
			ui.Textf("Connector offset %.0f", connectorOffset)
			ui.Slider(connectorOffset, -40, 40).Label("Connector offset")
			ui.Textf("Speed %.2f", speed)
			ui.Slider(speed, 0, 4).Label("Speed")
			ui.Row().Style(s.Gap(12)).Children(func() {
				ui.Checkbox(active, "Active")
				ui.Checkbox(disabled, "Disabled")
				ui.Checkbox(showIcons, "Show icons")
				ui.Checkbox(connectorShow, "Connector")
				ui.Checkbox(paused, "Paused")
			})
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Gooey Switch",
			Width:   680,
			Height:  900,
			Content: ui.View(demo),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
