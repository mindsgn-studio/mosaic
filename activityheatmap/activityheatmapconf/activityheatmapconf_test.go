package activityheatmapconf

import (
	"math"
	"testing"
	"time"
)

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Weeks: -5, Width: 9000, MinCellSize: 2, MaxCellSize: 3, CellSpacing: 99, CellRadius: -1, Accent: "nope", Ground: "nope"})
	d := Defaults()
	if p.Weeks != d.Weeks {
		t.Errorf("weeks = %v, want the default %v", p.Weeks, d.Weeks)
	}
	if p.Width != 4096 {
		t.Errorf("width = %v, want 4096", p.Width)
	}
	if p.MinCellSize != 6 || p.MaxCellSize != 6 {
		t.Errorf("cell sizes = %v..%v, want 6..6", p.MinCellSize, p.MaxCellSize)
	}
	if p.CellSpacing != 16 || p.CellRadius != 0 {
		t.Errorf("spacing/radius = %v/%v, want 16/0", p.CellSpacing, p.CellRadius)
	}
	if p.Accent != d.Accent || p.Ground != "" {
		t.Errorf("colours = %q/%q, want %q/empty", p.Accent, p.Ground, d.Accent)
	}
}

func TestNormalizeRoundsWeeks(t *testing.T) {
	if got := Normalize(Props{Weeks: 12.6}).Weeks; got != 13 {
		t.Errorf("weeks = %v, want 13", got)
	}
}

func TestBuildGrid(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 30, 0, 0, time.UTC) // a Tuesday
	m := Build(Data{}, 2, now)
	if m.Weeks != 2 || len(m.Days) != 14 {
		t.Fatalf("weeks/days = %d/%d, want 2/14", m.Weeks, len(m.Days))
	}
	if got, want := m.Days[0], time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("first day = %v, want %v", got, want)
	}
	if got, want := m.LastIndex, 9; got != want {
		t.Errorf("last index = %d, want %d (Tuesday of the second week)", got, want)
	}
	if m.TodayIndex != 9 {
		t.Errorf("today index = %d, want 9", m.TodayIndex)
	}
	if m.Levels[10] != -1 {
		t.Errorf("a day after the end has level %d, want -1", m.Levels[10])
	}
}

func TestBuildMondayFirst(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 30, 0, 0, time.UTC)
	m := Build(Data{FirstWeekday: time.Monday}, 2, now)
	if got, want := m.Days[0].Weekday(), time.Monday; got != want {
		t.Errorf("first weekday = %v, want %v", got, want)
	}
	if m.TodayIndex != 8 {
		t.Errorf("today index = %d, want 8", m.TodayIndex)
	}
}

func TestBuildEarlierEndDate(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 30, 0, 0, time.UTC)
	end := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)
	m := Build(Data{End: end}, 2, now)
	if m.LastIndex != 11 {
		t.Errorf("last index = %d, want 11 (the end date sits in the last column)", m.LastIndex)
	}
	if m.TodayIndex != -1 {
		t.Errorf("today index = %d, want -1: today is after the end", m.TodayIndex)
	}
}

func TestBuildAggregates(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	day := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)
	m := Build(Data{Days: []Day{
		{Date: day, Value: 2},
		{Date: day.Add(6 * time.Hour), Value: 3},
		{Date: day, Value: -4},
		{Date: day, Value: math.NaN()},
		{Date: day, Value: math.Inf(1)},
	}}, 1, now)
	if got := m.Values[m.LastIndex]; got != 5 {
		t.Errorf("value = %v, want 5", got)
	}
}

func TestAutomaticLevels(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	var days []Day
	for i := 0; i < 4; i++ {
		days = append(days, Day{Date: now.AddDate(0, 0, -i), Value: float64(4 - i)})
	}
	m := Build(Data{Days: days}, 2, now)
	got := []int{m.Levels[m.LastIndex], m.Levels[m.LastIndex-1], m.Levels[m.LastIndex-2], m.Levels[m.LastIndex-3]}
	want := []int{4, 3, 2, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("levels = %v, want %v", got, want)
		}
	}
}

