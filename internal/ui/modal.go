package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	modalReadWidth = 560
	modalInset     = 20
	modalBoxRadius = 6
)

// modalSection describes one navigation item in a sidebar modal.
type modalSection struct {
	name    string
	summary string
}

// modalDialog adds the close notification used by showSizedDialog to a Fyne
// modal popup, which already blocks input to the underlying window.
type modalDialog struct {
	*widget.PopUp
	onClosed func()
	header   fyne.CanvasObject
	footer   fyne.CanvasObject
}

func (d *modalDialog) SetOnClosed(closed func()) { d.onClosed = closed }

func (d *modalDialog) Hide() {
	if !d.Visible() {
		return
	}
	d.PopUp.Hide()
	if d.onClosed != nil {
		d.onClosed()
	}
}

// modalOptions configures a modal dialog built with buildModal.
type modalOptions struct {
	title, subtitle *widget.Label
	headerExtra     fyne.CanvasObject
	body, sidebar   fyne.CanvasObject
	tone            widget.Importance
	footerNote      fyne.CanvasObject
	actions         func(dismiss func()) []fyne.CanvasObject
}

func newModal(
	window fyne.Window, title, subtitle *widget.Label, body, sidebar fyne.CanvasObject,
	tone widget.Importance, actions func(dismiss func()) []fyne.CanvasObject,
) *modalDialog {
	return buildModal(window, modalOptions{
		title: title, subtitle: subtitle, body: body, sidebar: sidebar, tone: tone, actions: actions,
	})
}

func buildModal(window fyne.Window, opts modalOptions) *modalDialog {
	d := &modalDialog{}
	opts.title.SizeName = sizeTileValue
	closeButton := newKeyButton("", theme.CancelIcon(), d.Hide, d.Hide)
	closeButton.Importance = widget.LowImportance
	heading := compactBox(opts.title, opts.subtitle)
	var badge fyne.CanvasObject
	switch opts.tone {
	case widget.WarningImportance:
		badge = modalBadge("!", opts.tone, colorWarningSurface)
	case widget.DangerImportance:
		badge = modalBadge("!", opts.tone, colorDangerSurface)
	}
	var right fyne.CanvasObject = container.NewCenter(closeButton)
	if opts.headerExtra != nil {
		right = container.NewHBox(container.NewCenter(opts.headerExtra), container.NewCenter(closeButton))
	}
	header := container.NewBorder(nil, nil, badge, right, heading)

	row := container.New(layout.NewCustomPaddedHBoxLayout(frameGap()), opts.actions(d.Hide)...)
	var footerBar fyne.CanvasObject
	if opts.footerNote != nil {
		footerBar = container.NewBorder(nil, nil, nil, container.NewCenter(row), opts.footerNote)
	} else {
		footerBar = container.NewHBox(layout.NewSpacer(), row)
	}
	footer := container.New(layout.NewCustomPaddedVBoxLayout(0),
		modalDivider(true),
		modalPadding(10, modalInset, footerBar),
	)
	headerBox := modalPadding(14, modalInset, header)
	footerBox := modalSurface(colorSurfaceTint, 0, footer)
	d.header, d.footer = headerBox, footerBox
	pane := container.New(modalPaneLayout{}, headerBox, modalPadding(4, modalInset, opts.body), footerBox)

	var content fyne.CanvasObject = pane
	if opts.sidebar != nil {
		content = container.New(modalSplitLayout{}, opts.sidebar, modalDivider(false), pane)
	}
	d.PopUp = widget.NewModalPopUp(modalShell(content), window.Canvas())
	return d
}

// showAutoHeightModal sizes a single-pane modal to fit its wrapped content
// without a vertical scrollbar whenever the window has room for it.
func showAutoHeightModal(
	window fyne.Window, shown *modalDialog, body fyne.CanvasObject, width float32,
	opener fyne.Focusable, onEnter func(), onClose ...func(),
) {
	innerWidth := min(width, window.Canvas().Size().Width-48) - 2*modalInset - theme.Padding()*3
	if innerWidth > 0 {
		body.Resize(fyne.NewSize(innerWidth, body.MinSize().Height))
	}
	height := shown.header.MinSize().Height + shown.footer.MinSize().Height + body.MinSize().Height + 24
	showSizedDialog(window, shown, fyne.NewSize(width, height), opener, onEnter, onClose...)
}

func modalPadding(vertical, horizontal float32, body fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(vertical, vertical, horizontal, horizontal), body)
}

func modalBadge(text string, tone widget.Importance, background fyne.ThemeColorName) fyne.CanvasObject {
	label := sectionTitle(text)
	label.Importance = tone
	return container.NewCenter(modalSurface(background, modalBoxRadius, modalPadding(2, 8, label)))
}

func modalTitle(title string) (*widget.Label, *widget.Label) {
	return modalHeader(title, "")
}

