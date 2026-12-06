package ui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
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
	// onFocus is told when the list gains or loses the keyboard focus.
	onFocus func(focused bool)
}

// FocusGained is called when the list receives the keyboard focus.
func (l *selectableList) FocusGained() {
	l.onFocus(true)
	l.List.FocusGained()
}

// FocusLost is called when the keyboard focus leaves the list.
func (l *selectableList) FocusLost() {
	l.onFocus(false)
	l.List.FocusLost()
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
	widget *selectableList
	// focused reports that the list has the keyboard focus.
	focused   bool
	instances []lima.Instance
	selected  string
	index     int
	// describe returns the operation state of a row, and onAction receives the
	// action chosen in it.
	describe func(lima.Instance) rowState
	onAction actionHandler
	// onSelect receives the selected instance, or nil if there is none.
	onSelect func(*lima.Instance)
	// usageVisible makes the rows tall enough for the usage summary, shown
	// while host monitoring is enabled.
	usageVisible bool
	// summary counts the instances above the list.
	summary                *fyne.Container
	total, running, others *widget.Label
}

func newInstanceList(
	onSelect func(*lima.Instance),
	describe func(lima.Instance) rowState,
	onAction actionHandler,
) *instanceList {
	list := &instanceList{widget: &selectableList{}, onSelect: onSelect, describe: describe, onAction: onAction}
	list.total = detailCaptionLabel("")
	list.running = detailCaptionLabel("")
	list.running.Importance = widget.SuccessImportance
	list.others = detailCaptionLabel("")
	// Without the padding of each label, the counts read as a single line.
	list.summary = container.New(layout.NewCustomPaddedHBoxLayout(-2*theme.InnerPadding()),
		list.total, list.running, list.others)
	list.widget.onFocus = func(focused bool) {
		list.focused = focused
		list.widget.Refresh()
	}
	list.widget.Length = func() int { return len(list.instances) }
	// The list measures the height of its rows on a new row at every refresh.
	list.widget.CreateItem = func() fyne.CanvasObject { return newInstanceRow(list.usageVisible) }
	list.widget.UpdateItem = func(id widget.ListItemID, item fyne.CanvasObject) {
		if row, ok := item.(*instanceRow); ok && id < len(list.instances) {
			instance := list.instances[id]
			row.show(instance, list.describe(instance), func(action lima.Action, opener fyne.Focusable) {
				list.onAction(action, instance.Name, opener)
			})
			row.markFocus(list.focused && list.marks(id))
		}
	}
	list.widget.OnSelected = func(id widget.ListItemID) {
		list.widget.selected = true
		list.selected, list.index = list.instances[id].Name, id
		list.onSelect(&list.instances[id])
		if list.focused {
			// The bar leaves the previous row.
			list.widget.Refresh()
		}
	}
	list.widget.OnHighlighted = func(id widget.ListItemID) {
		if list.widget.byKeyboard {
			list.widget.Select(id)
		}
	}
	list.widget.ExtendBaseWidget(list.widget)
	return list
}

// marks reports whether a row carries the focus bar: the selected one or,
// before a selection, the first, which an arrow key would select.
func (l *instanceList) marks(id int) bool {
	if l.selected == "" {
		return id == 0
	}
	return l.instances[id].Name == l.selected
}

// setUsageVisible shows or hides the usage summary of the rows.
func (l *instanceList) setUsageVisible(visible bool) {
	if l.usageVisible == visible {
		l.widget.Refresh()
		return
	}
	l.usageVisible = visible
	l.widget.Refresh()
}

// showCounts writes how many instances there are, run and do not run.
func (l *instanceList) showCounts(instances []lima.Instance) {
	running := 0
	for _, instance := range instances {
		if instance.State == lima.StateRunning {
			running++
		}
	}
	setText(l.total, fmt.Sprintf("%d instances"+fieldSeparator, len(instances)))
	setText(l.running, fmt.Sprintf("%d running", running))
	setText(l.others, fmt.Sprintf(fieldSeparator+"%d stopped", len(instances)-running))
}

// show replaces the instances, keeping the selected one selected and visible.
func (l *instanceList) show(instances []lima.Instance) {
	l.showCounts(instances)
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
	// usageShown tells whether usage holds the summary of host monitoring.
	usageShown bool
	usage      inventory.InstanceUsage
}

// instanceRow is one line of the list.
type instanceRow struct {
	widget.BaseWidget
	icon      *widget.Icon
	name      *widget.Label
	machine   *widget.Label
	resources *widget.Label
	alert     *widget.Icon
	// usage shows CPU, memory and storage while host monitoring is enabled.
	usage                *fyne.Container
	cpu, memory, storage *miniUsage
	// focusBar marks the row while the list has the keyboard focus.
	focusBar *canvas.Rectangle
	// actions are the quick buttons, in the order of lifecycleActions.
	actions        []*widget.Button
	restartSurface *restartSurface
	// buttons, end and title are laid out again when the row is updated.
	buttons, end, title *fyne.Container
}

const rowButtonSize = 28

