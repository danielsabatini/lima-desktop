package ui

import (
	"image/color"
	"strconv"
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

const (
	noSelectionMessage = "Select an instance to see its details"
	informationTitle   = "Instance information"
	// connectedNetworkTitle is the tile of the network of the instance.
	connectedNetworkTitle = "Connected network"
	// tightOverlap is the share of the label padding removed between related
	// lines so a field title sits close to its value.
	tightOverlap = 1.9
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
	{"Guest user", func(i lima.Instance) string { return orNotAvailable(i.Access.User) }},
	{"SSH access", formatSSHAccess},
	{"Directory", func(i lima.Instance) string { return orNotAvailable(i.Dir) }},
	{"Display", formatDisplay},
	{"Deletion protection", func(i lima.Instance) string {
		if i.Protected {
			return "Protected"
		}
		return "Not protected"
	}},
}

// formatDisplay writes the graphical display of the configuration.
func formatDisplay(instance lima.Instance) string {
	// The window of a vz instance is opened by Lima itself.
	if inventory.DisplayChecked(instance) && instance.VMType == "vz" {
		return "Lima window"
	}
	switch instance.Display {
	case "", "none":
		return "None"
	case "vnc":
		return "VNC"
	default:
		return instance.Display
	}
}

// detailsView shows the selected instance. It is read only.
type detailsView struct {
	empty    fyne.CanvasObject
	instance *container.Scroll
	// header, resources and others are the parts that show the fields.
	header    fyne.CanvasObject
	resources fyne.CanvasObject
	others    fyne.CanvasObject
	// access holds the buttons that reach the instance and its commands.
	access fyne.CanvasObject
	state  *widget.Icon
	// body stacks the parts that show the instance, above the information.
	body        *fyne.Container
	information fyne.CanvasObject
	panel       *fyne.Container
	values      map[string]*widget.Label
	sshTitle    *widget.Label
	// snapshots shows how many snapshots the instance has; the window sets it.
	snapshots *widget.Label
	// tabs switch the configuration frame between the overview, the storage
	// and the network view.
	tabs    *detailTabs
	storage *storageView
	network *networkView
	// notes answers what could be doubted about the instance.
	notes *widget.Label
	// problem shows what Lima reports about the instance, already redacted.
	problem *widget.Label
	content fyne.CanvasObject
}

// newDetailsView builds the panel around the actions, the control that shows the
// commands and the reasons of the unavailable actions.
func newDetailsView(
	actions, shell, console, display, commands, reasons fyne.CanvasObject,
) *detailsView {
	view := &detailsView{values: map[string]*widget.Label{}, state: widget.NewIcon(nil)}
	for _, field := range detailFields {
		value := widget.NewLabel("")
		value.Selectable = true
		view.values[field.label] = value
	}
	// The network is not read from the instance alone, so show writes it.
	view.values[connectedNetworkTitle] = widget.NewLabel("")
	view.values[connectedNetworkTitle].Selectable = true

	name := view.values["Name"]
	name.SizeName = theme.SizeNameHeadingText
	name.TextStyle = fyne.TextStyle{Bold: true}
	name.Truncation = fyne.TextTruncateEllipsis
	status := container.NewHBox(view.state, view.values["Status"])
	view.header = container.NewBorder(nil, nil, nil, container.NewCenter(status), name)

	// The resources say "Allocated": these values are not a measure of use
	// (FR-036).
	tiles := &wrappingColumns{}
	view.resources = container.New(tiles,
		view.tile("Allocated CPUs"), view.tile("Allocated memory"), view.tile("Allocated disk"),
		view.tile(connectedNetworkTitle),
	)

	directory := view.values["Directory"]
	directory.Wrapping = fyne.TextWrapBreak
	view.snapshots = widget.NewLabel(snapshotsHidden)
	view.snapshots.SizeName = sizeDetailText
	view.snapshots.TextStyle = fyne.TextStyle{Bold: true}
	view.snapshots.Truncation = fyne.TextTruncateEllipsis
	view.snapshots.Selectable = true
	view.sshTitle = detailCaptionLabel("SSH")
	sshValue := view.values["SSH access"]
	sshValue.SizeName = sizeDetailText
	sshValue.TextStyle = fyne.TextStyle{Bold: true}
	sshValue.Truncation = fyne.TextTruncateEllipsis
	overview := compactBox(
		container.NewGridWithColumns(3,
			view.detailField("Guest OS"), view.detailField("Architecture"), view.detailField("Virtualization driver")),
		container.NewGridWithColumns(3,
			view.detailField("Guest user"), tightBox(view.sshTitle, sshValue), view.detailField("Deletion protection")),
		// The directory may be long: it takes two columns, and the display the third.
		container.New(thirds{}, view.detailField("Directory"), view.detailField("Display")),
	)
	view.storage = newStorageView(view.snapshots)
	view.network = newNetworkView()
	view.tabs = newDetailTabs(overview, view.storage.content, view.network.content)
	view.others = newFrame(compactBox(
		view.tabs.bar,
		// Room between the tabs and the first line of the current one.
		container.New(layout.NewCustomPaddedLayout(theme.InnerPadding(), 0, 0, 0), view.tabs.body),
	))
	// The same columns as the tiles above.
	view.access = container.New(columns{}, shell, console, display, commands)

	view.problem = wrappedLabel("")
	view.problem.Hide()
	// The labels already have inner padding, so no space is added between the
	// parts, except around the frames, which have only their borders.
	view.body = container.New(layout.NewCustomPaddedVBoxLayout(0),
		view.header, actions, spacing(), view.resources, spacing(), view.access, spacing(), view.others,
		// The border below already adds its padding before the information.
		gapOf(frameGap()-theme.Padding()))
	// The messages about the current state of the instance come last and take the
	// rest of the panel, so that nothing moves when their number of lines
	// changes. What was done to it belongs to the activity area.
	view.notes = wrappedLabel("")
	view.notes.SizeName = theme.SizeNameCaptionText
	view.information = newFrame(container.NewVBox(
		sectionTitle(informationTitle), reasons, view.problem, view.notes))
	view.empty = modalEmptyState(instanceIcon(), widget.NewLabel(noSelectionMessage))
	// The scroll is only needed for what Lima may add, such as long problems. The
	// padding keeps the content away from the divider.
	view.panel = container.NewBorder(view.body, nil, nil, nil, view.information)
	view.instance = container.NewVScroll(framePadded(view.panel))
	view.content = container.New(tilesFit{view: view, tiles: tiles}, view.empty, view.instance)
	view.show(nil, false, networkFacts{})
	return view
}

// tilesFit stacks the parts of the details over the whole area, choosing first
// how many lines the tiles take in its width.
type tilesFit struct {
	view  *detailsView
	tiles *wrappingColumns
}

// Layout places the parts again when the number of lines of the tiles changes.
func (f tilesFit) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	resources := f.view.resources.(*fyne.Container)
	// The instance is padded on both sides.
	changed := f.tiles.fit(size.Width-2*frameGap(), resources.Objects)
	layout.NewStackLayout().Layout(objects, size)
	if changed {
		f.view.relayout()
	}
}

