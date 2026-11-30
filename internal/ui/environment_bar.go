package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
)

// environmentBar summarizes the environment at the top of the window.
type environmentBar struct {
	summary  *widget.Label
	warnings *widget.Label
	refresh  *widget.Button
	content  fyne.CanvasObject
}

func newEnvironmentBar(onRefresh func()) *environmentBar {
	bar := &environmentBar{
		summary:  widget.NewLabel(""),
		warnings: widget.NewLabel(""),
		refresh:  widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), onRefresh),
	}
	bar.summary.Truncation = fyne.TextTruncateEllipsis
	bar.warnings.Wrapping = fyne.TextWrapWord
	bar.warnings.Importance = widget.WarningImportance
	bar.warnings.Hide()
	bar.content = container.NewVBox(
		container.NewBorder(nil, nil, nil, bar.refresh, bar.summary),
		bar.warnings,
		widget.NewSeparator(),
	)
	return bar
}

// show describes the environment and any problem that does not block its use.
func (b *environmentBar) show(env environment.Environment, applicationWarnings []string) {
	host := env.HostOS + "/" + env.HostArch
	if env.LimaVersion == "" {
		b.summary.SetText("Lima is not available · " + host)
	} else {
		b.summary.SetText("Lima " + env.LimaVersion + " · " + host + " · " + env.LimaHome)
	}

	warnings := append(env.Warnings(), applicationWarnings...)
	b.warnings.SetText(strings.Join(warnings, "\n"))
	if len(warnings) == 0 {
		b.warnings.Hide()
	} else {
		b.warnings.Show()
	}
}
