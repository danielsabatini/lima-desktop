package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
)

const (
	showStepsLabel = "Show steps"
	hideStepsLabel = "Hide steps"

	activityBadgeSize = 20
	activityGlyphSize = 13
)

// activityBadge draws a 20×20 rounded tinted square with a centered status
// pictogram that updates when the theme changes.
type activityBadge struct {
	widget.BaseWidget
	icon  *widget.Icon
	color fyne.ThemeColorName
}

func newActivityBadge() *activityBadge {
	b := &activityBadge{icon: widget.NewIcon(nil), color: colorSurfaceTint}
	b.ExtendBaseWidget(b)
	return b
}

func (b *activityBadge) setState(state inventory.State) {
	b.color = resultSurface(state)
	b.icon.SetResource(resultIcon(state))
	b.Refresh()
}

func (b *activityBadge) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(theme.ColorForWidget(b.color, b))
	rect.CornerRadius = 5
	return &activityBadgeRenderer{badge: b, rect: rect}
}

type activityBadgeRenderer struct {
	badge *activityBadge
	rect  *canvas.Rectangle
}

func (r *activityBadgeRenderer) Layout(size fyne.Size) {
	r.rect.Resize(size)
	r.badge.icon.Resize(fyne.NewSize(activityGlyphSize, activityGlyphSize))
	r.badge.icon.Move(fyne.NewPos((size.Width-activityGlyphSize)/2, (size.Height-activityGlyphSize)/2))
}

func (r *activityBadgeRenderer) MinSize() fyne.Size {
	return fyne.NewSquareSize(activityBadgeSize)
}

func (r *activityBadgeRenderer) Refresh() {
	r.rect.FillColor = theme.ColorForWidget(r.badge.color, r.badge)
	r.rect.Refresh()
	r.badge.icon.Refresh()
}

func (r *activityBadgeRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.rect, r.badge.icon}
}

func (r *activityBadgeRenderer) Destroy() {
	// The renderer holds no resources.
}

// stepMark is the situation of a step.
type stepMark int

const (
	stepDone stepMark = iota + 1
	stepCurrent
	stepWarning
	stepFailed
)

func (m stepMark) state() inventory.State {
	switch m {
	case stepCurrent:
		return inventory.StateRunning
	case stepWarning:
		return inventory.StateUnconfirmed
	case stepFailed:
		return inventory.StateFailed
	default:
		return inventory.StateSucceeded
	}
}

// stepRows updates the lines of the steps and returns the visible ones, newest
// first, which are listed above the line of their operation. Those of a success
// are only shown if the user asks; the others are always visible (FR-023).
func (r *activityRow) stepRows(now time.Time) []fyne.CanvasObject {
	steps := r.operation.Steps
	collapsible := !r.operation.Active() && !needsAttention(statusText(r.operation, now)) && len(steps) > 0
	setVisible(r.toggle, collapsible)
	label := showStepsLabel
	if r.expanded {
		label = hideStepsLabel
	}
	if r.toggle.Text != label {
		r.toggle.SetText(label)
	}
	if collapsible && !r.expanded {
		steps = nil
	}

	r.visibleSteps = len(steps)
	objects := make([]fyne.CanvasObject, len(steps))
	for i, step := range steps {
		if i == len(r.lines) {
			r.lines = append(r.lines, newStepRow())
		}
		mark := stepDone
		switch last := i == len(steps)-1; {
		case last && r.operation.Active():
			mark = stepCurrent
		case step.Warning:
			mark = stepWarning
		case last && r.operation.State == inventory.StateFailed:
			mark = stepFailed
		}
		r.lines[i].show(r.operation, step, mark, now)
		objects[len(steps)-1-i] = r.lines[i].content
	}
	return objects
}

// stepRow is the line of one step of an operation.
type stepRow struct {
	started  *widget.Label
	kind     *widget.Label
	instance *widget.Label
	action   *widget.Label
	badge    *activityBadge
	text     *widget.Label
	duration *widget.Label
	mark     stepMark
	content  fyne.CanvasObject
}

func newStepRow() *stepRow {
	row := &stepRow{
		started: captionLabel(""), kind: captionLabel(""), instance: captionLabel(""), action: captionLabel(""),
		badge: newActivityBadge(), text: captionLabel(""), duration: captionLabel(""),
	}
	row.instance.Truncation = fyne.TextTruncateEllipsis
	row.text.Truncation = fyne.TextTruncateEllipsis
	status := container.NewBorder(nil, nil, container.NewCenter(row.badge), nil, row.text)
	columns := newActivityColumns(row.started, row.kind, row.instance, row.action, status, row.duration, captionLabel(""))
	row.content = container.NewBorder(nil, widget.NewSeparator(), nil, nil, columns)
	return row
}

func (r *stepRow) show(operation inventory.Operation, step inventory.Step, mark stepMark, now time.Time) {
	if !step.FinishedAt.IsZero() {
		now = step.FinishedAt
	}
	setText(r.started, step.StartedAt.Format(timeLayout))
	setText(r.kind, string(operation.Type()))
	setText(r.instance, operation.InstanceName)
	setText(r.action, string(operation.Action))
	setText(r.text, step.Text)
	setText(r.duration, FormatElapsed(now.Sub(step.StartedAt)))
	if r.mark != mark {
		r.mark = mark
		r.badge.setState(mark.state())
	}
}
