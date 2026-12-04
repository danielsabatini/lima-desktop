package ui

import (
	"fmt"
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

// noUsage stands for a usage that is not known, such as on a stopped instance.
const noUsage = "—"

// usageLevel tells how high a usage is, which the bar shows with its color.
type usageLevel int

const (
	usageNormal usageLevel = iota
	usageWarning
	usageCritical
)

// usageLevelFor returns the level of a percentage: warning from 80% and
// critical from 90%.
func usageLevelFor(percent float64) usageLevel {
	switch {
	case percent >= 90:
		return usageCritical
	case percent >= 80:
		return usageWarning
	default:
		return usageNormal
	}
}

// usageBar is a thin, rounded progress track used by monitoring cards. Unlike
// widget.ProgressBar it shows no text and follows theme changes on Refresh.
type usageBar struct {
	widget.BaseWidget
	fraction float64
	known    bool
	level    usageLevel
}

func newUsageBar() *usageBar {
	b := &usageBar{}
	b.ExtendBaseWidget(b)
	return b
}

// set updates the filled fraction (clamped to 0..1); unknown values show an
// empty track, and the level chooses the color of the fill.
func (b *usageBar) set(fraction float64, known bool, level usageLevel) {
	fraction = min(max(fraction, 0), 1)
	if b.fraction == fraction && b.known == known && b.level == level {
		return
	}
	b.fraction, b.known, b.level = fraction, known, level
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
	switch r.bar.level {
	case usageWarning:
		fill = theme.ColorNameWarning
	case usageCritical:
		fill = theme.ColorNameError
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
func (r *usageRow) show(value, detail string, fraction float64, known bool) {
	setText(r.value, value)
	setText(r.detail, detail)
	if detail == "" {
		r.detail.Hide()
	} else {
		r.detail.Show()
	}
	r.bar.set(fraction, known, usageNormal)
}

// newRowTitle creates the bold, non-clickable title of a usage row.
func newRowTitle(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.SizeName = sizeDetailText
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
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

// miniUsage is a compact usage for the instance list: a caption, a
// percentage on the right and a bar below.
type miniUsage struct {
	content fyne.CanvasObject
	value   *widget.Label
	bar     *usageBar
}

func newMiniUsage(caption string) *miniUsage {
	value := detailCaptionLabel(noUsage)
	value.TextStyle = fyne.TextStyle{Bold: true}
	value.Alignment = fyne.TextAlignTrailing
	bar := newUsageBar()
	pad := theme.InnerPadding()
	return &miniUsage{
		content: container.New(layout.NewCustomPaddedVBoxLayout(0),
			container.NewBorder(nil, nil, detailCaptionLabel(caption), value),
			container.New(layout.NewCustomPaddedLayout(0, 0, pad, pad), bar)),
		value: value,
		bar:   bar,
	}
}

// show writes a whole percentage, or noUsage with an empty bar.
func (m *miniUsage) show(percent inventory.MetricPercent) {
	if !percent.Known {
		setText(m.value, noUsage)
		m.bar.set(0, false, usageNormal)
		return
	}
	setText(m.value, fmt.Sprintf("%.0f%%", percent.Value))
	m.bar.set(usageFraction(percent.Value), true, usageLevelFor(percent.Value))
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

// addRateGrid appends the 2×2 grid of disk and network rates to box and
// returns its value labels.
func addRateGrid(box *fyne.Container) (diskRead, diskWrite, netRX, netTX *widget.Label) {
	readTile, diskRead := metricTile(detailCaptionLabel("Disk read"))
	writeTile, diskWrite := metricTile(detailCaptionLabel("Disk write"))
	rxTile, netRX := metricTile(detailCaptionLabel("Network RX"))
	txTile, netTX := metricTile(detailCaptionLabel("Network TX"))
	box.Add(container.NewGridWithColumns(2, readTile, writeTile, rxTile, txTile))
	return diskRead, diskWrite, netRX, netTX
}

// openSettingsLabel names the button that leads from a monitoring screen to
// Settings, where monitoring is enabled.
const openSettingsLabel = "Open Settings"

// newDisabledNote tells that a kind of monitoring is disabled, with a button
// that opens its settings. It is placed at the end of a monitoring screen.
func newDisabledNote(text string, onOpenSettings func()) *fyne.Container {
	button := widget.NewButton(openSettingsLabel, onOpenSettings)
	// The button lines up with the text of the note, which has inner padding.
	pad := theme.InnerPadding()
	return container.NewVBox(wrappedCaption(text),
		container.New(layout.NewCustomPaddedLayout(0, pad, pad, 0), container.NewHBox(button)))
}

// keyValueRow shows a caption on the left and a bold value on the right.
func keyValueRow(caption string) (fyne.CanvasObject, *widget.Label) {
	value := newCardValueLabel()
	return container.NewBorder(nil, nil, detailCaptionLabel(caption), value), value
}

// cardHeader shows an icon, a title with a subtitle and, when given, a state
// on the right.
func cardHeader(icon fyne.Resource, title, subtitle, state *widget.Label) fyne.CanvasObject {
	var right fyne.CanvasObject
	if state != nil {
		right = container.NewCenter(state)
	}
	return container.NewBorder(nil, nil,
		container.NewCenter(widget.NewIcon(icon)),
		right,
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
	label := detailCaptionLabel("")
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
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