func modalHeader(title, sub string) (*widget.Label, *widget.Label) {
	subtitle := wrappedCaption(sub)
	if sub == "" {
		subtitle.Hide()
	}
	label := sectionTitle(title)
	label.Wrapping = fyne.TextWrapBreak
	return label, subtitle
}

func setModalSubtitle(subtitle *widget.Label, text string) {
	setText(subtitle, text)
	setVisible(subtitle, text != "")
}

func modalSidebar(title, subtitle string, width float32, body fyne.CanvasObject) fyne.CanvasObject {
	minimum := canvas.NewRectangle(color.Transparent)
	minimum.SetMinSize(fyne.NewSize(width, 0))
	heading := sectionTitle(title)
	heading.SizeName = theme.SizeNameText
	heading.Wrapping = fyne.TextWrapBreak
	var top fyne.CanvasObject = heading
	if subtitle != "" {
		sub := captionLabel(subtitle)
		sub.Truncation = fyne.TextTruncateEllipsis
		top = compactBox(heading, sub)
	}
	nav := container.NewBorder(
		modalPadding(14, 10, top), nil, nil, nil,
		modalPadding(0, 8, body),
	)
	return modalSurface(colorSurfaceTint, 0, container.NewStack(minimum, nav))
}

// modalSectionList changes the visible section and updates the right-pane
// heading and subtitle without rebuilding any fields.
func modalSectionList(
	sections []modalSection, heading, subtitle *widget.Label, pages *fyne.Container, dismiss func(),
) *keyList {
	list := newKeyList(
		func() int { return len(sections) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(sections[id].name)
		},
		func(id widget.ListItemID) {
			setText(heading, sections[id].name)
			setModalSubtitle(subtitle, sections[id].summary)
			for i, page := range pages.Objects {
				setVisible(page, i == id)
			}
			pages.Refresh()
		}, dismiss,
	)
	list.HideSeparators = true
	list.Select(0)
	return list
}

// modalScroll wraps scrollable modal content with room on the right so Fyne's
// overlay scrollbar never crowds text inputs, checkboxes or buttons.
func modalScroll(content fyne.CanvasObject) *container.Scroll {
	return container.NewVScroll(container.New(
		layout.NewCustomPaddedLayout(0, 0, 0, theme.Padding()*3), content,
	))
}

func modalFormPage(objects ...fyne.CanvasObject) *container.Scroll {
	return modalScroll(container.NewVBox(objects...))
}

func modalTintedBox(content fyne.CanvasObject) fyne.CanvasObject {
	return modalSurface(colorSurfaceTint, modalBoxRadius, modalPadding(10, 12, content))
}

func modalCommandField(label *widget.Label, copyButton *widget.Button) fyne.CanvasObject {
	return modalSurface(colorSurfaceTint, modalBoxRadius, modalPadding(6, 10,
		container.NewBorder(nil, nil, nil, container.NewCenter(copyButton), label)))
}

func (w *Window) showReadingModal(name, subtitle string, body fyne.CanvasObject, opener fyne.Focusable) {
	title, sub := modalHeader(name, subtitle)
	area := newModal(w.window, title, sub, modalScroll(body), nil, widget.MediumImportance, closeAction)
	showSizedDialog(w.window, area, fyne.NewSize(modalReadWidth, troubleshootHeight), opener, nil)
}

func closeAction(dismiss func()) []fyne.CanvasObject {
	return []fyne.CanvasObject{newKeyButton("Close", nil, dismiss, dismiss)}
}

// codeStrip reuses the selectable, wrapping command and its copy action.
func codeStrip(text string) fyne.CanvasObject {
	return modalSurface(colorSurfaceTint, modalBoxRadius, modalPadding(6, 10, commandRow(text)))
}

func settingRow(title, description string, action fyne.CanvasObject) fyne.CanvasObject {
	var text fyne.CanvasObject = sectionTitle(title)
	if description != "" {
		text = compactBox(sectionTitle(title), wrappedCaption(description))
	}
	if action == nil {
		return text
	}
	return container.NewBorder(nil, nil, nil, container.NewCenter(action), text)
}

// modalEmptyState centers an icon badge and message across the full pane width.
func modalEmptyState(icon fyne.Resource, message *widget.Label) fyne.CanvasObject {
	message.Alignment = fyne.TextAlignCenter
	message.Wrapping = fyne.TextWrapWord
	message.Importance = widget.LowImportance
	badge := modalSurface(colorSurfaceTint, modalBoxRadius, modalPadding(10, 12, widget.NewIcon(icon)))
	return container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(badge),
		message,
		layout.NewSpacer(),
	)
}

// modalSplitLayout places sidebar, full-height divider and main pane with no
// gaps between them so the sidebar and footer tints meet cleanly at the line.
type modalSplitLayout struct{}

