package ui

import (
	"errors"
	"net/url"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestSettingsOpensWithTroubleshootSelectedAndContent(t *testing.T) {
	fake := runningAndStopped()
	fake.logFile = "/home/user/.local/state/lima-desktop/lima-desktop.log"
	fake.runErr = &lima.Error{Context: "start instance db", Cause: "boom"}
	fake.diagnostic = lima.Diagnostic{ExitCode: 1, Messages: []string{"qemu failed"}}
	app := test.NewTempApp(t)
	services := fake.services()
	services.Warnings = []string{"Application warning"}
	window := newWindow(app, services, fake.dispatcher())
	t.Cleanup(window.Close)
	window.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	window.Start()
	var opened []*url.URL
	window.openURL = func(address *url.URL) error {
		opened = append(opened, address)
		return nil
	}

	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))

	test.Tap(window.bar.settings)
	assertShows(t, window, "Settings", "Troubleshoot", fake.logFile,
		"Last failure", "qemu failed", "Warnings", "Application warning",
		"Open logs folder", "Check environment again")

	test.Tap(findButton(t, window, "Open logs folder"))
	if len(opened) != 1 || opened[0].String() != "file:///home/user/.local/state/lima-desktop" {
		t.Errorf("opened = %v", opened)
	}
	window.openURL = func(*url.URL) error { return errors.New("no file manager") }
	test.Tap(findButton(t, window, "Open logs folder"))
	assertShows(t, window, folderFailure)

	test.Tap(findButton(t, window, "Check environment again"))
	if dialogIsOpen(window) || fake.discoveries != 2 {
		t.Errorf("dialog = %t, discoveries = %d", dialogIsOpen(window), fake.discoveries)
	}
}

func TestSettingsBusyStateDisablesCheckButton(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.held = &held
	window := openWindow(t, fake)

	test.Tap(window.bar.settings)
	check := findButton(t, window, checkingLabel)
	if !check.Disabled() {
		t.Error("check button should be disabled while discovery is in progress")
	}
	test.Tap(findButton(t, window, "Close"))
	fake.held = nil
	for len(held) > 0 {
		work := held[0]
		held = held[1:]
		work()
	}
}

func TestSettingsCloseAndTabNavigationReturnFocus(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	// Close with button returns focus to Settings button.
	test.Tap(window.bar.settings)
	test.Tap(findButton(t, window, "Close"))
	if dialogIsOpen(window) {
		t.Fatal("Settings stayed open after Close")
	}
	if window.window.Canvas().Focused() != window.bar.settings {
		t.Errorf("focus after Close = %v, want Settings button", window.window.Canvas().Focused())
	}

	// Tab reaches the sections list, and Escape closes even while the list has focus.
	test.Tap(window.bar.settings)
	overlay := window.window.Canvas().Overlays().Top()
	var sections *keyList
	walk(overlay, func(object fyne.CanvasObject) {
		if list, ok := object.(*keyList); ok {
			sections = list
		}
	})
	if sections == nil {
		t.Fatal("sections list not found in Settings dialog")
	}
	reachedList := false
	for range 12 {
		window.window.Canvas().FocusNext()
		if window.window.Canvas().Focused() == sections {
			reachedList = true
			break
		}
	}
	if !reachedList {
		t.Fatal("Tab navigation never reached sections list")
	}
	sections.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	sections.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if dialogIsOpen(window) {
		t.Fatal("Settings stayed open after Escape on sections list")
	}
	if window.window.Canvas().Focused() != window.bar.settings {
		t.Errorf("focus after Escape = %v, want Settings button", window.window.Canvas().Focused())
	}
}

func TestSettingsHeaderCloseReturnsFocus(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	test.Tap(window.bar.settings)
	var closeButton *keyButton
	walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
		if button, ok := object.(*keyButton); ok && button.Text == "" && button.Icon == theme.CancelIcon() {
			closeButton = button
		}
	})
	if closeButton == nil {
		t.Fatal("Settings has no close button in its header")
	}
	test.Tap(closeButton)
	if dialogIsOpen(window) || window.window.Canvas().Focused() != window.bar.settings {
		t.Error("the header button did not close Settings and return focus")
	}
}

func TestSettingsFitsWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight),
			fyne.NewSize(windowWidth, windowHeight),
		} {
			fake := runningAndStopped()
			fake.logFile = "/home/user/.local/state/lima-desktop/lima-desktop.log"
			window := openWindow(t, fake)
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)

			test.Tap(window.bar.settings)
			overlay := window.window.Canvas().Overlays().Top()
			if overlay == nil {
				t.Fatalf("%s %v: Settings dialog did not open", choice, size)
			}
			driver := fyne.CurrentApp().Driver()
			closeBtn := findButton(t, window, "Close")
			end := driver.AbsolutePositionForObject(closeBtn).Add(closeBtn.Size())
			if end.X > size.Width || end.Y > size.Height {
				t.Errorf("%s %v: Close button ends at %v", choice, size, end)
			}
			if size.Width == minimumWidth && size.Height == minimumHeight {
				assertDialogFits(t, window)
			}
			pressKey(window, fyne.KeyEscape)
		}
	}
}

func TestSettingsAvailableInSetupViewAndNotDuplicated(t *testing.T) {
	fake := &fakeServices{
		env: environment.Environment{
			HostOS: "linux", HostArch: "x86_64", Readiness: environment.LimaMissing,
		},
	}
	window := openWindow(t, fake)

	test.Tap(window.bar.settings)
	assertShows(t, window, "Settings", "Troubleshoot", "No recent failures")

	// Triggering Settings again while already open does not push a second dialog.
	window.openSettings()
	if got := len(window.window.Canvas().Overlays().List()); got != 1 {
		t.Errorf("overlay count = %d, want 1", got)
	}
}
