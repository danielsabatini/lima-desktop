package ui

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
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
	index     int
	// describe returns the operation state of a row, and onAction receives the
	// action chosen in it.
	describe func(lima.Instance) rowState
	onAction actionHandler
	// onSelect receives the selected instance, or nil if there is none.
	onSelect func(*lima.Instance)
}

func newInstanceList(
	onSelect func(*lima.Instance),
	describe func(lima.Instance) rowState,
	onAction actionHandler,
) *instanceList {
	list := &instanceList{widget: &selectableList{}, onSelect: onSelect, describe: describe, onAction: onAction}
	list.widget.Length = func() int { return len(list.instances) }
	list.widget.CreateItem = func() fyne.CanvasObject { return newInstanceRow() }
	list.widget.UpdateItem = func(id widget.ListItemID, item fyne.CanvasObject) {
		if row, ok := item.(*instanceRow); ok && id < len(list.instances) {
			instance := list.instances[id]
			row.show(instance, list.describe(instance), func(action lima.Action, opener fyne.Focusable) {
				list.onAction(action, instance.Name, opener)
			})
		}
	}
	list.widget.OnSelected = func(id widget.ListItemID) {
		list.widget.selected = true
		list.selected, list.index = list.instances[id].Name, id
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
	index := slices.IndexFunc(instances, func(i lima.Instance) bool { return i.Name == name })
	l.instances = instances
	if name != "" && index >= 0 && index == l.index {
		// The row did not move: selecting it again would scroll the list.
		l.widget.Refresh()
		l.onSelect(&l.instances[index])
		return
	}

	// The selection of the widget is a row number, which may now hold another
	// instance, so it is cleared and made again.
	l.widget.UnselectAll()
	l.widget.selected = false
	l.selected = ""
	l.widget.Refresh()
	if name == "" || index < 0 {
		l.onSelect(nil)
		return
	}
	l.widget.Select(index)
}

// rowState is what a row shows besides the instance itself.
type rowState struct {
	// progress describes an active operation, or is empty.
	progress string
	allowed  map[lima.Action]bool
	// system is the guest operating system to show.
	system string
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
	// actions are the quick buttons, in the order of lifecycleActions.
	actions []*widget.Button
	// buttons, end and title are laid out again when the buttons change.
	buttons, end, title *fyne.Container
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
	// Every button exists from the start, so that the list measures rows with them.
	for _, action := range lifecycleActions {
		row.actions = append(row.actions, widget.NewButton(string(action), nil))
	}
	row.buttons = container.NewHBox()
	for _, button := range row.actions {
		row.buttons.Add(button)
	}
	row.end = container.NewHBox(row.alert, row.status, row.buttons)
	row.title = container.NewBorder(nil, nil, nil, row.end, row.name)
	row.ExtendBaseWidget(row)
	return row
}

// CreateRenderer builds the visual content of the row.
func (r *instanceRow) CreateRenderer() fyne.WidgetRenderer {
	// Each label has its own padding, so the lines overlap it to stay close.
	text := container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()),
		r.title, r.machine, r.resources)
	content := container.NewBorder(nil, nil, container.NewCenter(r.icon), nil, text)
	// The padding keeps the buttons away from the divider.
	return widget.NewSimpleRenderer(container.NewPadded(content))
}

func (r *instanceRow) show(
	instance lima.Instance, state rowState, onAction func(lima.Action, fyne.Focusable),
) {
	r.icon.SetResource(statusIcon(instance.State))
	r.status.SetText(string(instance.State))
	r.name.SetText(instance.Name)
	r.machine.SetText(describeMachine(state.system, instance))
	resources := describeResources(instance.Resources)
	if state.progress != "" {
		resources = state.progress
	}
	r.resources.SetText(resources)
	for i, action := range lifecycleActions {
		button := r.actions[i]
		button.OnTapped = func() { onAction(action, button) }
		setVisible(button, offeredInRow(action, instance.State))
		setEnabled(button, state.allowed[action])
	}
	// The alert marks problems reported by Lima and names that cannot be managed.
	if len(instance.Errors) > 0 || lima.ValidateName(instance.Name) != nil {
		r.alert.Show()
	} else {
		r.alert.Hide()
	}
	// A reused row keeps the layout of what it showed before. The inner
	// containers go first, so that the outer ones see their new sizes.
	r.buttons.Refresh()
	r.end.Refresh()
	r.title.Refresh()
}

// offeredInRow reports the quick actions of a state: Start, or Stop and Restart.
// Deletion is never offered in the list.
func offeredInRow(action lima.Action, state lima.State) bool {
	if action == lima.ActionStart {
		return state == lima.StateStopped || state == lima.StateBroken
	}
	return state == lima.StateRunning
}

// fieldSeparator divides the values written on one line of a row.
const fieldSeparator = " | "

// describeMachine and describeResources name what is not available.
func describeMachine(system string, instance lima.Instance) string {
	return strings.Join([]string{
		orNotAvailable(system), orNotAvailable(instance.VMType), orNotAvailable(instance.Arch),
	}, fieldSeparator)
}

func describeResources(resources lima.Resources) string {
	return strings.Join([]string{
		FormatCPUs(resources.CPUs) + " CPU",
		FormatGiB(resources.Memory) + " memory",
		FormatGiB(resources.Disk) + " disk",
	}, fieldSeparator)
}

func orNotAvailable(value string) string {
	if value == "" {
		return notAvailable
	}
	return value
}
