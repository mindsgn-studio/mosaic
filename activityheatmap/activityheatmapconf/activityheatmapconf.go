// Package activityheatmapconf holds the pure-Go parts of the Activity
// Heatmap: its props, defaults and clamping, the day grid it derives from
// your data, the level rule, the streaks, the labels and the layout. It does
// not import MyGo, so `go test` runs it anywhere.
package activityheatmapconf

import (
	"math"
	"sort"
	"time"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// MaxWeeks is the most week columns the grid shows.
const MaxWeeks = 530

// Props mirrors the props of SwiftPieces' ActivityHeatmap that MyGo can
// document. The activity itself, the last day, the first weekday and the
// level rule travel beside them in Data, as they are not plain values.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Weeks        float64 // week columns shown, rounded, 1 to 530
	Width        float64 // overall width in DIPs; 0 fits the cells at their largest
	MinCellSize  float64 // smallest cell before the grid is clipped
	MaxCellSize  float64 // largest cell
	CellSpacing  float64 // gap between cells
	CellRadius   float64 // cell corner radius
	Accent       string  // the top shade, which the lower ones mix from
	Ground       string  // what the shades mix into; "" follows the theme
	ShowsSummary bool    // the streak figures above the grid
	ShowsLegend  bool    // the less-to-more legend under it
}

// Defaults returns the default look: twenty weeks of small rounded cells in
// a red accent, with the summary and the legend.
func Defaults() Props {
	return Props{
		Weeks:        20,
		MinCellSize:  10,
		MaxCellSize:  20,
		CellSpacing:  3,
		CellRadius:   4,
		Accent:       "#ff3b30",
		ShowsSummary: true,
		ShowsLegend:  true,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Weeks > 0) {
		p.Weeks = d.Weeks
	}
	p.Weeks = kit.Clamp(p.Weeks, 1, MaxWeeks)
	p.Weeks = math.Round(p.Weeks)
	p.Width = kit.Clamp(p.Width, 0, 4096)
	if !(p.MinCellSize > 0) {
		p.MinCellSize = d.MinCellSize
	}
	p.MinCellSize = kit.Clamp(p.MinCellSize, 6, 64)
	if !(p.MaxCellSize > 0) {
		p.MaxCellSize = d.MaxCellSize
	}
	p.MaxCellSize = kit.Clamp(p.MaxCellSize, 6, 64)
	if p.MaxCellSize < p.MinCellSize {
		p.MaxCellSize = p.MinCellSize
	}
	p.CellSpacing = kit.Clamp(p.CellSpacing, 0, 16)
	p.CellRadius = kit.Clamp(p.CellRadius, 0, 32)
	if _, err := kit.ParseHex(p.Accent); err != nil {
		p.Accent = d.Accent
	}
	if p.Ground != "" {
		if _, err := kit.ParseHex(p.Ground); err != nil {
			p.Ground = ""
		}
	}
	return p
}

// Day is one day's activity: Date lands on a calendar day in the heatmap's
// location, and Value adds to that day, so several Days on one day sum.
// Zero, negative and non-finite values count as no activity.
type Day struct {
	Date  time.Time
	Value float64
}

// Data is what the heatmap shows, beside Props: the activity, the last day,
// the first weekday and the level rule.
//
// Its zero value shows nothing, ending today, with Sunday first and automatic
// levels.
type Data struct {
	// Days is the activity to draw.
	Days []Day
	// End is the last day shown; later days in its week are left out. The
	// zero time is today, and the grid moves on by itself at midnight.
	End time.Time
	// FirstWeekday starts each week's rows: time.Sunday (the zero value) or
	// any other day.
	FirstWeekday time.Weekday
	// Thresholds maps values to the four shades: ascending minimums for
	// levels 1 to 4, of which the first also decides what counts as an
	// active day. Empty splits the non-zero days in view into quartiles.
	Thresholds []float64
}

// MonthLabel is a month's short name over the week column where it starts.
type MonthLabel struct {
	Column int
	Text   string
}

// RowLabel is a weekday's short name beside its row.
type RowLabel struct {
	Row  int
	Text string
}

