package ui

import (
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	activityTitle = "Activity"
	noActivity    = "No activity yet"
	timeLayout    = "15:04:05"
)

// activityPanel lists the operations requested during this session, at the
// bottom of the window. It can be collapsed to one line.
type activityPanel struct {
	open       bool
	toggle     *widget.Button
	summary    *widget.Label
	envSummary *widget.Label
	// body holds the divider, the column titles and the items.
	handle *resizeHandle
	top    *fyne.Container
	titles fyne.CanvasObject
	scroll *container.Scroll
	rows   *fyne.Container
	empty  *widget.Label
	byID   map[uint64]*activityRow
	// history and now are what was last shown.
	history []inventory.Operation
	now     time.Time
	content *fyne.Container
	// height is the one chosen by the user, or zero for the default.
	height float32
	// item is the height of an item, measured once.
	item        float32
	preferences fyne.Preferences
	onDetails   func(inventory.Operation, fyne.Focusable)
	// onResize places the window again.
	onResize func()
}

func newActivityPanel(preferences fyne.Preferences, onDetails func(inventory.Operation, fyne.Focusable)) *activityPanel {
	panel := &activityPanel{
		summary:     widget.NewLabel(noActivity),
		envSummary:  captionLabel(""),
		empty:       widget.NewLabel(noActivity),
		rows:        container.NewVBox(),
		byID:        map[uint64]*activityRow{},
		preferences: preferences,
		onDetails:   onDetails,
		onResize: func() {
			// The panel is not part of a window yet.
		},
	}
	panel.summary.Truncation = fyne.TextTruncateEllipsis
	panel.envSummary.Importance = widget.LowImportance
	panel.toggle = widget.NewButtonWithIcon(activityTitle, theme.MenuExpandIcon(), panel.userToggle)
	panel.toggle.Importance = widget.LowImportance
	panel.handle = newResizeHandle(panel.resize, panel.storeHeight)
	panel.titles = newActivityColumns(
		boldCaption("Time"), boldCaption("Type"), boldCaption("Name"), boldCaption("Action"),
		boldCaption("Status"), boldCaption("Duration"), captionLabel(""),
	)
	panel.scroll = container.NewVScroll(container.NewStack(panel.rows))
	panel.top = container.NewVBox()
	panel.content = container.NewBorder(panel.top, nil, nil, nil, container.NewStack(panel.scroll, panel.empty))
	panel.item = itemHeight()
	panel.restore()
	panel.arrange()
	return panel
}