func TestAutomaticLevelsOutlierKeepsTopShade(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	days := []Day{
		{Date: now, Value: 100},
		{Date: now.AddDate(0, 0, -1), Value: 1},
		{Date: now.AddDate(0, 0, -2), Value: 1},
	}
	m := Build(Data{Days: days}, 1, now)
	if m.Levels[m.LastIndex] != 4 {
		t.Errorf("the busiest day is level %d, want 4", m.Levels[m.LastIndex])
	}
	if m.Levels[m.LastIndex-1] != 1 {
		t.Errorf("a quiet day beside it is level %d, want 1", m.Levels[m.LastIndex-1])
	}
}

func TestThresholdLevels(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	days := []Day{
		{Date: now, Value: 10},
		{Date: now.AddDate(0, 0, -1), Value: 6},
		{Date: now.AddDate(0, 0, -2), Value: 3},
		{Date: now.AddDate(0, 0, -3), Value: 1},
		{Date: now.AddDate(0, 0, -4), Value: 0.5},
	}
	m := Build(Data{Days: days, Thresholds: []float64{1, 3, 6, 10}}, 2, now)
	want := []int{4, 3, 2, 1, 0}
	for i, w := range want {
		if got := m.Levels[m.LastIndex-i]; got != w {
			t.Errorf("day -%d level = %d, want %d", i, got, w)
		}
	}
	if !m.IsActive(1) || m.IsActive(0.5) {
		t.Errorf("active rule is wrong: %v/%v", m.IsActive(1), m.IsActive(0.5))
	}
}

func TestThresholdsSpreadOverTheShades(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	m := Build(Data{Thresholds: []float64{1}}, 1, now)
	if got := m.Level(1); got != 4 {
		t.Errorf("level of a done day with one threshold = %d, want 4", got)
	}
	if got := m.Level(0.5); got != 0 {
		t.Errorf("level of an undone day = %d, want 0", got)
	}
}

func TestCurrentStreakStaysAliveToday(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	days := []Day{
		{Date: now.AddDate(0, 0, -1), Value: 1},
		{Date: now.AddDate(0, 0, -2), Value: 1},
	}
	m := Build(Data{Days: days}, 1, now)
	if m.Summary.CurrentStreak != 2 {
		t.Errorf("current streak = %d, want 2: today empty does not break it", m.Summary.CurrentStreak)
	}
	if m.Summary.IsLastDayActive {
		t.Errorf("last day is active")
	}
}

func TestCurrentStreakLooksBeforeTheGrid(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	var days []Day
	for i := 1; i <= 14; i++ {
		days = append(days, Day{Date: now.AddDate(0, 0, -i), Value: 1})
	}
	m := Build(Data{Days: days}, 1, now)
	if m.Summary.CurrentStreak != 14 {
		t.Errorf("current streak = %d, want 14, counted before the visible week", m.Summary.CurrentStreak)
	}
	if m.Summary.LongestStreak < 14 {
		t.Errorf("longest streak = %d, want at least the current streak", m.Summary.LongestStreak)
	}
}

func TestLongestAndActiveAreVisible(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	var days []Day
	for i := 0; i < 28; i++ {
		days = append(days, Day{Date: now.AddDate(0, 0, -i), Value: 1})
	}
	m := Build(Data{Days: days}, 1, now) // one week visible, up to today
	if m.Summary.ActiveDays != 3 {
		t.Errorf("active days = %d, want the 3 visible ones (today is the third)", m.Summary.ActiveDays)
	}
	if m.Summary.LongestStreak != 28 {
		t.Errorf("longest streak = %d, want 28: never shorter than the current streak", m.Summary.LongestStreak)
	}
}