// Summary is the streak figures the header shows.
type Summary struct {
	// CurrentStreak counts back from the last day, and stays alive until
	// midnight while today has nothing yet. It looks back through all the
	// data, so a streak that began before the first visible week counts in
	// full.
	CurrentStreak int
	// LongestStreak is the longest run in the visible weeks, never shorter
	// than CurrentStreak.
	LongestStreak int
	// ActiveDays is how many visible days are active.
	ActiveDays int
	// IsLastDayActive says the last day shown already has activity.
	IsLastDayActive bool
}

// Model is everything derived from Data and the week count: the days in grid
// order (column major, seven a week), their values and levels, the labels and
// the streaks.
type Model struct {
	Weeks        int
	FirstWeekday time.Weekday
	// Days is the start of each day, Weeks*7 of them, oldest leading.
	Days []time.Time
	// Values is each day's activity; 0 after the last day shown.
	Values []float64
	// Levels is each day's shade, 0 to 4, or -1 after the last day shown.
	Levels []int
	// LastIndex is the last day shown; -1 when every day is ahead.
	LastIndex int
	// TodayIndex is today's place in the grid, or -1 when it is not shown.
	TodayIndex int
	// MonthLabels and RowLabels are what the axes show.
	MonthLabels []MonthLabel
	RowLabels   []RowLabel
	Summary     Summary
	// Steps is the shades in use, for the legend.
	Steps []int
	// Busiest is the largest visible value.
	Busiest float64
	rule    rule
}

// Build derives the model from d, weeks week columns and the clock now, in
// now's location.
func Build(d Data, weeks int, now time.Time) Model {
	return BuildAt(d, weeks, now, now.Location())
}

