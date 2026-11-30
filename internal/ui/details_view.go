package ui

import (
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
	{"Allocated CPUs", func(i lima.Instance) string { return FormatCPUs(i.Resources.CPUs) }},
	{"Allocated memory", func(i lima.Instance) string { return FormatGiB(i.Resources.Memory) }},
	{"Allocated disk", func(i lima.Instance) string { return FormatGiB(i.Resources.Disk) }},
	{"Architecture", func(i lima.Instance) string { return orNotAvailable(i.Arch) }},
	{"Virtualization driver", func(i lima.Instance) string { return orNotAvailable(i.VMType) }},
	{"Directory", func(i lima.Instance) string { return orNotAvailable(i.Dir) }},
}

// detailsView shows the selected instance. It is read only.
type detailsView struct {
	empty    fyne.CanvasObject
	instance fyne.CanvasObject
	values   map[string]*widget.Label
	content  fyne.CanvasObject
}

func newDetailsView() *detailsView {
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
	view.instance = container.NewVScroll(form)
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
		v.values[field.label].SetText(field.value(*instance))
	}
	v.empty.Hide()
	v.instance.Show()
}

// value returns the text shown for a field.
func (v *detailsView) value(label string) string {
	if field, ok := v.values[label]; ok {
		return field.Text
	}
	return ""
}
