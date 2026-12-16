// Package activityheatmap is an Activity Heatmap for MyGo native UI: a
// calendar of weeks and weekdays whose rounded cells shade with each day's
// activity, over a streak summary and under a less-to-more legend, with the
// day under the pointer selected and read in a callout.
//
// It reimplements SwiftPieces' ActivityHeatmap (SwiftUI) for MyGo. The idea
// is the same, the code is not: the cells are drawn with a MyGo Painter, not
// a SwiftUI Canvas. What it keeps: the week columns and weekday rows, the
// first weekday you pass, month and weekday labels, automatic quartile or
// threshold levels, the current, longest and active-day figures, today's
// ring, tap and drag selection. What it leaves out for now: liquid glass,
// entrance and lift animation, horizontal scrolling, right-to-left mirroring
// and the VoiceOver audio graph.
//
//	p := activityheatmap.DefaultProps()
//	p.Weeks = 26
//	activityheatmap.ActivityHeatmap(p, activityheatmap.Data{
//		Days: []activityheatmap.Day{{Date: time.Now(), Value: 45}},
//	})
//
// Props and Data are read once, when the heatmap is built: to follow
// signals, read them with Get in the functions you pass ActivityHeatmapFunc,
// and the view around it rebuilds when they change.
package activityheatmap

import (
	"fmt"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/activityheatmap/activityheatmapconf"
)

// Props are the heatmap's props; see activityheatmapconf.Props for their
// ranges.
type Props = activityheatmapconf.Props

// Data is the activity and the rules beside the props.
type Data = activityheatmapconf.Data

// Day is one day's activity.
type Day = activityheatmapconf.Day

// Summary is the streak figures the header shows.
type Summary = activityheatmapconf.Summary

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return activityheatmapconf.Defaults() }

// SummaryOf returns the figures for d without drawing the heatmap, for a
// widget or a reminder.
func SummaryOf(d Data, weeks int) Summary {
	return activityheatmapconf.Build(d, weeks, time.Now()).Summary
}

// ActivityHeatmap builds the heatmap of fixed props and data in the view
// being built.
func ActivityHeatmap(props Props, data Data) {
	ActivityHeatmapFunc(func() Props { return props }, func() Data { return data })
}

// ActivityHeatmapFunc builds the heatmap whose props and data come from
// functions, read once as it is built: read signals with Get in them, and the
// view around the heatmap rebuilds when they change. Pointer and keyboard
// selection stay inside it and repaint without a rebuild.
func ActivityHeatmapFunc(props func() Props, data func() Data) {
	pr := activityheatmapconf.Normalize(props())
	d := data()
	now := time.Now()
	m := activityheatmapconf.BuildAt(d, int(pr.Weeks), now, now.Location())
	l := activityheatmapconf.MakeLayout(pr, pr.ShowsSummary, pr.ShowsLegend)
	c := paintColors(activityheatmapconf.Colors(pr))

	// selected is the day under the pointer or the keyboard, -1 for none.
	// wasSelected and moved tell a tap on a selected day from a scrub.
	selected, wasSelected, moved := -1, false, false

	var el ui.Element
	el = ui.Box().Style(
		s.Width(s.Px(float32(l.Width))),
		s.Height(s.Px(float32(l.Height))),
		s.Overflow(s.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		paint(p, r, m, l, c, pr, selected, now)
	})
	el = el.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		if m.LastIndex < 0 {
			return
		}
		i := l.IndexAt(float64(ev.X), float64(ev.Y))
		if i > m.LastIndex {
			i = m.LastIndex
		}
		switch ev.Kind {
		case ui.PointerPress:
			wasSelected, moved = selected == i, false
			if selected != i {
				selected = i
				el.Repaint()
			}
		case ui.PointerMove:
			moved = true
			if selected != i {
				selected = i
				el.Repaint()
			}
		case ui.PointerRelease:
			// A tap on the day already selected clears it; a scrub keeps
			// the day it ended on.
			if !moved && wasSelected {
				selected = -1
				el.Repaint()
			}
		case ui.PointerCancel:
			selected = -1
			el.Repaint()
		}
	})
	el = el.Focusable().Role(ui.RoleGrid).Label(accessibilityLabel(m)).OnKey(func(k ui.KeyEvent) bool {
		move := func(delta int) {
			if m.LastIndex < 0 {
				return
			}
			next := m.LastIndex
			if selected >= 0 {
				next = min(max(selected+delta, 0), m.LastIndex)
			}
			selected = next
			el.Repaint()
		}
		switch k.Key {
		case ui.KeyLeft:
			move(-7)
		case ui.KeyRight:
			move(7)
		case ui.KeyUp:
			move(-1)
		case ui.KeyDown:
			move(1)
		case ui.KeyEscape:
			selected = -1
			el.Repaint()
		default:
			return false
		}
		return true
	})
}

