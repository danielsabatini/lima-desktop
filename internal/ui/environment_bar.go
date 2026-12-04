package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

// disksGlyph is a hard disk drive drawn for this project: the case, the platter
// with its hub and the arm of the head.
const disksGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" ` +
	`d="M5 2h14a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z` +
	`M12 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14z` +
	`M12 9a2 2 0 1 1 0 4a2 2 0 1 1 0-4z` +
	`M5.6 18.4l4.6-5.2 1.6 1.4-4.6 5.2z"/></svg>`

func disksIcon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("disks.svg", []byte(disksGlyph)))
}

// networksGlyph is three nodes joined to each other, drawn for this project.
const networksGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" ` +
	`d="M9 2h6v6h-2v3h7v5h2v6h-6v-6h2v-3H6v3h2v6H2v-6h2v-5h7V8H9z"/></svg>`

func networksIcon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("networks.svg", []byte(networksGlyph)))
}

// resourcesGlyph is an activity pulse waveform drawn for this project.
const resourcesGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" ` +
	`d="M2 12h4.2l2.6-6.5 4.1 11L15.8 10l1.9 2H22v2h-5.1l-1.1-1.1-3.1 6.7-4-10.8L7.5 14H2z"/></svg>`

func resourcesIcon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("resources.svg", []byte(resourcesGlyph)))
}

// environmentBar displays the application header, theme switcher, utility icon
// controls and any non-blocking environment warnings.
type environmentBar struct {
	warnings  *widget.Label
	refresh   *widget.Button
	disks     *widget.Button
	networks  *widget.Button
	resources *widget.Button
	settings  *widget.Button
	help      *widget.Button
	theme     *themeSwitcher
	content   fyne.CanvasObject
}

func newEnvironmentBar(
	themeSwitcher *themeSwitcher, onRefresh, onDisks, onNetworks, onResources, onSettings, onHelp func(),
) *environmentBar {
	iconButton := func(icon fyne.Resource, onTapped func()) *widget.Button {
		button := widget.NewButtonWithIcon("", icon, onTapped)
		button.Importance = widget.LowImportance
		return button
	}
	bar := &environmentBar{
		theme:     themeSwitcher,
		warnings:  widget.NewLabel(""),
		refresh:   iconButton(theme.ViewRefreshIcon(), onRefresh),
		disks:     iconButton(disksIcon(), onDisks),
		networks:  iconButton(networksIcon(), onNetworks),
		resources: iconButton(resourcesIcon(), onResources),
		settings:  iconButton(theme.SettingsIcon(), onSettings),
		help:      iconButton(theme.HelpIcon(), onHelp),
	}
	bar.warnings.Wrapping = fyne.TextWrapWord
	bar.warnings.Importance = widget.WarningImportance
	bar.warnings.Hide()

	logo := canvas.NewImageFromResource(appIcon())
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(22, 22))
	title := widget.NewLabelWithStyle(windowTitle, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	brand := container.NewHBox(container.NewCenter(logo), title)

	// The theme, the resources of Lima/host and the utilities are groups of their own.
	size := fyne.NewSize(topBarButtonSize, topBarButtonSize)
	divider := func() fyne.CanvasObject {
		return container.New(layout.NewCustomPaddedLayout(0, 0, theme.Padding(), theme.Padding()),
			container.NewCenter(newBarDivider()))
	}
	controls := container.NewHBox(
		container.NewCenter(bar.theme.content),
		divider(),
		container.NewCenter(container.New(fixedRow{size: size}, bar.disks, bar.networks, bar.resources)),
		divider(),
		container.NewCenter(container.New(fixedRow{size: size}, bar.refresh, bar.settings, bar.help)),
	)
	header := container.New(
		layout.NewCustomPaddedLayout(theme.Padding()/2, theme.Padding()/2, theme.Padding(), theme.Padding()),
		container.NewBorder(nil, nil, nil, controls, brand),
	)
	bar.content = container.NewVBox(header, bar.warnings, widget.NewSeparator())
	return bar
}

// show updates any non-blocking warnings and returns the environment summary
// text displayed in the Activity footer.
func (b *environmentBar) show(env environment.Environment, home string, applicationWarnings []string) string {
	warnings := append(env.Warnings(), applicationWarnings...)
	if env.Readiness == environment.Ready {
		if ok, err := lima.AtLeast(env.LimaVersion, lima.WatchMinimumVersion); err != nil || !ok {
			warnings = append(warnings,
				"Operations started outside Lima Desktop are followed since Lima "+lima.WatchMinimumVersion+".")
		}
	}
	// Disks and networks are managed through Lima, which has to be ready.
	setEnabled(b.disks, env.Readiness == environment.Ready)
	setEnabled(b.networks, env.Readiness == environment.Ready)
	b.warnings.SetText(strings.Join(warnings, "\n"))
	setVisible(b.warnings, len(warnings) > 0)

	host := env.HostOS + "/" + env.HostArch
	if env.LimaVersion == "" {
		return "Lima is not available" + fieldSeparator + host
	}
	limaHome := env.LimaHome
	if home != "" {
		limaHome = lima.NewRedactor(home, "").Redact(limaHome)
	}
	return strings.Join([]string{"Lima " + env.LimaVersion, host, limaHome}, fieldSeparator)
}

// barDivider draws a thin vertical separator that updates with theme changes.
type barDivider struct {
	widget.BaseWidget
}

func newBarDivider() *barDivider {
	d := &barDivider{}
	d.ExtendBaseWidget(d)
	return d
}

func (d *barDivider) CreateRenderer() fyne.WidgetRenderer {
	line := canvas.NewRectangle(theme.Color(theme.ColorNameSeparator))
	return &barDividerRenderer{line: line, objects: []fyne.CanvasObject{line}}
}

type barDividerRenderer struct {
	line    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *barDividerRenderer) Layout(size fyne.Size) { r.line.Resize(size) }

func (r *barDividerRenderer) MinSize() fyne.Size { return fyne.NewSize(1, 20) }

func (r *barDividerRenderer) Refresh() {
	r.line.FillColor = theme.Color(theme.ColorNameSeparator)
	r.line.Refresh()
}

func (r *barDividerRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *barDividerRenderer) Destroy() {
	// No external resources.
}
