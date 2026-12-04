package ui

import (
	"image/color"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const usageBarHeight = 6

// usageBar is a thin, rounded progress track used by monitoring cards. Unlike
// widget.ProgressBar it shows no text and follows theme changes on Refresh.
type usageBar struct {
	widget.BaseWidget
	fraction float64
	known    bool
	warn     bool
}

func newUsageBar() *usageBar {
	b := &usageBar{}
	b.ExtendBaseWidget(b)
	return b
}

// set updates the filled fraction (clamped to 0..1); unknown values show an
// empty track, and warn paints the fill with the warning color.
func (b *usageBar) set(fraction float64, known, warn bool) {
	fraction = min(max(fraction, 0), 1)
	if b.fraction == fraction && b.known == known && b.warn == warn {
		return
	}
	b.fraction, b.known, b.warn = fraction, known, warn
	b.Refresh()
}

func (b *usageBar) CreateRenderer() fyne.WidgetRenderer {
	r := &usageBarRenderer{bar: b, track: canvas.NewRectangle(color.Transparent), fill: canvas.NewRectangle(color.Transparent)}
	r.track.CornerRadius = usageBarHeight / 2
	r.fill.CornerRadius = usageBarHeight / 2
	r.Refresh()
	return r
}

type usageBarRenderer struct {
	bar   *usageBar
	track *canvas.Rectangle
	fill  *canvas.Rectangle
	size  fyne.Size
}

func (r *usageBarRenderer) Layout(size fyne.Size) {
	r.size = size
	r.track.Move(fyne.NewPos(0, 0))
	r.track.Resize(size)
	r.fill.Move(fyne.NewPos(0, 0))
	width := float32(0)
	if r.bar.known {
		width = size.Width * float32(r.bar.fraction)
	}
	r.fill.Resize(fyne.NewSize(width, size.Height))
}

func (r *usageBarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(usageBarHeight*4, usageBarHeight)
}

func (r *usageBarRenderer) Refresh() {
	r.track.FillColor = theme.ColorForWidget(theme.ColorNameSeparator, r.bar)
	fill := theme.ColorNamePrimary
	if r.bar.warn {
		fill = theme.ColorNameWarning
	}
	r.fill.FillColor = theme.ColorForWidget(fill, r.bar)
	r.Layout(r.size)
	r.track.Refresh()
	r.fill.Refresh()
}

func (r *usageBarRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.fill}
}

func (r *usageBarRenderer) Destroy() {
	// The renderer holds no resources.
}

// usageRow shows a titled usage value aligned to the right, a usage bar and a
// secondary detail line, such as "CPU 24%" over "4 vCPUs".
type usageRow struct {
	content fyne.CanvasObject
	value   *widget.Label
	detail  *widget.Label
	bar     *usageBar
}

func newUsageRow(title fyne.CanvasObject) *usageRow {
	value := newCardValueLabel()
	detail := detailCaptionLabel("")
	bar := newUsageBar()
	pad := theme.InnerPadding()
	inset := container.New(layout.NewCustomPaddedLayout(0, 0, pad, pad), bar)
	return &usageRow{
		content: container.New(layout.NewCustomPaddedVBoxLayout(0),
			container.NewBorder(nil, nil, title, value), inset, detail),
		value:  value,
		detail: detail,
		bar:    bar,
	}
}

// show writes the row; an empty detail hides the secondary line.
func (r *usageRow) show(value, detail string, fraction float64, known, warn bool) {
	setText(r.value, value)
	setText(r.detail, detail)
	if detail == "" {
		r.detail.Hide()
	} else {
		r.detail.Show()
	}
	r.bar.set(fraction, known, warn)
}

// newRowTitle creates the bold, non-clickable title of a usage row.
func newRowTitle(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.SizeName = sizeDetailText
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

// newRowTrigger creates a usage row title that opens a history chart.
func newRowTrigger(title string, onActivate func(fyne.Focusable), onEscape func()) *metricTrigger {
	trigger := newMetricTrigger(title, onActivate, onEscape)
	trigger.sizeName = sizeDetailText
	trigger.Refresh()
	return trigger
}

// newCardValueLabel is the bold, single-line value aligned to the right of a
// usage row or a key/value row.
func newCardValueLabel() *widget.Label {
	label := widget.NewLabel(notAvailable)
	label.Selectable = true
	label.SizeName = sizeDetailText
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Alignment = fyne.TextAlignTrailing
	return label
}

// metricTile stacks a caption over a prominent value, used for the 2×2 grid of
// activity rates.
func metricTile(caption fyne.CanvasObject) (fyne.CanvasObject, *widget.Label) {
	value := widget.NewLabel(notAvailable)
	value.Selectable = true
	value.TextStyle = fyne.TextStyle{Bold: true}
	value.Wrapping = fyne.TextWrapWord
	return container.New(layout.NewCustomPaddedVBoxLayout(0), caption, value), value
}

// keyValueRow shows a caption on the left and a bold value on the right.
func keyValueRow(caption string) (fyne.CanvasObject, *widget.Label) {
	value := newCardValueLabel()
	return container.NewBorder(nil, nil, detailCaptionLabel(caption), value), value
}

// cardHeader shows an icon, a title with a subtitle and a status on the right.
func cardHeader(icon fyne.Resource, title, subtitle, status *widget.Label) fyne.CanvasObject {
	return container.NewBorder(nil, nil,
		container.NewCenter(widget.NewIcon(icon)),
		container.NewCenter(status),
		compactBox(title, subtitle),
	)
}

func newCardTitle(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.SizeName = theme.SizeNameSubHeadingText
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Truncation = fyne.TextTruncateEllipsis
	return label
}

func newCardSubtitle(text string) *widget.Label {
	label := detailCaptionLabel(text)
	label.Truncation = fyne.TextTruncateEllipsis
	return label
}

func newStatusLabel() *widget.Label {
	label := detailCaptionLabel(monitoringDisabledLabel)
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

// showStatus writes the collection status and colors it by severity.
func showStatus(label *widget.Label, status inventory.CollectionStatus, text string) {
	importance := widget.MediumImportance
	switch status {
	case inventory.MonitorCurrent:
		importance = widget.SuccessImportance
	case inventory.MonitorStale, inventory.MonitorFailed:
		importance = widget.WarningImportance
	}
	if label.Importance != importance {
		label.Importance = importance
		label.Refresh()
	}
	setText(label, text)
}

// hostPlatformName names the operating system and architecture of this computer.
func hostPlatformName() string {
	name := runtime.GOOS
	switch runtime.GOOS {
	case "linux":
		name = "Linux"
	case "darwin":
		name = "macOS"
	case "windows":
		name = "Windows"
	}
	return name + " · " + strings.ToUpper(runtime.GOARCH)
}

// usageFraction converts a percentage into a bar fraction.
func usageFraction(percent float64) float64 {
	return percent / 100
}