// colors are the palette's shades as MyGo colors, made once as the heatmap is
// built: style.LightDark tells apart a limited number of pairs.
type colors struct {
	fills                [5]s.Color
	text, secondary      s.Color
	callout, calloutText s.Color
}

func paintColors(pal activityheatmapconf.Palette) colors {
	c := colors{
		text:        shade(pal.Text),
		secondary:   shade(pal.Secondary),
		callout:     shade(pal.Callout),
		calloutText: shade(pal.CalloutText),
	}
	for i, f := range pal.Fills {
		c.fills[i] = shade(f)
	}
	return c
}

// shade is a Shade as a color following the window's theme.
func shade(sh activityheatmapconf.Shade) s.Color {
	return s.LightDark(s.Hex(sh.Light), s.Hex(sh.Dark))
}

// paint draws the whole heatmap in r.
func paint(p *ui.Painter, r ui.Rect, m activityheatmapconf.Model, l activityheatmapconf.Layout, c colors, pr Props, selected int, now time.Time) {
	if pr.ShowsSummary {
		paintSummary(p, r, m, l, c)
	}
	paintAxes(p, r, m, l, c)
	paintCells(p, r, m, l, c, selected)
	if pr.ShowsLegend {
		paintLegend(p, r, m, l, c)
	}
	if selected >= 0 && selected <= m.LastIndex {
		paintCallout(p, r, m, l, c, selected, now)
	}
}

// paintSummary draws the streak chip, the streak numeral and the figures.
func paintSummary(p *ui.Painter, r ui.Rect, m activityheatmapconf.Model, l activityheatmapconf.Layout, c colors) {
	x, y := r.X+float32(l.Pad), r.Y+float32(l.Pad)
	chipH := float32(24)

	// The chip: a dot lit in the accent and its label, on a capsule.
	label := "Current streak"
	labelSize := float32(12)
	lw, lh := measure(p, label, labelSize, s.Semibold)
	chipW := 11 + 8 + 6 + lw + 11
	p.Fill(ui.Rect{X: x, Y: y, W: chipW, H: chipH}, s.Palette.SurfaceHover, chipH/2)
	p.Fill(ui.Rect{X: x + 11, Y: y + (chipH-8)/2, W: 8, H: 8}, c.fills[4], 4)
	drawText(p, label, x+25, y+(chipH-lh)/2, labelSize, s.Semibold, c.secondary)

	// The numeral, with its unit small beside it; the figures on the right.
	top := y + chipH + 6
	if m.Summary.ActiveDays > 0 || m.Summary.CurrentStreak > 0 {
		numSize := float32(34)
		text := strconv.Itoa(m.Summary.CurrentStreak)
		nw, _ := drawText(p, text, x, top, numSize, s.Semibold, c.text)
		unit := "days"
		if m.Summary.CurrentStreak == 1 {
			unit = "day"
		}
		drawText(p, " "+unit, x+nw, top+numSize-16, 13, s.Semibold, c.secondary)

		right := r.X + float32(l.Width-l.Pad)
		figTop := top + 4
		aw, _ := drawTextRight(p, strconv.Itoa(m.Summary.ActiveDays), right, figTop, 18, s.Semibold, c.text)
		alw, _ := drawTextRight(p, "Active", right, figTop+24, 11, s.Semibold, c.secondary)
		activeW := max(aw, alw)
		lineX := right - activeW - 14
		p.Fill(ui.Rect{X: lineX, Y: figTop + 2, W: 1, H: 30}, c.secondary.Alpha(0.25), 0)
		lx := lineX - 14
		drawTextRight(p, strconv.Itoa(m.Summary.LongestStreak), lx, figTop, 18, s.Semibold, c.text)
		drawTextRight(p, "Longest", lx, figTop+24, 11, s.Semibold, c.secondary)
	} else {
		drawText(p, "No activity yet", x, top+8, 16, s.Semibold, c.secondary)
	}
}