func boldCaption(text string) *widget.Label {
	label := captionLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func (p *activityPanel) userToggle() {
	p.setOpen(!p.open)
	p.preferences.SetBool(activityOpenPreference, p.open)
}

// reveal opens the area for something the user should see, without changing the
// stored choice.
func (p *activityPanel) reveal() {
	if !p.open {
		p.setOpen(true)
	}
}

func (p *activityPanel) setOpen(open bool) {
	p.open = open
	p.arrange()
	p.onResize()
}

// setEnvironment shows the subtle Lima version, host and directory on the right
// side of the Activity header.
func (p *activityPanel) setEnvironment(text string) {
	setText(p.envSummary, text)
	p.top.Refresh()
}

// arrange shows the parts of the open or collapsed area.
func (p *activityPanel) arrange() {
	env := container.New(layout.NewCustomPaddedLayout(0, 0, 0, theme.Padding()), container.NewCenter(p.envSummary))
	header := container.NewBorder(nil, nil, p.toggle, env, p.summary)
	body := p.content.Objects[0]
	if p.open {
		p.toggle.SetIcon(theme.MenuDropDownIcon())
		p.top.Objects = []fyne.CanvasObject{p.handle, header, p.titles}
		body.Show()
	} else {
		p.toggle.SetIcon(theme.MenuExpandIcon())
		p.top.Objects = []fyne.CanvasObject{widget.NewSeparator(), header}
		body.Hide()
	}
	p.top.Refresh()
}

// redraw lists again what was last shown, after a choice of the user.
func (p *activityPanel) redraw() {
	p.show(p.history, p.now)
}

// show updates the items, newest first, keeping the widgets of those already
// listed so that the focus and the scroll position survive.
func (p *activityPanel) show(history []inventory.Operation, now time.Time) {
	p.history, p.now = history, now
	objects := make([]fyne.CanvasObject, 0, len(history))
	listed := map[uint64]*activityRow{}
	for _, operation := range history {
		row := p.byID[operation.ID]
		if row == nil {
			row = newActivityRow(p.onDetails)
			row.onToggle = p.redraw
		}
		row.show(operation, now)
		listed[operation.ID] = row
		objects = append(objects, row.stepRows(now)...)
		objects = append(objects, row.content)
	}
	p.byID = listed
	// Rows that changed refresh themselves; the list only when it changes.
	if !slices.Equal(p.rows.Objects, objects) {
		p.rows.Objects = objects
		p.rows.Refresh()
	}
	setVisible(p.empty, p.open && len(history) == 0)
	p.summary.SetText(activitySummary(history))
}

// row returns the line of an operation by its position, the newest being zero.
func (p *activityPanel) row(position int) *activityRow {
	for _, row := range p.byID {
		if row.content == p.operationLines()[position] {
			return row
		}
	}
	return nil
}

// operationLines are the listed lines that are not steps.
func (p *activityPanel) operationLines() []fyne.CanvasObject {
	var lines []fyne.CanvasObject
	for _, object := range p.rows.Objects {
		for _, row := range p.byID {
			if row.content == object {
				lines = append(lines, object)
			}
		}
	}
	return lines
}

// activitySummary is the one line shown by the area: what is running or, with
// nothing running, the latest result.
func activitySummary(history []inventory.Operation) string {
	active := 0
	var latest *inventory.Operation
	// current is the step of the active operation, if there is only one.
	current := ""
	for i, operation := range history {
		switch {
		case operation.Active():
			active++
			if last := len(operation.Steps) - 1; last >= 0 {
				current = targetLabel(operation) + ": " + operation.Steps[last].Text
			}
		case operation.Result != nil && (latest == nil || operation.FinishedAt.After(latest.FinishedAt)):
			latest = &history[i]
		}
	}
	switch {
	case active == 1:
		if current != "" {
			return current
		}
		return "1 operation in progress"
	case active > 1:
		return strconv.Itoa(active) + " operations in progress"
	case latest != nil:
		return targetLabel(*latest) + " " + statusText(*latest, latest.FinishedAt)
	default:
		return noActivity
	}
}

// activityRow is one operation of the area.
type activityRow struct {
	started *widget.Label
	// kind is the type of the target, and instance its name.
	kind      *widget.Label
	instance  *widget.Label
	action    *widget.Label
	icon      *widget.Icon
	status    *widget.Label
	duration  *widget.Label
	details   *widget.Button
	operation inventory.Operation
	// state is the one whose icon is shown.
	state   inventory.State
	content fyne.CanvasObject
	// lines are those of the steps, reused between refreshes.
	lines        []*stepRow
	visibleSteps int
	// toggle shows the steps of a success, and expanded remembers the choice.
	toggle   *widget.Button
	expanded bool
	// onToggle lists the lines again.
	onToggle func()
}

func newActivityRow(onDetails func(inventory.Operation, fyne.Focusable)) *activityRow {
	row := &activityRow{
		started: captionLabel(""), kind: captionLabel(""), instance: captionLabel(""), action: captionLabel(""),
		icon: widget.NewIcon(nil), status: captionLabel(""),
		duration: captionLabel(""),
	}
	row.instance.Truncation = fyne.TextTruncateEllipsis
	row.details = widget.NewButton("Show details", nil)
	row.details.OnTapped = func() { onDetails(row.operation, row.details) }
	status := container.NewBorder(nil, nil, container.NewCenter(row.icon), nil, row.status)
	row.toggle = widget.NewButton(showStepsLabel, row.toggleSteps)
	row.toggle.Hide()
	columns := newActivityColumns(row.started, row.kind, row.instance, row.action, status, row.duration,
		container.NewCenter(container.NewStack(row.details, row.toggle)))
	row.content = container.NewBorder(nil, widget.NewSeparator(), nil, nil, columns)
	return row
}

func (r *activityRow) toggleSteps() {
	r.expanded = !r.expanded
	r.onToggle()
}

func (r *activityRow) show(operation inventory.Operation, now time.Time) {
	r.operation = operation
	setText(r.started, operation.StartedAt.Format(timeLayout))
	setText(r.kind, string(operation.Type()))
	setText(r.instance, operation.InstanceName)
	setText(r.action, string(operation.Action))
	setText(r.duration, FormatElapsed(operation.Elapsed(now)))

	status := statusText(operation, now)
	setText(r.status, status)
	// A running operation without problems needs only its verb.
	attention := needsAttention(status)
	setVisible(r.icon, !operation.Active() || attention)
	setVisible(r.details, attention)
	shown := operation.State
	if operation.Active() {
		// The only icon of an active operation is the warning of a delay.
		shown = inventory.StateUnconfirmed
	}
	if r.state != shown {
		r.state = shown
		r.icon.SetResource(resultIcon(shown))
	}
}

// setText changes a label only when needed.
func setText(label *widget.Label, text string) {
	if label.Text != text {
		label.SetText(text)
	}
}

// columnWidths are the fixed widths of the items; the status takes the rest.
var columnWidths = [...]float32{70, 68, 110, 110, statusColumn, 65, 115}

const (
	statusColumn      = 0
	minimumStatusWide = 200
)

// activityColumns places the cells of an item, or the titles, in fixed columns.
type activityColumns struct{}

func newActivityColumns(cells ...fyne.CanvasObject) *fyne.Container {
	return container.New(activityColumns{}, cells...)
}

// Layout gives each cell its column.
func (activityColumns) Layout(cells []fyne.CanvasObject, size fyne.Size) {
	rest := size.Width
	for _, width := range columnWidths {
		rest -= width
	}
	var x float32
	for i, cell := range cells {
		width := columnWidths[i%len(columnWidths)]
		if width == statusColumn {
			width = max(rest, minimumStatusWide)
		}
		cell.Move(fyne.NewPos(x, 0))
		cell.Resize(fyne.NewSize(width, size.Height))
		x += width
	}
}

// MinSize fits the tallest cell.
func (activityColumns) MinSize(cells []fyne.CanvasObject) fyne.Size {
	size := fyne.NewSize(minimumStatusWide, 0)
	for _, width := range columnWidths {
		size.Width += width
	}
	for _, cell := range cells {
		size.Height = max(size.Height, cell.MinSize().Height)
	}
	return size
}
