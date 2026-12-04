package ui

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// detailTab is a tab of the configuration frame of the details panel.
type detailTab int

const (
	tabOverview detailTab = iota
	tabStorage
	tabNetwork
	tabMonitoring
	tabCount
)

const (
	overviewLabel   = "Overview"
	storageLabel    = "Storage"
	networkLabel    = "Network"
	monitoringLabel = "Monitoring"
	tabMarkHeight   = 2
)

// detailTabs switches the configuration frame between its parts. The tabs of
// Fyne cannot be reached with the keyboard, so these are buttons. The chosen tab
// lasts as long as the window.
type detailTabs struct {
	selected detailTab
	buttons  [tabCount]*keyButton
	// marks underline the current tab, which colour alone would not tell.
	marks [tabCount]*tabMark
	parts [tabCount]fyne.CanvasObject
	// bar is the row of tabs, and body shows the part of the current one.
	bar, body *fyne.Container
}

// newDetailTabs builds the tabs. The frame always has the height of the
// overview, so that nothing moves when the tab changes: the others must scroll.
func newDetailTabs(overview, storage, network, monitoring fyne.CanvasObject) *detailTabs {
	t := &detailTabs{parts: [tabCount]fyne.CanvasObject{overview, storage, network, monitoring}}
	t.bar = container.NewHBox()
	for i, label := range []string{overviewLabel, storageLabel, networkLabel, monitoringLabel} {
		tab := detailTab(i)
		button := newKeyButton(label, nil, func() { t.selectTab(tab) }, func() {
			// There is nothing for Escape to cancel outside a dialog.
		})
		button.Importance = widget.LowImportance
		t.buttons[i] = button
		t.marks[i] = newTabMark()
		t.bar.Add(container.New(layout.NewCustomPaddedVBoxLayout(0), button, t.marks[i]))
	}
	t.body = container.New(heightOf{reference: overview}, overview, storage, network, monitoring)
	t.selectTab(tabOverview)
	return t
}

func (t *detailTabs) button(tab detailTab) *keyButton {
	return t.buttons[tab]
}

func (t *detailTabs) selectTab(tab detailTab) {
	t.selected = tab
	for i := range t.parts {
		current := detailTab(i) == tab
		setVisible(t.parts[i], current)
		t.marks[i].set(current)
	}
	t.body.Refresh()
}

// countStorage writes how many disks the instance has, the root disk included,
// in the title of the storage tab, so that they are known without opening it.
// Zero, for what is unknown, shows no number.
func (t *detailTabs) countStorage(disks int) {
	t.count(tabStorage, storageLabel, disks)
}

// countNetworks does the same with the interfaces of the network tab, eth0
// included.
func (t *detailTabs) countNetworks(networks int) {
	t.count(tabNetwork, networkLabel, networks)
}

func (t *detailTabs) count(tab detailTab, label string, count int) {
	if count > 0 {
		label += " (" + strconv.Itoa(count) + ")"
	}
	if button := t.buttons[tab]; button.Text != label {
		button.SetText(label)
		t.bar.Refresh()
	}
}

// heightOf places every object over the whole area, whose size is that of the
// reference even while it is hidden: a stack ignores hidden objects.
type heightOf struct {
	reference fyne.CanvasObject
}

func (h heightOf) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, object := range objects {
		object.Move(fyne.NewPos(0, 0))
		object.Resize(size)
	}
}

func (h heightOf) MinSize([]fyne.CanvasObject) fyne.Size {
	return h.reference.MinSize()
}

// tabMark is the line under the current tab. It follows theme changes.
type tabMark struct {
	widget.BaseWidget
	selected bool
}

func newTabMark() *tabMark {
	mark := &tabMark{}
	mark.ExtendBaseWidget(mark)
	return mark
}

func (m *tabMark) set(selected bool) {
	m.selected = selected
	m.Refresh()
}

func (m *tabMark) CreateRenderer() fyne.WidgetRenderer {
	line := canvas.NewRectangle(m.color())
	return &tabMarkRenderer{mark: m, line: line}
}

func (m *tabMark) color() color.Color {
	if m.selected {
		return theme.Color(theme.ColorNamePrimary)
	}
	return color.Transparent
}

type tabMarkRenderer struct {
	mark *tabMark
	line *canvas.Rectangle
}

func (r *tabMarkRenderer) Layout(size fyne.Size) { r.line.Resize(size) }

func (r *tabMarkRenderer) MinSize() fyne.Size { return fyne.NewSize(0, tabMarkHeight) }

func (r *tabMarkRenderer) Refresh() {
	r.line.FillColor = r.mark.color()
	r.line.Refresh()
}

func (r *tabMarkRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.line} }

func (r *tabMarkRenderer) Destroy() {
	// No external resources.
}