// paintAxes draws the month names over their columns and the weekday names
// beside their rows.
func paintAxes(p *ui.Painter, r ui.Rect, m activityheatmapconf.Model, l activityheatmapconf.Layout, c colors) {
	if m.LastIndex < 0 {
		return
	}
	headerTop := r.Y + float32(l.Pad)
	if l.Summary {
		headerTop += float32(l.SummaryH + 14)
	}
	lastX := float32(-1 << 20)
	for _, ml := range m.MonthLabels {
		x := r.X + float32(l.GridX) + float32(ml.Column)*float32(l.Stride)
		w, _ := measure(p, ml.Text, 10, s.Semibold)
		if x < lastX+6 {
			continue
		}
		drawText(p, ml.Text, x, headerTop, 10, s.Semibold, c.secondary)
		lastX = x + w
	}

	labelRight := r.X + float32(l.Pad+l.LabelW-7)
	for _, rl := range m.RowLabels {
		y := r.Y + float32(l.GridY) + float32(rl.Row)*float32(l.Stride) + float32(l.Cell)/2
		_, h := measure(p, rl.Text, 10, s.Semibold)
		drawTextRight(p, rl.Text, labelRight, y-h/2, 10, s.Semibold, c.secondary)
	}
}

// paintCells draws each day's cell, today's ring and the selected day raised.
func paintCells(p *ui.Painter, r ui.Rect, m activityheatmapconf.Model, l activityheatmapconf.Layout, c colors, selected int) {
	radius := float32(l.Radius)
	for i := 0; i <= m.LastIndex; i++ {
		x, y, w, h := l.CellRect(i)
		rect := ui.Rect{X: r.X + float32(x), Y: r.Y + float32(y), W: float32(w), H: float32(h)}
		level := max(m.Levels[i], 0)
		fill := c.fills[level]
		p.Fill(rect, fill, radius)
		if i == m.TodayIndex {
			// A ring in the text color, one DIP inside the cell's edge.
			p.Fill(ui.Rect{X: rect.X - 1, Y: rect.Y - 1, W: rect.W + 2, H: rect.H + 2}, c.text, radius+1)
			p.Fill(rect, fill, radius)
		}
		if i == selected {
			// The day lifts out of the grid, a shade larger.
			cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
			side := rect.W * 1.3
			lifted := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}
			p.Shadow(lifted, radius*1.3, 0, 2, 6, 0, s.RGBA(0, 0, 0, 0.22))
			p.Fill(lifted, fill, radius*1.3)
		}
	}
}

// paintLegend draws the shades from less to more on a capsule at the trailing
// edge.
func paintLegend(p *ui.Painter, r ui.Rect, m activityheatmapconf.Model, l activityheatmapconf.Layout, c colors) {
	size := float32(11)
	swatch := float32(11)
	gap := float32(3)
	lessW, lessH := measure(p, "Less", size, s.Semibold)
	moreW, _ := measure(p, "More", size, s.Semibold)
	swatchesW := float32(len(m.Steps))*swatch + float32(len(m.Steps)-1)*gap
	chipW := 11 + lessW + 7 + swatchesW + 7 + moreW + 11
	chipH := float32(24)
	x := r.X + float32(l.Width-l.Pad) - chipW
	y := r.Y + float32(l.Height-l.Pad) - chipH
	p.Fill(ui.Rect{X: x, Y: y, W: chipW, H: chipH}, s.Palette.SurfaceHover, chipH/2)
	drawText(p, "Less", x+11, y+(chipH-lessH)/2, size, s.Semibold, c.secondary)
	sx := x + 11 + lessW + 7
	for _, step := range m.Steps {
		p.Fill(ui.Rect{X: sx, Y: y + (chipH-swatch)/2, W: swatch, H: swatch}, c.fills[min(max(step, 0), 4)], 2.5)
		sx += swatch + gap
	}
	drawText(p, "More", sx-gap+7, y+(chipH-lessH)/2, size, s.Semibold, c.secondary)
}

