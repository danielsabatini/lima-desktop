package ui

import (
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

type chartUnitKind int

const (
	chartUnitPercent chartUnitKind = iota
	chartUnitByteRate
	chartUnitBitRate
	chartUnitBytes
)

const (
	chartMinWidth     float32 = 440
	chartMinHeight    float32 = 175
	chartLeftMargin   float32 = 76
	chartRightMargin  float32 = 12
	chartTopMargin    float32 = 10
	chartBottomMargin float32 = 24
	chartDashLength   float64 = 6
	chartDashGap      float64 = 4
)

type chartSegment struct {
	x1, y1, x2, y2 float32
}

// timeSeriesChart renders one or two bounded metric series on native Fyne
// canvas primitives, breaking lines at gaps without interpolating missing data.
type timeSeriesChart struct {
	widget.BaseWidget

	view     inventory.HistoryView
	dual     bool
	unitKind chartUnitKind
	now      time.Time

	background   *canvas.Rectangle
	border       *canvas.Rectangle
	gridLines    [3]*canvas.Line
	yLabels      [3]*canvas.Text
	xLabels      [3]*canvas.Text
	emptyMessage *canvas.Text
	seriesLines  []fyne.CanvasObject
}

func newTimeSeriesChart() *timeSeriesChart {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	border := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	border.StrokeWidth = 1
	border.StrokeColor = theme.Color(theme.ColorNameSeparator)

	c := &timeSeriesChart{
		background:   bg,
		border:       border,
		emptyMessage: canvas.NewText("", theme.Color(theme.ColorNameDisabled)),
	}
	c.emptyMessage.Alignment = fyne.TextAlignCenter
	c.emptyMessage.TextSize = theme.Size(theme.SizeNameCaptionText)
	for i := range c.gridLines {
		c.gridLines[i] = canvas.NewLine(theme.Color(theme.ColorNameSeparator))
		c.yLabels[i] = newAxisLabel(fyne.TextAlignTrailing)
		c.xLabels[i] = newAxisLabel(fyne.TextAlignCenter)
	}
	c.xLabels[0].Alignment = fyne.TextAlignLeading
	c.xLabels[2].Alignment = fyne.TextAlignTrailing
	c.ExtendBaseWidget(c)
	return c
}

func newAxisLabel(align fyne.TextAlign) *canvas.Text {
	t := canvas.NewText("", theme.Color(theme.ColorNameForeground))
	t.TextSize = max(9, theme.Size(theme.SizeNameCaptionText)-2)
	t.Alignment = align
	return t
}

func (c *timeSeriesChart) SetData(view inventory.HistoryView, dual bool, unitKind chartUnitKind, now time.Time) {
	c.view = view
	c.dual = dual
	c.unitKind = unitKind
	c.now = now
	c.Refresh()
}

func (c *timeSeriesChart) CreateRenderer() fyne.WidgetRenderer {
	return &timeSeriesChartRenderer{chart: c}
}

func (c *timeSeriesChart) rebuildObjects(size fyne.Size) {
	plot := c.plotBounds(size)
	c.layoutChrome(size, plot)

	yMax := c.scaleMax()
	c.updateAxisLabels(yMax, plot)

	validCount := countValidPoints(c.view.Points)
	if validCount < 2 {
		c.seriesLines = nil
		c.emptyMessage.Text = emptyChartText(c.view)
		c.emptyMessage.Show()
		msgSize := c.emptyMessage.MinSize()
		c.emptyMessage.Move(fyne.NewPos(
			plot.Pos.X+(plot.Size.Width-msgSize.Width)/2,
			plot.Pos.Y+(plot.Size.Height-msgSize.Height)/2,
		))
		c.emptyMessage.Resize(msgSize)
		return
	}
	c.emptyMessage.Hide()

	maxGap := inventory.MaxGapForInterval(c.view.Interval)
	retention := max(c.view.Retention, time.Minute)
	scale := chartScale{
		now:       c.now,
		retention: retention,
		maxGap:    maxGap,
		yMax:      yMax,
		width:     plot.Size.Width,
		height:    plot.Size.Height,
	}
	primarySegs := buildChartSegments(c.view.Points, scale, false)
	lines := make([]fyne.CanvasObject, 0, len(primarySegs)*2)
	primaryColor := theme.Color(theme.ColorNamePrimary)
	for _, seg := range primarySegs {
		lines = append(lines, newPlotLine(plot.Pos, seg, primaryColor))
	}
	if c.dual {
		secondarySegs := buildChartSegments(c.view.Points, scale, true)
		secondaryColor := theme.Color(theme.ColorNameWarning)
		for _, seg := range secondarySegs {
			lines = appendDashedLine(lines, plot.Pos, seg, secondaryColor)
		}
	}
	c.seriesLines = lines
}

type plotArea struct {
	Pos  fyne.Position
	Size fyne.Size
}

func (c *timeSeriesChart) plotBounds(size fyne.Size) plotArea {
	w := max(size.Width-chartLeftMargin-chartRightMargin, 20)
	h := max(size.Height-chartTopMargin-chartBottomMargin, 20)
	return plotArea{
		Pos:  fyne.NewPos(chartLeftMargin, chartTopMargin),
		Size: fyne.NewSize(w, h),
	}
}

func (c *timeSeriesChart) layoutChrome(size fyne.Size, plot plotArea) {
	c.background.FillColor = theme.Color(theme.ColorNameInputBackground)
	c.background.Move(fyne.NewPos(0, 0))
	c.background.Resize(size)

	c.border.FillColor = theme.Color(theme.ColorNameInputBackground)
	c.border.StrokeColor = theme.Color(theme.ColorNameSeparator)
	c.border.Move(plot.Pos)
	c.border.Resize(plot.Size)

	sep := theme.Color(theme.ColorNameSeparator)
	for i := range c.gridLines {
		y := plot.Pos.Y + float32(i)*plot.Size.Height/2
		c.gridLines[i].StrokeColor = sep
		c.gridLines[i].Position1 = fyne.NewPos(plot.Pos.X, y)
		c.gridLines[i].Position2 = fyne.NewPos(plot.Pos.X+plot.Size.Width, y)
	}
	c.emptyMessage.Color = theme.Color(theme.ColorNameDisabled)
}

func (c *timeSeriesChart) updateAxisLabels(yMax float64, plot plotArea) {
	fg := theme.Color(theme.ColorNameForeground)
	yValues := [3]float64{yMax, yMax / 2, 0}
	for i := range c.yLabels {
		c.yLabels[i].Color = fg
		c.yLabels[i].Text = c.formatScaleValue(yValues[i])
		ls := c.yLabels[i].MinSize()
		y := plot.Pos.Y + float32(i)*plot.Size.Height/2 - ls.Height/2
		c.yLabels[i].Move(fyne.NewPos(chartLeftMargin-ls.Width-6, max(0, y)))
		c.yLabels[i].Resize(ls)
	}

	retention := max(c.view.Retention, time.Minute)
	times := [3]time.Time{c.now.Add(-retention), c.now.Add(-retention / 2), c.now}
	for i := range c.xLabels {
		c.xLabels[i].Color = fg
		c.xLabels[i].Text = times[i].Local().Format(monitoringTimeFormat)
		ls := c.xLabels[i].MinSize()
		var x float32
		switch i {
		case 0:
			x = plot.Pos.X
		case 1:
			x = plot.Pos.X + (plot.Size.Width-ls.Width)/2
		default:
			x = plot.Pos.X + plot.Size.Width - ls.Width
		}
		c.xLabels[i].Move(fyne.NewPos(x, plot.Pos.Y+plot.Size.Height+4))
		c.xLabels[i].Resize(ls)
	}
}

func (c *timeSeriesChart) scaleMax() float64 {
	if c.unitKind == chartUnitPercent {
		return 100
	}
	peak := 0.0
	for _, p := range c.view.Points {
		if !p.Valid {
			continue
		}
		peak = max(peak, p.Value)
		if c.dual {
			peak = max(peak, p.Secondary)
		}
	}
	if peak <= 0 {
		return 1024
	}
	return niceUpperBound(peak * 1.15)
}

func niceUpperBound(v float64) float64 {
	if v <= 1 {
		return 1
	}
	exp := math.Pow(10, math.Floor(math.Log10(v)))
	norm := v / exp
	switch {
	case norm <= 1:
		return exp
	case norm <= 2:
		return 2 * exp
	case norm <= 5:
		return 5 * exp
	default:
		return 10 * exp
	}
}

func (c *timeSeriesChart) formatScaleValue(v float64) string {
	switch c.unitKind {
	case chartUnitPercent:
		return FormatPercent(v)
	case chartUnitByteRate:
		return FormatByteRate(v)
	case chartUnitBitRate:
		return FormatBitRate(v)
	case chartUnitBytes:
		return FormatIECBytes(uint64(max(0, v)))
	default:
		return FormatPercent(v)
	}
}

func emptyChartText(view inventory.HistoryView) string {
	if view.Status == inventory.MonitorDisabled && !view.HistoricalOnly {
		return "Monitoring is disabled and no retained history is available."
	}
	return "Collecting samples… At least two samples are needed to plot."
}

func countValidPoints(points []inventory.HistoryPoint) int {
	count := 0
	for _, p := range points {
		if p.Valid {
			count++
		}
	}
	return count
}

type chartScale struct {
	now       time.Time
	retention time.Duration
	maxGap    time.Duration
	yMax      float64
	width     float32
	height    float32
}

func buildChartSegments(points []inventory.HistoryPoint, scale chartScale, secondary bool) []chartSegment {
	if len(points) < 2 || scale.yMax <= 0 || scale.retention <= 0 {
		return nil
	}
	start := scale.now.Add(-scale.retention)
	span := scale.retention.Seconds()
	var segs []chartSegment
	for i := 1; i < len(points); i++ {
		prev, curr := points[i-1], points[i]
		if !prev.Valid || !curr.Valid || curr.At.Sub(prev.At) > scale.maxGap || curr.At.Before(start) {
			continue
		}
		v1, v2 := pointValue(prev, secondary), pointValue(curr, secondary)
		x1 := clampRatio(prev.At.Sub(start).Seconds()/span) * scale.width
		x2 := clampRatio(curr.At.Sub(start).Seconds()/span) * scale.width
		y1 := scale.height - clampRatio(v1/scale.yMax)*scale.height
		y2 := scale.height - clampRatio(v2/scale.yMax)*scale.height
		segs = append(segs, chartSegment{x1: x1, y1: y1, x2: x2, y2: y2})
	}
	return segs
}

func pointValue(p inventory.HistoryPoint, secondary bool) float64 {
	if secondary {
		return p.Secondary
	}
	return p.Value
}

func clampRatio(r float64) float32 {
	return float32(max(0, min(1, r)))
}

func newPlotLine(origin fyne.Position, seg chartSegment, col interface{ RGBA() (r, g, b, a uint32) }) *canvas.Line {
	line := canvas.NewLine(col)
	line.StrokeWidth = 2
	line.Position1 = fyne.NewPos(origin.X+seg.x1, origin.Y+seg.y1)
	line.Position2 = fyne.NewPos(origin.X+seg.x2, origin.Y+seg.y2)
	return line
}

func appendDashedLine(dst []fyne.CanvasObject, origin fyne.Position, seg chartSegment, col interface{ RGBA() (r, g, b, a uint32) }) []fyne.CanvasObject {
	dx, dy := float64(seg.x2-seg.x1), float64(seg.y2-seg.y1)
	length := math.Hypot(dx, dy)
	if length <= chartDashLength {
		return append(dst, newPlotLine(origin, seg, col))
	}
	step := chartDashLength + chartDashGap
	for dist := 0.0; dist < length; dist += step {
		t1 := dist / length
		t2 := min(1.0, (dist+chartDashLength)/length)
		part := chartSegment{
			x1: seg.x1 + float32(dx*t1),
			y1: seg.y1 + float32(dy*t1),
			x2: seg.x1 + float32(dx*t2),
			y2: seg.y1 + float32(dy*t2),
		}
		dst = append(dst, newPlotLine(origin, part, col))
	}
	return dst
}

type timeSeriesChartRenderer struct {
	chart *timeSeriesChart
}

func (r *timeSeriesChartRenderer) Layout(size fyne.Size) {
	r.chart.rebuildObjects(size)
}

func (r *timeSeriesChartRenderer) MinSize() fyne.Size {
	return fyne.NewSize(chartMinWidth, chartMinHeight)
}

func (r *timeSeriesChartRenderer) Refresh() {
	r.chart.rebuildObjects(r.chart.Size())
	canvas.Refresh(r.chart)
}

func (r *timeSeriesChartRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 11+len(r.chart.seriesLines))
	objs = append(objs, r.chart.background, r.chart.border)
	for i := range r.chart.gridLines {
		objs = append(objs, r.chart.gridLines[i], r.chart.yLabels[i], r.chart.xLabels[i])
	}
	objs = append(objs, r.chart.seriesLines...)
	objs = append(objs, r.chart.emptyMessage)
	return objs
}

func (r *timeSeriesChartRenderer) Destroy() {
	// No external resources.
}