func TestMonthAndRowLabels(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	m := Build(Data{}, 4, now)
	if len(m.MonthLabels) == 0 || m.MonthLabels[0].Column != 0 {
		t.Fatalf("month labels = %+v, want one at column 0", m.MonthLabels)
	}
	seen := map[int]bool{}
	for _, l := range m.RowLabels {
		seen[l.Row] = true
	}
	for row := 0; row < 7; row++ {
		wd := time.Weekday((int(time.Sunday) + row) % 7)
		want := wd == time.Monday || wd == time.Wednesday || wd == time.Friday
		if seen[row] != want {
			t.Errorf("row %d labelled = %v, want %v", row, seen[row], want)
		}
	}
}

func TestLayout(t *testing.T) {
	l := MakeLayout(Defaults(), true, true)
	if l.Cell != 20 || l.GridW != 457 || l.GridH != 158 {
		t.Errorf("cell/grid = %v/%vx%v, want 20/457x158", l.Cell, l.GridW, l.GridH)
	}
	if l.Width != 517 || l.Height != 324 {
		t.Errorf("box = %vx%v, want 517x324", l.Width, l.Height)
	}
	if l.Radius != 4 {
		t.Errorf("radius = %v, want 4", l.Radius)
	}
}

func TestLayoutFitsWidth(t *testing.T) {
	p := Defaults()
	p.Width = 400
	l := MakeLayout(p, false, false)
	if l.Cell > 14.5 || l.Cell < 13.5 {
		t.Errorf("cell = %v, want about 14", l.Cell)
	}
	if l.Width != 400 {
		t.Errorf("width = %v, want 400", l.Width)
	}
	// Too narrow: the cell stops at the minimum and the grid is clipped.
	p.Width = 200
	l = MakeLayout(p, false, false)
	if l.Cell != p.MinCellSize {
		t.Errorf("cell = %v, want the minimum %v", l.Cell, p.MinCellSize)
	}
}

func TestLayoutIndexAt(t *testing.T) {
	l := MakeLayout(Defaults(), true, true)
	if got := l.IndexAt(l.GridX, l.GridY); got != 0 {
		t.Errorf("index at the grid's corner = %d, want 0", got)
	}
	x, y, _, _ := l.CellRect(17)
	if got := l.IndexAt(x+1, y+1); got != 17 {
		t.Errorf("index of day 17 = %d, want 17", got)
	}
	if got := l.CellIndexAt(0, 0); got != -1 {
		t.Errorf("index outside the cells = %d, want -1", got)
	}
	if got := l.IndexAt(-1000, -1000); got != 0 {
		t.Errorf("a scrub past the corner = %d, want 0", got)
	}
}

func TestColors(t *testing.T) {
	p := Colors(Defaults())
	if p.Fills[4].Light != "#ff3b30" {
		t.Errorf("top shade = %q, want the accent", p.Fills[4].Light)
	}
	if p.Fills[0] == p.Fills[4] {
		t.Errorf("empty and busy share a colour")
	}
	for i := 1; i < 5; i++ {
		if p.Fills[i] == p.Fills[i-1] {
			t.Errorf("shades %d and %d are the same", i-1, i)
		}
	}
	if p.Fills[2].Light == p.Fills[2].Dark {
		t.Errorf("a mixed shade does not adapt to the appearance")
	}
}

func TestAddDaysAcrossLeapAndDST(t *testing.T) {
	day := time.Date(2024, 2, 28, 0, 0, 0, 0, time.UTC)
	if got := AddDays(day, 1); !got.Equal(time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("leap day = %v", got)
	}
	if got := AddDays(day, 2); !got.Equal(time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("after the leap day = %v", got)
	}
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	// Across the spring forward, a day is 23 hours long.
	dst := time.Date(2024, 3, 9, 0, 0, 0, 0, loc)
	if got, want := AddDays(dst, 1), time.Date(2024, 3, 10, 0, 0, 0, 0, loc); !got.Equal(want) {
		t.Errorf("across DST = %v, want %v", got, want)
	}
	if got, want := AddDays(dst, 2), time.Date(2024, 3, 11, 0, 0, 0, 0, loc); !got.Equal(want) {
		t.Errorf("after DST = %v, want %v", got, want)
	}
}
