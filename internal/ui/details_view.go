package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	noSelectionMessage = "Select an instance to see its details"
	// tightOverlap is the share of the label padding removed between related
	// lines.
	tightOverlap = 1.5
)

// detailFields are the rows of the details panel. Resources are labelled as
// allocated: they are not a measure of use (FR-036).
var detailFields = []struct {
	label string
	value func(lima.Instance) string
}{
	{"Name", func(i lima.Instance) string { return i.Name }},
	{"Status", func(i lima.Instance) string { return string(i.State) }},
	// The caller replaces OS with the name reported by the guest, when known.
	{"Guest OS", func(i lima.Instance) string { return orNotAvailable(i.OS) }},
	{"Allocated CPUs", func(i lima.Instance) string { return FormatCPUs(i.Resources.CPUs) }},
	{"Allocated memory", func(i lima.Instance) string { return FormatGiB(i.Resources.Memory) }},
	{"Allocated disk", func(i lima.Instance) string { return FormatGiB(i.Resources.Disk) }},
	{"Architecture", func(i lima.Instance) string { return orNotAvailable(i.Arch) }},
	{"Virtualization driver", func(i lima.Instance) string { return orNotAvailable(i.VMType) }},
	{"Directory", func(i lima.Instance) string { return orNotAvailable(i.Dir) }},
	{"Deletion protection", func(i lima.Instance) string {
		if i.Protected {
			return "Protected"
		}
		return "Not protected"
	}},
}

// detailsView shows the selected instance. It is read only.
type detailsView struct {
	empty    fyne.CanvasObject
	instance *container.Scroll
	// header, resources and others are the parts that show the fields.
	header    fyne.CanvasObject
	resources fyne.CanvasObject
	others    fyne.CanvasObject
	state     *widget.Icon
	// body stacks every part.
	body   *fyne.Container
	values map[string]*widget.Label
	// problem shows what Lima reports about the instance, already redacted.
	problem *widget.Label
	content fyne.CanvasObject
}

// newDetailsView builds the panel around the actions, the operation and the
// control that shows the commands.
func newDetailsView(actions, operation, commands fyne.CanvasObject) *detailsView {
	view := &detailsView{values: map[string]*widget.Label{}, state: widget.NewIcon(nil)}
	for _, field := range detailFields {
		value := widget.NewLabel("")
		value.Selectable = true
		view.values[field.label] = value
	}

	name := view.values["Name"]
	name.SizeName = theme.SizeNameHeadingText
	name.TextStyle = fyne.TextStyle{Bold: true}
	name.Truncation = fyne.TextTruncateEllipsis
	status := container.NewHBox(view.state, view.values["Status"])
	view.header = container.NewBorder(nil, nil, nil, container.NewCenter(status), name)

	// Each tile says "Allocated": these values are not a measure of use (FR-036).
	view.resources = container.New(columns{},
		view.tile("Allocated CPUs"), view.tile("Allocated memory"), view.tile("Allocated disk"),
	)

	directory := view.values["Directory"]
	directory.Wrapping = fyne.TextWrapBreak
	view.others = newFrame(compactBox(
		container.NewGridWithColumns(2, view.field("Guest OS"), view.field("Architecture")),
		container.NewGridWithColumns(2, view.field("Virtualization driver"), view.field("Deletion protection")),
		container.NewBorder(nil, nil, nil, container.NewCenter(commands), view.field("Directory")),
	))

	view.problem = wrappedLabel("")
	view.problem.Hide()
	// The labels already have inner padding, so no space is added between the
	// parts, except between the two frames, which have only their borders.
	gap := canvas.NewRectangle(color.Transparent)
	gap.SetMinSize(fyne.NewSize(0, frameGap()))
	view.body = container.New(layout.NewCustomPaddedVBoxLayout(0),
		view.header, actions, operation, view.resources, gap, view.others, view.problem)
	view.empty = container.NewCenter(widget.NewLabel(noSelectionMessage))
	// The scroll is only needed for what Lima may add, such as long problems. The
	// padding keeps the content away from the divider.
	view.instance = container.NewVScroll(container.NewPadded(view.body))
	view.content = container.NewStack(view.empty, view.instance)
	view.show(nil)
	return view
}

// tile highlights an allocated resource.
func (v *detailsView) tile(field string) fyne.CanvasObject {
	value := v.values[field]
	value.SizeName = theme.SizeNameSubHeadingText
	value.TextStyle = fyne.TextStyle{Bold: true}
	value.Truncation = fyne.TextTruncateEllipsis
	return newFrame(tightBox(captionLabel(field), value))
}

// field writes the name of a field over its value.
func (v *detailsView) field(label string) fyne.CanvasObject {
	value := v.values[label]
	if value.Wrapping == fyne.TextWrapOff {
		value.Truncation = fyne.TextTruncateEllipsis
	}
	return tightBox(captionLabel(label), value)
}

// tightBox keeps related lines close, such as a name and its value.
func tightBox(lines ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(-tightOverlap*theme.InnerPadding()), lines...)
}

// compactBox stacks labels close to each other, since each has its own padding.
func compactBox(objects ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()), objects...)
}

func captionLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.SizeName = theme.SizeNameCaptionText
	return label
}

// show displays an instance, or the empty state if it is nil.
func (v *detailsView) show(instance *lima.Instance) {
	if instance == nil {
		v.instance.Hide()
		v.empty.Show()
		return
	}
	for _, field := range detailFields {
		// An unchanged text is kept, so that a selection made by the user
		// survives the automatic updates.
		if value, label := field.value(*instance), v.values[field.label]; label.Text != value {
			label.SetText(value)
		}
	}
	v.state.SetResource(statusIcon(instance.State))
	v.showProblems(*instance)
	v.empty.Hide()
	v.instance.Show()
}

// showProblems displays the message and the errors that Lima reports.
func (v *detailsView) showProblems(instance lima.Instance) {
	problems := instance.Errors
	if instance.Message != "" {
		problems = append([]string{instance.Message}, problems...)
	}
	if len(problems) == 0 {
		v.problem.Hide()
		return
	}
	if text := "Lima reports a problem:\n" + strings.Join(problems, "\n"); v.problem.Text != text {
		v.problem.SetText(text)
	}
	v.problem.Show()
}

// value returns the text shown for a field.
func (v *detailsView) value(label string) string {
	if field, ok := v.values[label]; ok {
		return field.Text
	}
	return ""
}

// relayout places the parts again after some of them appeared or disappeared.
func (v *detailsView) relayout() {
	v.body.Refresh()
	v.instance.Refresh()
}