func newInstanceRow(usageVisible bool) *instanceRow {
	row := &instanceRow{
		icon:      widget.NewIcon(nil),
		name:      widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		machine:   widget.NewLabel(""),
		resources: widget.NewLabel(""),
		alert:     widget.NewIcon(theme.NewWarningThemedResource(theme.WarningIcon())),
		cpu:       newMiniUsage("CPU"),
		memory:    newMiniUsage("Memory"),
		storage:   newMiniUsage("Storage"),
	}
	row.usage = container.NewGridWithColumns(3, row.cpu.content, row.memory.content, row.storage.content)
	setVisible(row.usage, usageVisible)
	// Smaller details make the name stand out.
	row.machine.SizeName = theme.SizeNameCaptionText
	row.resources.SizeName = theme.SizeNameCaptionText
	// The space of the bar is always reserved, so that nothing moves.
	row.focusBar = canvas.NewRectangle(color.Transparent)
	row.focusBar.SetMinSize(fyne.NewSize(focusBarWidth, 0))
	row.name.Truncation = fyne.TextTruncateEllipsis
	row.machine.Truncation = fyne.TextTruncateEllipsis
	row.resources.Truncation = fyne.TextTruncateEllipsis

	// Compact icon-only buttons match the colours and order of the details bar.
	row.buttons = container.New(fixedRow{size: fyne.NewSize(rowButtonSize, rowButtonSize)})
	for _, action := range lifecycleActions {
		button := widget.NewButtonWithIcon("", actionIcon(action), nil)
		row.actions = append(row.actions, button)
		switch action {
		case lima.ActionStart:
			button.Importance = widget.SuccessImportance
			row.buttons.Add(button)
		case lima.ActionStop:
			button.Importance = widget.WarningImportance
			row.buttons.Add(button)
		case lima.ActionRestart:
			button.Importance = widget.LowImportance
			row.restartSurface = newRestartSurface(button)
			row.buttons.Add(row.restartSurface)
		}
	}
	row.end = container.NewHBox(row.alert, container.NewCenter(row.buttons))
	row.title = container.NewBorder(nil, nil, nil, row.end, row.name)
	row.ExtendBaseWidget(row)
	return row
}

// CreateRenderer builds the visual content of the row.
func (r *instanceRow) CreateRenderer() fyne.WidgetRenderer {
	// Each label has its own padding, so the lines overlap it to stay close.
	text := container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()),
		r.title, r.machine, r.resources)
	text = container.NewVBox(text, r.usage)
	content := container.NewBorder(nil, nil, container.NewCenter(r.icon), nil, text)
	// The padding keeps the buttons away from the divider.
	return widget.NewSimpleRenderer(container.NewBorder(nil, nil, r.focusBar, nil, container.NewPadded(content)))
}

const focusBarWidth = 4

// markFocus shows or hides the focus bar.
func (r *instanceRow) markFocus(marked bool) {
	r.focusBar.FillColor = color.Transparent
	if marked {
		// Read when shown, so that it follows the light or dark variant.
		r.focusBar.FillColor = theme.Color(theme.ColorNamePrimary)
	}
	r.focusBar.Refresh()
}

func (r *instanceRow) show(
	instance lima.Instance, state rowState, onAction func(lima.Action, fyne.Focusable),
) {
	r.icon.SetResource(statusIcon(instance.State))
	r.name.SetText(instance.Name)
	r.machine.SetText(string(instance.State) + fieldSeparator + describeMachine(state.system, instance))
	resources := describeResources(instance.Resources)
	if state.progress != "" {
		resources = state.progress
	}
	r.resources.SetText(resources)
	for i, action := range lifecycleActions {
		button := r.actions[i]
		button.OnTapped = func() { onAction(action, button) }
		setEnabled(button, state.allowed[action])
	}
	r.restartSurface.Refresh()
	r.showUsage(state)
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

// showUsage writes the usage summary, hidden while host monitoring is off.
func (r *instanceRow) showUsage(state rowState) {
	setVisible(r.usage, state.usageShown)
	if !state.usageShown {
		return
	}
	r.cpu.show(state.usage.CPU)
	r.memory.show(state.usage.Memory)
	r.storage.show(state.usage.Storage)
}

// fixedRow places visible controls side by side with a fixed compact size.
type fixedRow struct{ size fyne.Size }

func (f fixedRow) Layout(objects []fyne.CanvasObject, _ fyne.Size) {
	x := float32(0)
	for _, object := range objects {
		if !object.Visible() {
			continue
		}
		object.Resize(f.size)
		object.Move(fyne.NewPos(x, 0))
		x += f.size.Width + theme.Padding()
	}
}

func (f fixedRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	count := 0
	for _, object := range objects {
		if object.Visible() {
			count++
		}
	}
	if count == 0 {
		return fyne.Size{}
	}
	return fyne.NewSize(float32(count)*f.size.Width+float32(count-1)*theme.Padding(), f.size.Height)
}

// fieldSeparator divides the values written on one line, in the rows and in
// the environment bar.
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
