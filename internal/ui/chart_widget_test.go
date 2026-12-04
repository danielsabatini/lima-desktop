package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
)

func TestBuildChartSegmentsPreservesGaps(t *testing.T) {
	t0 := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	retention := 10 * time.Minute
	now := t0.Add(60 * time.Second)
	maxGap := 30 * time.Second

	points := []inventory.HistoryPoint{
		{At: t0, Value: 10, Secondary: 5, Valid: true},
		{At: t0.Add(5 * time.Second), Value: 20, Secondary: 10, Valid: true},
		{At: t0.Add(10 * time.Second), Valid: false}, // explicit gap
		{At: t0.Add(15 * time.Second), Value: 50, Secondary: 25, Valid: true},
		{At: t0.Add(20 * time.Second), Value: 60, Secondary: 30, Valid: true},
		// Jump larger than maxGap must also break the curve.
		{At: t0.Add(60 * time.Second), Value: 80, Secondary: 40, Valid: true},
	}

	segs := buildChartSegments(points, chartScale{
		now:       now,
		retention: retention,
		maxGap:    maxGap,
		yMax:      100,
		width:     100,
		height:    100,
	}, false)
	if len(segs) != 2 {
		t.Fatalf("segment count = %d, want 2 (no interpolation across gaps): %+v", len(segs), segs)
	}
	if segs[0].y1 <= segs[0].y2 {
		// In screen Y coordinates, higher value (20) has smaller Y than lower value (10).
		t.Errorf("unexpected Y direction in first segment: %+v", segs[0])
	}
}

func TestTimeSeriesChartEmptyAndPopulatedStates(t *testing.T) {
	test.NewTempApp(t)
	chart := newTimeSeriesChart()
	chart.Resize(fyne.NewSize(460, 180))

	now := time.Date(2026, 12, 3, 12, 5, 0, 0, time.UTC)
	chart.SetData(inventory.HistoryView{
		Metric:    inventory.ChartGuestCPU,
		Retention: 15 * time.Minute,
		Interval:  5 * time.Second,
		Status:    inventory.MonitorCollecting,
		Points:    []inventory.HistoryPoint{{At: now, Value: 10, Valid: true}},
	}, false, chartUnitPercent, now)

	if chart.emptyMessage.Hidden {
		t.Error("expected emptyMessage visible when fewer than 2 valid points exist")
	}

	chart.SetData(inventory.HistoryView{
		Metric:    inventory.ChartGuestStorageIO,
		Retention: 15 * time.Minute,
		Interval:  5 * time.Second,
		Status:    inventory.MonitorCurrent,
		Points: []inventory.HistoryPoint{
			{At: now.Add(-10 * time.Second), Value: 1024, Secondary: 512, Valid: true},
			{At: now.Add(-5 * time.Second), Value: 4096, Secondary: 2048, Valid: true},
			{At: now, Value: 2048, Secondary: 1024, Valid: true},
		},
	}, true, chartUnitByteRate, now)

	if !chart.emptyMessage.Hidden {
		t.Error("expected emptyMessage hidden when 3 valid points exist")
	}
	if len(chart.seriesLines) == 0 {
		t.Error("expected rendered line segments for dual-series chart")
	}
}

func TestMetricTriggerKeyboardAndClick(t *testing.T) {
	test.NewTempApp(t)
	activations := 0
	escaped := 0
	var gotOpener fyne.Focusable
	trigger := newMetricTrigger("Guest CPU", func(opener fyne.Focusable) {
		activations++
		gotOpener = opener
	}, func() {
		escaped++
	})

	if trigger.label.Text != "Guest CPU ↗" {
		t.Errorf("trigger label = %q, want %q", trigger.label.Text, "Guest CPU ↗")
	}

	test.Tap(trigger)
	trigger.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	trigger.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	trigger.TypedRune(' ')
	if activations != 4 || gotOpener != trigger {
		t.Errorf("activations=%d openerMatch=%t", activations, gotOpener == trigger)
	}

	trigger.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if escaped != 1 {
		t.Errorf("escaped = %d, want 1", escaped)
	}
}
