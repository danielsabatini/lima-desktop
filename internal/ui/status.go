package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"lima-desktop/internal/lima"
)

// Original status icons drawn as pure SVG paths so Fyne's renderer preserves
// crisp geometry in both light and dark themes.
const (
	vmGlyph        = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" fill-rule="evenodd" d="M4 3h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-6v2h3v2H7v-2h3v-2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zm0 2v10h16V5H4z"/></svg>`
	vmRunningGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" fill-rule="evenodd" d="M4 3h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-6v2h3v2H7v-2h3v-2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zm6 4.5v5l4.5-2.5L10 7.5z"/></svg>`
	vmStoppedGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" fill-rule="evenodd" d="M4 3h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-6v2h3v2H7v-2h3v-2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zm0 2v10h16V5H4zm5 4h6v2H9V9z"/></svg>`
)

// instanceIcon is the neutral monitor silhouette used when no instance is
// selected, without a running or stopped indicator inside the screen.
func instanceIcon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("instance.svg", []byte(vmGlyph)))
}

// statusIcon returns a different shape for each kind of state, so that colour is
// never the only way to tell them apart. The state is always shown as text too.
// Colours are the semantic ones of the theme.
func statusIcon(state lima.State) fyne.Resource {
	switch state {
	case lima.StateRunning:
		return theme.NewSuccessThemedResource(fyne.NewStaticResource("status-running.svg", []byte(vmRunningGlyph)))
	case lima.StateStopped:
		return theme.NewColoredResource(
			fyne.NewStaticResource("status-stopped.svg", []byte(vmStoppedGlyph)),
			theme.ColorNameDisabled,
		)
	case lima.StateInstalling:
		return theme.NewThemedResource(theme.HistoryIcon())
	default:
		return theme.NewWarningThemedResource(theme.WarningIcon())
	}
}