// BuildAt is Build in loc, the location days and weeks are counted in.
func BuildAt(d Data, weeks int, now time.Time, loc *time.Location) Model {
	if loc == nil {
		loc = time.Local
	}
	if weeks < 1 {
		weeks = 1
	}
	if weeks > MaxWeeks {
		weeks = MaxWeeks
	}
	now = now.In(loc)
	today := StartOfDay(now)
	endDay := today
	if !d.End.IsZero() {
		endDay = StartOfDay(d.End.In(loc))
	}
	first := d.FirstWeekday
	if first < time.Sunday || first > time.Saturday {
		first = time.Sunday
	}

	byDay := make(map[time.Time]float64, len(d.Days))
	for _, day := range d.Days {
		if !isFinite(day.Value) || day.Value <= 0 {
			continue
		}
		byDay[StartOfDay(day.Date.In(loc))] += day.Value
	}

	// The last column is the week holding the end date, in the first
	// weekday's week.
	back := (int(endDay.Weekday()) - int(first) + 7) % 7
	start := AddDays(endDay, -(back + (weeks-1)*7))
	total := weeks * 7
	days := make([]time.Time, total)
	for i := range days {
		days[i] = AddDays(start, i)
	}

	limit := endDay
	if today.Before(limit) {
		limit = today
	}
	lastIndex := -1
	for i := total - 1; i >= 0; i-- {
		if !days[i].After(limit) {
			lastIndex = i
			break
		}
	}

	values := make([]float64, total)
	levels := make([]int, total)
	for i := range levels {
		levels[i] = -1
	}
	for i := 0; i <= lastIndex; i++ {
		values[i] = byDay[days[i]]
	}

	shown := values[:max(lastIndex+1, 0)]
	ru := newRule(d.Thresholds, shown)
	busiest := 0.0
	active, run, longest := 0, 0, 0
	for i := range shown {
		levels[i] = ru.step(shown[i])
		busiest = math.Max(busiest, shown[i])
		if ru.isActive(shown[i]) {
			active++
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}

	// Today without activity yet does not break the streak.
	lastActive := ru.isActive(byDay[limit])
	cursor := limit
	if limit.Equal(today) && !lastActive {
		cursor = AddDays(limit, -1)
	}
	current := 0
	for current < 100_000 && ru.isActive(byDay[cursor]) {
		current++
		cursor = AddDays(cursor, -1)
	}

	m := Model{
		Weeks:        weeks,
		FirstWeekday: first,
		Days:         days,
		Values:       values,
		Levels:       levels,
		LastIndex:    lastIndex,
		TodayIndex:   indexOf(days, today, lastIndex),
		Summary: Summary{
			CurrentStreak:   current,
			LongestStreak:   max(longest, current),
			ActiveDays:      active,
			IsLastDayActive: lastActive,
		},
		Steps:   ru.steps(),
		Busiest: busiest,
		rule:    ru,
	}
	if lastIndex >= 0 {
		m.MonthLabels = monthLabels(days, weeks, lastIndex)
		m.RowLabels = rowLabels(days, first)
	}
	return m
}

// SummaryOf returns the figures of the heatmap for d, without drawing it,
// for a widget or a reminder.
func SummaryOf(d Data, weeks int, now time.Time) Summary {
	return Build(d, weeks, now).Summary
}

// Index returns date's place in the grid, or -1 when it is not shown.
func (m Model) Index(date time.Time) int {
	day := StartOfDay(date)
	for i := 0; i <= m.LastIndex; i++ {
		if m.Days[i].Equal(day) {
			return i
		}
	}
	return -1
}

// Level returns value's shade under the model's rule: 0 for none, 4 for the
// busiest.
func (m Model) Level(value float64) int { return m.rule.step(value) }

// IsActive says whether value counts as activity under the model's rule.
func (m Model) IsActive(value float64) bool { return m.rule.isActive(value) }

// Shade returns the fill of a level, 0 to 4, as Style.fill(level:) does.
func (m Model) Shade(level int) int { return min(max(level, 0), 4) }

// StartOfDay returns the midnight starting t's day.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// AddDays returns the start of the day n days after day. It steps at noon,
// so daylight saving changes and leap days never skip or double a day.
func AddDays(day time.Time, n int) time.Time {
	y, m, d := day.Date()
	noon := time.Date(y, m, d, 12, 0, 0, 0, day.Location())
	return StartOfDay(noon.AddDate(0, 0, n))
}

func indexOf(days []time.Time, day time.Time, last int) int {
	for i := 0; i <= last; i++ {
		if days[i].Equal(day) {
			return i
		}
	}
	return -1
}

// monthLabels names the month of the first day of each month, over its week
// column, and the partial month of the first column when a new one crowds it.
func monthLabels(days []time.Time, weeks, last int) []MonthLabel {
	var out []MonthLabel
	for col := 0; col < weeks; col++ {
		for row := 0; row < 7; row++ {
			i := col*7 + row
			if i > last {
				break
			}
			if days[i].Day() == 1 {
				out = append(out, MonthLabel{Column: col, Text: days[i].Format("Jan")})
				break
			}
		}
	}
	if len(out) == 0 || out[0].Column != 0 {
		out = append([]MonthLabel{{Column: 0, Text: days[0].Format("Jan")}}, out...)
	}
	return out
}

// rowLabels names Monday, Wednesday and Friday, which fall on every other row
// whatever the first weekday.
func rowLabels(days []time.Time, first time.Weekday) []RowLabel {
	var out []RowLabel
	for row := 0; row < 7; row++ {
		wd := time.Weekday((int(first) + row) % 7)
		if wd == time.Monday || wd == time.Wednesday || wd == time.Friday {
			out = append(out, RowLabel{Row: row, Text: days[row].Format("Mon")})
		}
	}
	return out
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// rule maps values to shades and decides what counts as an active day.
type rule struct {
	cuts       []float64
	top        float64
	thresholds []float64
}

// newRule makes the level rule from thresholds (empty for automatic) and the
// visible values.
func newRule(thresholds []float64, values []float64) rule {
	var clean []float64
	for _, t := range thresholds {
		if isFinite(t) && t > 0 {
			clean = append(clean, t)
		}
	}
	sort.Float64s(clean)
	if len(clean) > 4 {
		clean = clean[:4]
	}
	if len(clean) > 0 {
		return rule{thresholds: clean}
	}
	var positive []float64
	for _, v := range values {
		if v > 0 {
			positive = append(positive, v)
		}
	}
	sort.Float64s(positive)
	if len(positive) == 0 {
		return rule{}
	}
	ru := rule{top: positive[len(positive)-1]}
	for _, q := range []float64{0.25, 0.5, 0.75} {
		ru.cuts = append(ru.cuts, quantile(positive, q))
	}
	return ru
}

func (r rule) isActive(v float64) bool {
	if !(v > 0) {
		return false
	}
	return len(r.thresholds) == 0 || v >= r.thresholds[0]
}

func (r rule) step(v float64) int {
	if !(v > 0) {
		return 0
	}
	if len(r.thresholds) > 0 {
		reached := 0
		for _, t := range r.thresholds {
			if v >= t {
				reached++
			}
		}
		if reached == 0 {
			return 0
		}
		return spread(reached, len(r.thresholds))
	}
	if len(r.cuts) != 3 || v >= r.top {
		return 4
	}
	switch {
	case v <= r.cuts[0]:
		return 1
	case v <= r.cuts[1]:
		return 2
	case v <= r.cuts[2]:
		return 3
	}
	return 4
}

func (r rule) steps() []int {
	if len(r.thresholds) == 0 {
		return []int{0, 1, 2, 3, 4}
	}
	out := []int{0}
	for reached := 1; reached <= len(r.thresholds); reached++ {
		step := spread(reached, len(r.thresholds))
		if !contains(out, step) {
			out = append(out, step)
		}
	}
	return out
}

// spread puts fewer than four thresholds over the four shades, ending on the
// accent.
func spread(reached, count int) int {
	return min(max(int(math.Ceil(float64(reached)*4/float64(max(count, 1)))), 1), 4)
}

// quantile is the p-quantile of the sorted values, interpolating between
// neighbours as SwiftPieces does.
func quantile(sorted []float64, p float64) float64 {
	pos := float64(len(sorted)-1) * p
	low := int(math.Floor(pos))
	high := min(low+1, len(sorted)-1)
	return sorted[low] + (sorted[high]-sorted[low])*(pos-float64(low))
}

func contains(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Shade is a color for the light and the dark appearance, as hex strings, so
// the component can draw it with style.LightDark.
type Shade struct {
	Light string
	Dark  string
}

// Palette is the heatmap's colors by role.
type Palette struct {
	// Fills is the shade of each level, 0 (empty) to 4 (the accent).
	Fills [5]Shade
	// Text is the streak numeral and today's ring.
	Text Shade
	// Secondary is labels, units and the legend.
	Secondary Shade
	// Callout is the background of the day callout.
	Callout Shade
	// CalloutText is text on it.
	CalloutText Shade
}

// The house palette, as SwiftPieces has it, adapting to the appearance.
const (
	GroundLight = "#f3f2ee"
	GroundDark  = "#121212"
	TextLight   = "#141414"
	TextDark    = "#f4f3ef"
)

// Colors returns the palette of p: solid steps of the accent mixed into the
// ground, never transparency.
func Colors(p Props) Palette {
	p = Normalize(p)
	accent, _ := kit.ParseHex(p.Accent)
	groundLight, _ := kit.ParseHex(GroundLight)
	groundDark, _ := kit.ParseHex(GroundDark)
	if p.Ground != "" {
		groundLight, _ = kit.ParseHex(p.Ground)
		groundDark = groundLight
	}
	textLight, _ := kit.ParseHex(TextLight)
	textDark, _ := kit.ParseHex(TextDark)

	light := [3]float32{0.2, 0.4, 0.6}
	dark := [3]float32{0.45, 0.62, 0.8}
	var pal Palette
	pal.Fills[0] = Shade{hex(kit.Mix(groundLight, textLight, 0.08)), hex(kit.Mix(groundDark, textDark, 0.08))}
	pal.Fills[4] = Shade{hex(accent), hex(accent)}
	for i := 0; i < 3; i++ {
		pal.Fills[i+1] = Shade{
			hex(kit.Mix(groundLight, accent, light[i])),
			hex(kit.Mix(groundDark, accent, dark[i])),
		}
	}
	pal.Text = Shade{TextLight, TextDark}
	pal.Secondary = Shade{
		hex(kit.Mix(textLight, groundLight, 0.35)),
		hex(kit.Mix(textDark, groundDark, 0.35)),
	}
	pal.Callout = Shade{"#ffffff", "#1f1f1f"}
	pal.CalloutText = pal.Text
	return pal
}

// hex formats a colour as "#rrggbb".
func hex(c kit.RGB) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 0, 7)
	out = append(out, '#')
	for _, v := range c {
		n := int(math.Round(float64(kit.Clamp(float64(v), 0, 1)) * 255))
		out = append(out, digits[n>>4], digits[n&0xf])
	}
	return string(out)
}

// Layout is the heatmap's geometry in DIPs: where the summary, the labels, the
// grid and the legend go inside the component's box.
type Layout struct {
	Weeks    int
	Pad      float64
	Cell     float64
	Gap      float64
	Radius   float64
	Stride   float64
	LabelW   float64
	HeaderH  float64
	SummaryH float64
	LegendH  float64
	// GridX, GridY and GridW, GridH are the cells' area.
	GridX, GridY float64
	GridW, GridH float64
	// Width and Height are the component's box.
	Width, Height float64
	Summary       bool
	Legend        bool
}

// MakeLayout returns the geometry for p, with room for the summary and the
// legend when asked. The cells fit the width when p.Width is set, shrinking
// no smaller than MinCellSize (the grid is then clipped), and grow to
// MaxCellSize otherwise.
func MakeLayout(p Props, summary, legend bool) Layout {
	p = Normalize(p)
	weeks := int(p.Weeks)
	l := Layout{
		Weeks:   weeks,
		Pad:     16,
		Gap:     p.CellSpacing,
		LabelW:  28,
		HeaderH: 18,
		Summary: summary,
		Legend:  legend,
	}
	cell := p.MaxCellSize
	if p.Width > 0 {
		available := p.Width - 2*l.Pad - l.LabelW
		fit := (available - l.Gap*float64(weeks-1)) / float64(weeks)
		if fit < p.MinCellSize {
			cell = p.MinCellSize
		} else if fit < p.MaxCellSize {
			cell = fit
		}
	}
	// Half pixels keep the cell edges crisp.
	l.Cell = math.Floor(cell*2) / 2
	l.Stride = l.Cell + l.Gap
	l.Radius = math.Min(p.CellRadius, l.Cell/2)
	if summary {
		l.SummaryH = 68
	}
	if legend {
		l.LegendH = 24
	}
	l.GridW = float64(weeks)*l.Stride - l.Gap
	l.GridH = 7*l.Stride - l.Gap
	l.GridX = l.Pad + l.LabelW
	l.GridY = l.Pad + l.HeaderH
	if summary {
		l.GridY += l.SummaryH + 14
	}
	l.Width = 2*l.Pad + l.LabelW + l.GridW
	if p.Width > 0 {
		l.Width = p.Width
	}
	l.Height = l.GridY + l.GridH + l.Pad
	if legend {
		l.Height += 10 + l.LegendH
	}
	return l
}

// CellRect returns the box of the day at index, in the component's box.
func (l Layout) CellRect(index int) (x, y, w, h float64) {
	col, row := index/7, index%7
	return l.GridX + float64(col)*l.Stride, l.GridY + float64(row)*l.Stride, l.Cell, l.Cell
}

// IndexAt returns the day under a point, clamped into the grid, for
// scrubbing.
func (l Layout) IndexAt(x, y float64) int {
	col := int(math.Floor((x - l.GridX + l.Gap/2) / l.Stride))
	row := int(math.Floor((y - l.GridY + l.Gap/2) / l.Stride))
	col = min(max(col, 0), l.Weeks-1)
	row = min(max(row, 0), 6)
	return col*7 + row
}

// CellIndexAt returns the day under a point, or -1 outside the cells, for
// taps.
func (l Layout) CellIndexAt(x, y float64) int {
	slack := l.Gap/2 + 2
	if x < l.GridX-slack || x > l.GridX+l.GridW+slack || y < l.GridY-slack || y > l.GridY+l.GridH+slack {
		return -1
	}
	return l.IndexAt(x, y)
}
