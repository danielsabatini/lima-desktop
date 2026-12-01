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

// Original wrench SVG icon for Troubleshoot (distinct from Help's "?").
const troubleshootGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M22.7 19l-9.1-9.1c.9-2.3.4-5-1.5-6.9-2-2-5-2.4-7.4-1.3L9 6 6 9 1.6 4.7C.4 7.1.9 10.1 2.9 12.1c1.9 1.9 4.6 2.4 6.9 1.5l9.1 9.1c.4.4 1 .4 1.4 0l2.3-2.3c.5-.4.5-1.1.1-1.4z"/></svg>`

// environmentBar displays the application header, theme switcher, utility icon
// controls and any non-blocking environment warnings.
type environmentBar struct {
	warnings     *widget.Label
	refresh      *widget.Button
	troubleshoot *widget.Button
	help         *widget.Button
	theme        *themeSwitcher
	content      fyne.CanvasObject
}

func newEnvironmentBar(
	themeSwitcher *themeSwitcher, onRefresh, onTroubleshoot, onHelp func(),
) *environmentBar {
	iconButton := func(icon fyne.Resource, onTapped func()) *widget.Button {
		button := widget.NewButtonWithIcon("", icon, onTapped)
		button.Importance = widget.LowImportance
		return button
	}
	wrench := theme.NewThemedResource(fyne.NewStaticResource("troubleshoot.svg", []byte(troubleshootGlyph)))
	bar := &environmentBar{
		theme:        themeSwitcher,
		warnings:     widget.NewLabel(""),
		refresh:      iconButton(theme.ViewRefreshIcon(), onRefresh),
		troubleshoot: iconButton(wrench, onTroubleshoot),
		help:         iconButton(theme.HelpIcon(), onHelp),
	}
	bar.warnings.Wrapping = fyne.TextWrapWord
	bar.warnings.Importance = widget.WarningImportance
	bar.warnings.Hide()

	logo := canvas.NewImageFromResource(appIcon())
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(22, 22))
	title := widget.NewLabelWithStyle(windowTitle, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	brand := container.NewHBox(container.NewCenter(logo), title)

	utilities := container.New(fixedRow{size: fyne.NewSize(topBarButtonSize, topBarButtonSize)},
		bar.refresh, bar.troubleshoot, bar.help)
	controls := container.NewHBox(
		container.NewCenter(bar.theme.content),
		container.New(layout.NewCustomPaddedLayout(0, 0, theme.Padding(), theme.Padding()),
			container.NewCenter(newBarDivider())),
		container.NewCenter(utilities),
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
