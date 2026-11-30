package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const noSelectionMessage = "Select an instance to see its details"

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
	instance fyne.CanvasObject
	form     *widget.Form
	// body stacks the form and the extra parts.
	body   *fyne.Container
	values map[string]*widget.Label
	// problem shows what Lima reports about the instance, already redacted.
	problem *widget.Label
	content fyne.CanvasObject
}

// newDetailsView builds the panel, with a part above and one below the fields.
func newDetailsView(above, below fyne.CanvasObject) *detailsView {
	view := &detailsView{values: map[string]*widget.Label{}}
	form := widget.NewForm()
	for _, field := range detailFields {
		value := widget.NewLabel("")
		value.Wrapping = fyne.TextWrapBreak
		value.Selectable = true
		view.values[field.label] = value
		form.Append(field.label, value)
	}
	view.empty = container.NewCenter(widget.NewLabel(noSelectionMessage))
	view.form = form
	view.problem = wrappedLabel("")
	view.problem.Hide()
	view.body = container.NewVBox(above, form, view.problem, below)
	// The padding keeps the content away from the divider.
	view.instance = container.NewVScroll(container.NewPadded(view.body))
	view.content = container.NewStack(view.empty, view.instance)
	view.show(nil)
	return view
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
