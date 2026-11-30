package ui

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

// selectableList is a list in which the arrow keys move the selection. The list
// of Fyne only moves a highlight and needs the space bar to select.
type selectableList struct {
	widget.List
	// byKeyboard distinguishes a highlight moved by a key from one caused by the
	// mouse passing over a row.
	byKeyboard bool
	selected   bool
}

// TypedKey handles a key while the list has the focus.
func (l *selectableList) TypedKey(event *fyne.KeyEvent) {
	arrow := event.Name == fyne.KeyUp || event.Name == fyne.KeyDown
	if arrow && !l.selected {
		l.Select(0)
		return
	}
	l.byKeyboard = arrow
	l.List.TypedKey(event)
	l.byKeyboard = false
}

// instanceList shows the instances and keeps the selection by name.
type instanceList struct {
	widget    *selectableList
	instances []lima.Instance
	selected  string
	// onSelect receives the selected instance, or nil if there is none.
	onSelect func(*lima.Instance)
}

func newInstanceList(onSelect func(*lima.Instance)) *instanceList {
	list := &instanceList{widget: &selectableList{}, onSelect: onSelect}
	list.widget.Length = func() int { return len(list.instances) }
	list.widget.CreateItem = func() fyne.CanvasObject { return newInstanceRow() }
	list.widget.UpdateItem = func(id widget.ListItemID, item fyne.CanvasObject) {
		if row, ok := item.(*instanceRow); ok && id < len(list.instances) {
			row.show(list.instances[id])
		}
	}
	list.widget.OnSelected = func(id widget.ListItemID) {
		list.widget.selected = true
		list.selected = list.instances[id].Name
		list.onSelect(&list.instances[id])
	}
	list.widget.OnHighlighted = func(id widget.ListItemID) {
		if list.widget.byKeyboard {
			list.widget.Select(id)
		}
	}
	list.widget.ExtendBaseWidget(list.widget)
	return list
}

// show replaces the instances, keeping the selected one selected and visible.
func (l *instanceList) show(instances []lima.Instance) {
	name := l.selected
	// The selection of the widget is a row number, which may now hold another
	// instance, so it is cleared and made again.
	l.widget.UnselectAll()
	l.widget.selected = false
	l.selected = ""
	l.instances = instances
	l.widget.Refresh()

	index := slices.IndexFunc(instances, func(i lima.Instance) bool { return i.Name == name })
	if name == "" || index < 0 {
		l.onSelect(nil)
		return
	}
	l.widget.Select(index)
}

// instanceRow is one line of the list.
type instanceRow struct {
	widget.BaseWidget
	icon      *widget.Icon
	status    *widget.Label
	name      *widget.Label
	machine   *widget.Label
	resources *widget.Label
	alert     *widget.Icon
}

func newInstanceRow() *instanceRow {
	row := &instanceRow{
		icon:      widget.NewIcon(nil),
		status:    widget.NewLabel(string(lima.StateUninitialized)),
		name:      widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		machine:   widget.NewLabel(""),
		resources: widget.NewLabel(""),
		alert:     widget.NewIcon(theme.NewWarningThemedResource(theme.WarningIcon())),
	}
	row.name.Truncation = fyne.TextTruncateEllipsis
	row.machine.Truncation = fyne.TextTruncateEllipsis
	row.resources.Truncation = fyne.TextTruncateEllipsis
	row.ExtendBaseWidget(row)
	return row
}

// CreateRenderer builds the visual content of the row.
func (r *instanceRow) CreateRenderer() fyne.WidgetRenderer {
	title := container.NewBorder(nil, nil, nil, container.NewHBox(r.alert, r.status), r.name)
	text := container.NewVBox(title, r.machine, r.resources)
	return widget.NewSimpleRenderer(container.NewBorder(nil, nil, container.NewCenter(r.icon), nil, text))
}

func (r *instanceRow) show(instance lima.Instance) {
	r.icon.SetResource(statusIcon(instance.State))
	r.status.SetText(string(instance.State))
	r.name.SetText(instance.Name)
	r.machine.SetText(describeMachine(instance))
	r.resources.SetText(describeResources(instance.Resources))
	// The alert marks problems reported by Lima and names that cannot be managed.
	if len(instance.Errors) > 0 || lima.ValidateName(instance.Name) != nil {
		r.alert.Show()
	} else {
		r.alert.Hide()
	}
}

// describeMachine and describeResources name what is not available.
func describeMachine(instance lima.Instance) string {
	return orNotAvailable(instance.VMType) + " · " + orNotAvailable(instance.Arch)
}

func describeResources(resources lima.Resources) string {
	return strings.Join([]string{
		FormatCPUs(resources.CPUs) + " CPU",
		FormatGiB(resources.Memory) + " memory",
		FormatGiB(resources.Disk) + " disk",
	}, " · ")
}

func orNotAvailable(value string) string {
	if value == "" {
		return notAvailable
	}
	return value
}