// MinSize is that of the largest part.
func (f tilesFit) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return layout.NewStackLayout().MinSize(objects)
}

// framePadded keeps a block of the main window a frame gap away from the edges
// around it.
func framePadded(block fyne.CanvasObject) *fyne.Container {
	gap := frameGap()
	return container.New(layout.NewCustomPaddedLayout(gap, gap, gap, gap), block)
}

// spacing is the room between the parts of the panel.
func spacing() fyne.CanvasObject { return gapOf(frameGap()) }

// gapOf is an empty room of the given height.
func gapOf(height float32) fyne.CanvasObject {
	gap := canvas.NewRectangle(color.Transparent)
	gap.SetMinSize(fyne.NewSize(0, height))
	return gap
}

// tile highlights an allocated resource.
func (v *detailsView) tile(field string) fyne.CanvasObject {
	value := v.values[field]
	value.SizeName = sizeTileValue
	value.TextStyle = fyne.TextStyle{Bold: true}
	value.Truncation = fyne.TextTruncateEllipsis
	caption := widget.NewLabel(field)
	caption.SizeName = sizeTileCaption
	return newFrame(tightBox(caption, value))
}

// detailField writes a metadata field of the details frame using bold sizeDetailText.
func (v *detailsView) detailField(label string) fyne.CanvasObject {
	value := v.values[label]
	value.SizeName = sizeDetailText
	value.TextStyle = fyne.TextStyle{Bold: true}
	if value.Wrapping == fyne.TextWrapOff {
		value.Truncation = fyne.TextTruncateEllipsis
	}
	return tightBox(detailCaptionLabel(label), value)
}

// detailCaptionLabel creates the smaller label used for field titles in the
// details tabs.
func detailCaptionLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.SizeName = sizeDetailCaption
	return label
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

// showSnapshots sets the text of the snapshots field.
func (v *detailsView) showSnapshots(text string) {
	setText(v.snapshots, text)
}

// show displays an instance, or the empty state if it is nil.
func (v *detailsView) show(
	instance *lima.Instance, noGraphics bool, facts networkFacts, warnings ...string,
) {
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
	setText(v.values[connectedNetworkTitle], connectedNetworkText(*instance, facts.modes))
	setText(v.sshTitle, formatSSHTitle(*instance))
	v.storage.show(*instance)
	v.tabs.countStorage(storageCount(*instance))
	v.network.show(*instance, facts)
	v.tabs.countNetworks(networkCount(*instance, facts.modes))
	v.state.SetResource(statusIcon(instance.State))
	v.showProblems(*instance)
	setText(v.notes, instanceNotes(*instance, noGraphics, warnings...))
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

// relayout places the parts again after some of them appeared or disappeared.
func (v *detailsView) relayout() {
	v.body.Refresh()
	v.panel.Refresh()
	v.instance.Refresh()
}

func formatSSHTitle(instance lima.Instance) string {
	if !instance.Access.Known {
		return "SSH"
	}
	if instance.Access.LoadDotSSHPubKeys {
		return "SSH (Lima + ~/.ssh)"
	}
	return "SSH (Lima key)"
}

func formatSSHAccess(instance lima.Instance) string {
	if !instance.Access.Known {
		return notAvailable
	}
	if instance.State == lima.StateRunning && instance.Access.SSHAddress != "" && instance.Access.SSHLocalPort > 0 {
		return instance.Access.SSHAddress + ":" + strconv.Itoa(instance.Access.SSHLocalPort)
	}
	if instance.State != lima.StateRunning {
		return "Not running"
	}
	return notAvailable
}
