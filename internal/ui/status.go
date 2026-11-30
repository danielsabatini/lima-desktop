package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"lima-desktop/internal/lima"
)

// statusIcon returns a different shape for each kind of state, so that colour is
// never the only way to tell them apart. The state is always shown as text too.
// Colours are the semantic ones of the theme.
func statusIcon(state lima.State) fyne.Resource {
	switch state {
	case lima.StateRunning:
		return theme.NewSuccessThemedResource(theme.MediaRecordIcon())
	case lima.StateStopped:
		return theme.NewThemedResource(theme.RadioButtonIcon())
	case lima.StateInstalling:
		return theme.NewThemedResource(theme.HistoryIcon())
	default:
		return theme.NewWarningThemedResource(theme.WarningIcon())
	}
}