func (modalSplitLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 3 {
		return
	}
	sideW := objects[0].MinSize().Width
	divW := objects[1].MinSize().Width
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(sideW, size.Height))
	objects[1].Move(fyne.NewPos(sideW, 0))
	objects[1].Resize(fyne.NewSize(divW, size.Height))
	objects[2].Move(fyne.NewPos(sideW+divW, 0))
	objects[2].Resize(fyne.NewSize(max(0, size.Width-sideW-divW), size.Height))
}

func (modalSplitLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 3 {
		return fyne.Size{}
	}
	s, d, p := objects[0].MinSize(), objects[1].MinSize(), objects[2].MinSize()
	return fyne.NewSize(s.Width+d.Width+p.Width, max(s.Height, p.Height))
}

// modalPaneLayout stacks header, flexible body and footer flush with the edges.
type modalPaneLayout struct{}

func (modalPaneLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 3 {
		return
	}
	topH := objects[0].MinSize().Height
	botH := objects[2].MinSize().Height
	midH := max(0, size.Height-topH-botH)
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(size.Width, topH))
	objects[1].Move(fyne.NewPos(0, topH))
	objects[1].Resize(fyne.NewSize(size.Width, midH))
	objects[2].Move(fyne.NewPos(0, topH+midH))
	objects[2].Resize(fyne.NewSize(size.Width, botH))
}

func (modalPaneLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 3 {
		return fyne.Size{}
	}
	t, m, b := objects[0].MinSize(), objects[1].MinSize(), objects[2].MinSize()
	return fyne.NewSize(max(t.Width, max(m.Width, b.Width)), t.Height+m.Height+b.Height)
}

// modalDivider draws a crisp 1px horizontal or vertical separator that follows
// theme changes, without the extra padding of widget.Separator.
type modalDividerWidget struct {
	widget.BaseWidget
	horizontal bool
}

func modalDivider(horizontal bool) fyne.CanvasObject {
	d := &modalDividerWidget{horizontal: horizontal}
	d.ExtendBaseWidget(d)
	return d
}

func (d *modalDividerWidget) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(theme.ColorForWidget(theme.ColorNameSeparator, d))
	return &modalDividerRenderer{divider: d, rect: rect}
}

type modalDividerRenderer struct {
	divider *modalDividerWidget
	rect    *canvas.Rectangle
}

func (r *modalDividerRenderer) Layout(size fyne.Size) { r.rect.Resize(size) }

func (r *modalDividerRenderer) MinSize() fyne.Size {
	if r.divider.horizontal {
		return fyne.NewSize(0, 1)
	}
	return fyne.NewSize(1, 0)
}

func (r *modalDividerRenderer) Refresh() {
	r.rect.FillColor = theme.ColorForWidget(theme.ColorNameSeparator, r.divider)
	r.rect.Refresh()
}

func (r *modalDividerRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.rect} }

func (r *modalDividerRenderer) Destroy() {
	// The renderer holds no resources.
}

type modalBackground struct {
	widget.BaseWidget
	color  fyne.ThemeColorName
	border fyne.ThemeColorName
	radius float32
}

func modalSurface(fill fyne.ThemeColorName, radius float32, content fyne.CanvasObject) fyne.CanvasObject {
	background := &modalBackground{color: fill, radius: radius}
	background.ExtendBaseWidget(background)
	return container.NewStack(background, content)
}

// modalShell draws the dialog background behind content and a 1px outer frame
// inset cleanly so tinted sidebars and footers never cover the border.
func modalShell(content fyne.CanvasObject) fyne.CanvasObject {
	bg := &modalBackground{color: theme.ColorNameOverlayBackground}
	bg.ExtendBaseWidget(bg)
	border := &modalBackground{border: theme.ColorNameSeparator}
	border.ExtendBaseWidget(border)
	inset := container.New(layout.NewCustomPaddedLayout(1, 1, 1, 1), content)
	return container.NewStack(bg, inset, border)
}

func (b *modalBackground) CreateRenderer() fyne.WidgetRenderer {
	var fill color.Color = color.Transparent
	if b.color != "" {
		fill = theme.ColorForWidget(b.color, b)
	}
	rect := canvas.NewRectangle(fill)
	rect.CornerRadius = b.radius
	if b.border != "" {
		rect.StrokeWidth = 1
		rect.StrokeColor = theme.ColorForWidget(b.border, b)
	}
	return &modalBackgroundRenderer{WidgetRenderer: widget.NewSimpleRenderer(rect), background: b, rect: rect}
}

type modalBackgroundRenderer struct {
	fyne.WidgetRenderer
	background *modalBackground
	rect       *canvas.Rectangle
}

func (r *modalBackgroundRenderer) Refresh() {
	if r.background.color != "" {
		r.rect.FillColor = theme.ColorForWidget(r.background.color, r.background)
	}
	if r.background.border != "" {
		r.rect.StrokeColor = theme.ColorForWidget(r.background.border, r.background)
	}
	r.rect.Refresh()
}
