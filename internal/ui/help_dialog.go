package ui

import (
	"image/color"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/buildinfo"
)

const limaDocsURL = "https://lima-vm.io/docs/"

// refreshShortcutLabel names the key that refreshes the list. The shortcut of
// the window uses the default modifier of the system, which is Command on macOS
// and Control elsewhere (see window.go).
func refreshShortcutLabel(goos string) string {
	if goos == "darwin" {
		return "Command+R"
	}
	return "Ctrl+R"
}

// showHelp opens a concise reference of the icon controls, keyboard shortcuts
// and official Lima documentation, organized in sidebar sections.
func (w *Window) showHelp(opener fyne.Focusable) {
	if w.window.Canvas().Overlays().Top() != nil {
		return
	}
	var area *modalDialog
	closeDialog := func() { area.Hide() }

	iconsPage := modalFormPage(
		settingRow("Lifecycle", "Start (play), Stop (square), Restart (replay)", nil),
		widget.NewSeparator(),
		settingRow("Instance actions",
			"Protect / Unprotect (padlock shows current state), Edit (pencil), Clone (two sheets), Snapshots (camera), Monitoring (activity pulse), Delete (trash)",
			nil),
		widget.NewSeparator(),
		settingRow("Display", "Display (monitor): opens the graphical screen of a running instance", nil),
		widget.NewSeparator(),
		settingRow("Top bar",
			"System / Light / Dark theme  |  Disks (hard disk), Networks (connected nodes), Resources (activity pulse)  |  Refresh, Settings (gear) with Troubleshoot, Help (?)",
			nil),
	)

	shortcutRow := func(keys, meaning string) fyne.CanvasObject {
		key := widget.NewLabelWithStyle(keys, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true, Bold: true})
		minKey := canvas.NewRectangle(color.Transparent)
		minKey.SetMinSize(fyne.NewSize(148, 0))
		return container.NewBorder(nil, nil, container.NewStack(minKey, key), nil, wrappedCaption(meaning))
	}
	shortcutsPage := modalFormPage(modalTintedBox(container.NewVBox(
		shortcutRow("Tab / Shift+Tab", "Move focus"),
		widget.NewSeparator(),
		shortcutRow("Up / Down", "Select instance in the list"),
		widget.NewSeparator(),
		shortcutRow("Space", "Activate focused button"),
		widget.NewSeparator(),
		shortcutRow("Enter / Esc", "Confirm or close dialog"),
		widget.NewSeparator(),
		shortcutRow(refreshShortcutLabel(runtime.GOOS), "Refresh instances"),
		widget.NewSeparator(),
		shortcutRow("Ctrl+]", "Detach from serial Console without stopping the VM"),
	)))

	info := w.services.BuildInfo
	if info == (buildinfo.Info{}) {
		info = buildinfo.Current()
	} else {
		info = info.Normalized()
	}
	aboutValue := func(label string) fyne.CanvasObject {
		v := widget.NewLabel(label)
		v.Selectable = true
		v.SizeName = sizeDetailText
		v.TextStyle = fyne.TextStyle{Bold: true}
		v.Wrapping = fyne.TextWrapBreak
		return v
	}
	aboutField := func(title, value string) fyne.CanvasObject {
		return tightBox(captionLabel(title), aboutValue(value))
	}
	aboutPage := modalFormPage(
		modalTintedBox(compactBox(
			sectionTitle("About Lima Desktop"),
			container.NewGridWithColumns(2,
				aboutField("Version", info.Version),
				aboutField("Platform", info.Platform()),
			),
			container.NewGridWithColumns(2,
				aboutField("Commit", info.Commit),
				aboutField("Built (UTC)", info.BuildTime),
			),
		)),
		modalTintedBox(compactBox(
			sectionTitle("Good to know"),
			wrappedLabel("Closing Lima Desktop never stops virtual machines or open terminal sessions."),
		)),
		widget.NewSeparator(),
		settingRow("Documentation", "Official Lima guides, templates and CLI reference",
			documentationLink("Lima documentation", limaDocsURL)),
	)

	pages := container.NewStack(iconsPage, shortcutsPage, aboutPage)
	sections := []modalSection{
		{name: "Action icons", summary: "Instance controls and top bar buttons"},
		{name: "Keyboard shortcuts", summary: "Navigate and act without the mouse"},
		{name: "About & Docs", summary: "Good to know and official Lima documentation"},
	}
	title, subtitle := modalTitle("")
	list := modalSectionList(sections, title, subtitle, pages, closeDialog)
	sidebar := modalSidebar("Help", "Reference & shortcuts", settingsSectionWidth, list)
	area = newModal(w.window, title, subtitle, pages, sidebar, widget.MediumImportance, closeAction)
	showSizedDialog(w.window, area, fyne.NewSize(660, 490), opener, nil)
}
