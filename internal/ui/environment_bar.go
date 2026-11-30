package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

// environmentBar summarizes the environment at the top of the window.
type environmentBar struct {
	summary      *widget.Label
	warnings     *widget.Label
	refresh      *widget.Button
	troubleshoot *widget.Button
	theme        *widget.Select
	content      fyne.CanvasObject
}

func newEnvironmentBar(themeSelector *widget.Select, onRefresh, onTroubleshoot func()) *environmentBar {
	bar := &environmentBar{
		theme:    themeSelector,
		summary:  widget.NewLabel(""),
		warnings: widget.NewLabel(""),
		refresh:  widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), onRefresh),

		troubleshoot: widget.NewButtonWithIcon("Troubleshoot", theme.HelpIcon(), onTroubleshoot),
	}
	bar.summary.Truncation = fyne.TextTruncateEllipsis
	bar.warnings.Wrapping = fyne.TextWrapWord
	bar.warnings.Importance = widget.WarningImportance
	bar.warnings.Hide()
	bar.content = container.NewVBox(
		container.NewBorder(nil, nil, nil,
			container.NewHBox(bar.theme, bar.troubleshoot, bar.refresh), bar.summary),
		bar.warnings,
		widget.NewSeparator(),
	)
	return bar
}

// show describes the environment and any problem that does not block its use.
func (b *environmentBar) show(env environment.Environment, applicationWarnings []string) {
	host := env.HostOS + "/" + env.HostArch
	if env.LimaVersion == "" {
		b.summary.SetText("Lima is not available" + fieldSeparator + host)
	} else {
		b.summary.SetText(strings.Join([]string{"Lima " + env.LimaVersion, host, env.LimaHome}, fieldSeparator))
	}

	warnings := append(env.Warnings(), applicationWarnings...)
	if env.Readiness == environment.Ready {
		if ok, err := lima.AtLeast(env.LimaVersion, lima.WatchMinimumVersion); err != nil || !ok {
			warnings = append(warnings,
				"Operations started outside Lima Desktop are followed since Lima "+lima.WatchMinimumVersion+".")
		}
	}
	b.warnings.SetText(strings.Join(warnings, "\n"))
	if len(warnings) == 0 {
		b.warnings.Hide()
	} else {
		b.warnings.Show()
	}
}
