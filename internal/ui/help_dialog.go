package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
)

const limaDocsURL = "https://lima-vm.io/docs/"

// showHelp opens a concise reference of the icon controls, keyboard shortcuts
// and official Lima documentation.
func (w *Window) showHelp(opener fyne.Focusable) {
	content := container.NewVBox(
		sectionTitle("Action icons"),
		wrappedLabel(
			"• Start (play), Stop (square), Restart (replay)\n"+
				"• Protect / Unprotect (padlock shows current state), Edit (pencil), Clone (two sheets), Snapshots (camera), Monitoring (activity pulse), Delete (trash)\n"+
				"• Display (monitor): opens the graphical screen of a running instance\n"+
				"• Top bar: System / Light / Dark theme  |  Disks (hard disk), Networks (connected nodes), Resources (activity pulse)  |  Refresh, Settings (gear) with Troubleshoot, Help (?)",
		),
		sectionTitle("Keyboard shortcuts"),
		wrappedLabel(
			"• Tab / Shift+Tab: move focus\n"+
				"• Up / Down: select instance in the list\n"+
				"• Space: activate focused button\n"+
				"• Enter / Esc: confirm or close dialog\n"+
				"• Ctrl+R: refresh instances\n"+
				"• Ctrl+]: detach from serial Console without stopping the VM",
		),
		sectionTitle("Good to know"),
		wrappedLabel("Closing Lima Desktop never stops virtual machines or open terminal sessions."),
		sectionTitle("Documentation"),
		documentationLink("Lima documentation", limaDocsURL),
	)
	area := dialog.NewCustom("Help", "Close", container.NewVScroll(content), w.window)
	showDialog(w.window, area, troubleshootHeight, opener, nil)
}
