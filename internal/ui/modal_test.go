package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

func TestStopModalUsesTheWarningActionInTheFooter(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		checkStopModalInTheme(t, choice)
	}
}

func checkStopModalInTheme(t *testing.T, choice themeChoice) {
	t.Helper()
	window := openWindow(t, runningAndStopped())
	fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	selectInstance(t, window, "web")

	opener := window.actions.button(lima.ActionStop)
	test.Tap(opener)
	cancel, stop := overlayKeyButton(t, window, "Cancel"), overlayKeyButton(t, window, "Stop")
	if cancel.Importance != widget.LowImportance || stop.Importance != widget.WarningImportance {
		t.Errorf("%s: unexpected button emphasis: Cancel %v, Stop %v", choice, cancel.Importance, stop.Importance)
	}
	if cancel.Icon != nil || stop.Icon != nil {
		t.Errorf("%s: confirmation buttons should only show their text", choice)
	}
	driver := fyne.CurrentApp().Driver()
	stopPos, cancelPos := driver.AbsolutePositionForObject(stop), driver.AbsolutePositionForObject(cancel)
	if stopPos.X <= cancelPos.X || stopPos.X+stop.Size().Width > minimumWidth ||
		stopPos.Y+stop.Size().Height > minimumHeight {
		t.Errorf("%s: Stop at %v (%v), Cancel at %v", choice, stopPos, stop.Size(), cancelPos)
	}

	test.Tap(cancel)
	if dialogIsOpen(window) || window.window.Canvas().Focused() != opener {
		t.Errorf("%s: Cancel did not close the modal and return focus", choice)
	}
}

func overlayKeyButton(t *testing.T, window *Window, text string) *keyButton {
	t.Helper()
	var found *keyButton
	walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
		if button, ok := object.(*keyButton); ok && button.Text == text {
			found = button
		}
	})
	if found == nil {
		t.Fatalf("missing button %q in overlay", text)
	}
	return found
}

func TestDeleteConfirmationsFitWithoutVerticalScroll(t *testing.T) {
	checkNoScroll := func(t *testing.T, name string, window *Window) {
		t.Helper()
		var checked bool
		walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
			scroll, ok := object.(*container.Scroll)
			if !ok {
				return
			}
			checked = true
			if need, have := scroll.Content.MinSize().Height, scroll.Size().Height; need > have {
				t.Errorf("%s: confirmation needs vertical scroll (content %v > viewport %v)", name, need, have)
			}
		})
		if !checked {
			t.Fatalf("%s: confirmation scroll container not found", name)
		}
	}

	wDisk := openWindow(t, diskServices())
	dDisk := openDisks(t, wDisk)
	dDisk.selectDisk("data")
	test.Tap(dDisk.remove)
	checkNoScroll(t, "delete disk", wDisk)

	wNet := openWindow(t, networkServices())
	dNet := openNetworks(t, wNet)
	dNet.selectNetwork("spare")
	test.Tap(dNet.remove)
	checkNoScroll(t, "delete network", wNet)

	wInst := openWindow(t, runningAndStopped())
	selectInstance(t, wInst, "db")
	test.Tap(wInst.actions.button(lima.ActionDelete))
	checkNoScroll(t, "delete instance", wInst)
}
