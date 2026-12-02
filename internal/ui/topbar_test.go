package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestTopBarIconsAndOrder(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))

	assertShows(t, window, "Lima Desktop")
	buttons := []*widget.Button{
		window.bar.theme.button(themeSystem),
		window.bar.theme.button(themeLight),
		window.bar.theme.button(themeDark),
		window.bar.refresh,
		window.bar.settings,
		window.bar.help,
	}
	driver := fyne.CurrentApp().Driver()
	previousRight := float32(0)
	for i, btn := range buttons {
		if btn.Text != "" || btn.Icon == nil {
			t.Errorf("top bar button %d: text=%q icon=%v", i, btn.Text, btn.Icon)
		}
		pos := driver.AbsolutePositionForObject(btn)
		if pos.X < previousRight || pos.X+btn.Size().Width > minimumWidth {
			t.Errorf("top bar button %d outside or out of order: pos=%v width=%v", i, pos, btn.Size().Width)
		}
		previousRight = pos.X + btn.Size().Width
	}
	if window.bar.settings.Icon.Name() != theme.SettingsIcon().Name() {
		t.Errorf("settings icon = %q, want %q", window.bar.settings.Icon.Name(), theme.SettingsIcon().Name())
	}
}

func TestEnvironmentSummaryInActivityFooter(t *testing.T) {
	fake := runningAndStopped()
	fake.home = "/home/user"
	window := openWindow(t, fake)

	const want = "Lima v2.3.0 | linux/x86_64 | ~/.lima"
	assertShows(t, window, want)
	if window.activity.envSummary.Text != want {
		t.Errorf("collapsed footer = %q, want %q", window.activity.envSummary.Text, want)
	}

	openActivity(window)
	assertShows(t, window, want)
	if window.activity.envSummary.Text != want {
		t.Errorf("expanded footer = %q, want %q", window.activity.envSummary.Text, want)
	}
}

func TestHelpDialogContentAndFocus(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		window.window.Resize(size)
		test.Tap(window.bar.help)
		assertShows(t, window, "Help", "Action icons", "Keyboard shortcuts", "Ctrl+R", "Ctrl+]",
			"Settings (gear) with Troubleshoot",
			"Closing Lima Desktop never stops virtual machines", "Lima documentation")
		assertHides(t, window, "wrench")

		closeBtn := findButton(t, window, "Close")
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(closeBtn)
		if pos.Y+closeBtn.Size().Height > size.Height {
			t.Errorf("%v: Close button ends at %v", size, pos.Y+closeBtn.Size().Height)
		}
		pressKey(window, fyne.KeyEscape)
		if dialogIsOpen(window) {
			t.Fatalf("%v: Help dialog stayed open after Escape", size)
		}
		if window.window.Canvas().Focused() != window.bar.help {
			t.Errorf("%v: focus did not return to Help button", size)
		}
	}
}

func TestDetailsMetadataValuesAreBold(t *testing.T) {
	window := openWindow(t, consoleServices())
	selectInstance(t, window, "web")
	for _, field := range []string{
		"Guest OS", "Architecture", "Virtualization driver",
		"Guest user", "SSH access", "Deletion protection", "Directory",
	} {
		label := window.details.values[field]
		if !label.TextStyle.Bold || label.SizeName != sizeDetailText {
			t.Errorf("%s: style=%+v size=%q", field, label.TextStyle, label.SizeName)
		}
	}
}