// paintCallout draws the selected day's date and value on a card above it, or
// below near the top.
func paintCallout(p *ui.Painter, r ui.Rect, m activityheatmapconf.Model, l activityheatmapconf.Layout, c colors, index int, now time.Time) {
	x, y, w, h := l.CellRect(index)
	cell := ui.Rect{X: r.X + float32(x), Y: r.Y + float32(y), W: float32(w), H: float32(h)}

	day := m.Days[index]
	date := day.Format("Mon, Jan 2")
	if index == m.TodayIndex {
		date = "Today"
	} else if day.Year() != now.Year() {
		date = day.Format("Mon, Jan 2, 2006")
	}
	value := "No activity"
	level := max(m.Levels[index], 0)
	if v := m.Values[index]; v > 0 {
		value = formatValue(v)
	}

	dateW, dateH := measure(p, date, 11, s.Semibold)
	valueW, valueH := measure(p, value, 15, s.Semibold)
	const padX, padY = 10, 8
	dot := float32(10)
	innerW := max(dateW, dot+5+valueW)
	bw, bh := innerW+2*padX, padY*2+dateH+3+valueH

	bx := cell.X + cell.W/2 - bw/2
	bx = min(max(bx, r.X+4), r.X+r.W-bw-4)
	// Above the day, or below it near the top; never over the summary, so
	// it stays within the grid's band.
	top := r.Y + float32(l.GridY)
	by := cell.Y - bh - 8
	if by < top {
		by = cell.Y + cell.H + 8
	}
	by = min(max(by, top), r.Y+r.H-bh-4)

	p.Shadow(ui.Rect{X: bx, Y: by, W: bw, H: bh}, 12, 0, 3, 10, 0, s.RGBA(0, 0, 0, 0.2))
	p.Fill(ui.Rect{X: bx, Y: by, W: bw, H: bh}, c.callout, 12)
	drawText(p, date, bx+padX, by+padY, 11, s.Semibold, c.secondary)
	vy := by + padY + dateH + 3
	p.Fill(ui.Rect{X: bx + padX, Y: vy + (valueH-dot)/2, W: dot, H: dot}, c.fills[level], 3)
	drawText(p, value, bx+padX+dot+5, vy, 15, s.Semibold, c.calloutText)
}

// formatValue reads a day's activity: whole numbers plainly, others with one
// decimal.
func formatValue(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// accessibilityLabel reads the grid as one element.
func accessibilityLabel(m activityheatmapconf.Model) string {
	weeks := fmt.Sprintf("last %d weeks", m.Weeks)
	if m.Weeks == 1 {
		weeks = "last week"
	}
	if m.Summary.ActiveDays == 0 && m.Summary.CurrentStreak == 0 {
		return fmt.Sprintf("Activity, %s. No activity yet.", weeks)
	}
	return fmt.Sprintf("Activity, %s. Current streak %s. Longest %s. Active %s.",
		weeks, days(m.Summary.CurrentStreak), days(m.Summary.LongestStreak), days(m.Summary.ActiveDays))
}

func days(n int) string {
	if n == 1 {
		return "1 day"
	}
	return strconv.Itoa(n) + " days"
}

// measure shapes a text and returns its size, without drawing it.
func measure(p *ui.Painter, text string, size float32, weight s.Weight) (w, h float32) {
	l := p.ShapeText(text, s.Of(s.FontSize(size), s.FontWeight(weight)), 0)
	if l == nil {
		return 0, 0
	}
	return l.Width, l.Height
}

// drawText paints text with its top at top, and returns its size.
func drawText(p *ui.Painter, text string, x, top float32, size float32, weight s.Weight, c s.Color) (w, h float32) {
	l := p.ShapeText(text, s.Of(s.FontSize(size), s.FontWeight(weight)), 0)
	if l == nil || len(l.Lines) == 0 {
		return 0, 0
	}
	p.Text(l, x, top+l.Lines[0].Baseline, c)
	return l.Width, l.Height
}

// drawTextRight paints text with its right edge at right.
func drawTextRight(p *ui.Painter, text string, right, top float32, size float32, weight s.Weight, c s.Color) (w, h float32) {
	w, h = measure(p, text, size, weight)
	drawText(p, text, right-w, top, size, weight, c)
	return w, h
}
