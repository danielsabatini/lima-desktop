package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

// openDeleteDialog selects the stopped instance "db" and asks to delete it.
func openDeleteDialog(t *testing.T, fake *fakeServices) (*Window, *confirmEntry) {
	t.Helper()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionDelete))

	var entry *confirmEntry
	walkWindow(window, func(object fyne.CanvasObject) {
		if found, ok := object.(*confirmEntry); ok {
			entry = found
		}
	})
	if entry == nil {
		t.Fatalf("no name field in:\n%s", visibleText(window))
	}
	return window, entry
}

func TestDeleteRequiresTheExactName(t *testing.T) {
	fake := runningAndStopped()
	window, entry := openDeleteDialog(t, fake)
	confirm := findButton(t, window, "Delete")

	assertShows(t, window,
		"Delete instance db?", "This cannot be undone.", "Type the instance name to confirm", "limactl delete db")
	if window.window.Canvas().Focused() != entry {
		t.Error("the name field does not have the focus")
	}
	for _, typed := range []string{"", "d", "DB", "Db", " db", "db ", "db\t", "web", "dbb"} {
		entry.SetText(typed)
		if !confirm.Disabled() {
			t.Errorf("deletion enabled after typing %q", typed)
		}
	}
	entry.SetText("db")
	if confirm.Disabled() {
		t.Fatal("deletion disabled after typing the exact name")
	}

	// Enter in the field never deletes.
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnter})
	if !dialogIsOpen(window) || len(fake.ran) != 0 {
		t.Fatalf("Enter in the field: dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}

	test.Tap(confirm)

	if dialogIsOpen(window) || !slices.Equal(fake.ran, []string{"Delete db"}) {
		t.Fatalf("dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}
	assertShows(t, window, "Instance db was deleted", "Select an instance to see its details")
	if slices.ContainsFunc(window.listing.instances, func(i lima.Instance) bool { return i.Name == "db" }) {
		t.Error("the deleted instance is still listed")
	}
	test.Tap(findButton(t, window, "Dismiss"))
	assertHides(t, window, "Instance db was deleted")
}

func TestCancellingTheDeletionKeepsTheInstance(t *testing.T) {
	for name, cancel := range map[string]func(*testing.T, *Window, *confirmEntry){
		"cancel button": func(t *testing.T, w *Window, _ *confirmEntry) { test.Tap(findButton(t, w, "Cancel")) },
		"escape in the field": func(_ *testing.T, _ *Window, e *confirmEntry) {
			e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
		},
	} {
		t.Run(name, func(t *testing.T) {
			fake := runningAndStopped()
			window, entry := openDeleteDialog(t, fake)
			entry.SetText("db")

			cancel(t, window, entry)

			if dialogIsOpen(window) || len(fake.ran) != 0 || len(window.listing.instances) != 2 {
				t.Errorf("dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
			}
			if window.window.Canvas().Focused() != window.actions.button(lima.ActionDelete) {
				t.Error("focus did not return to the Delete button")
			}
		})
	}
}

func TestDeleteIsOnlyInTheDetailsPanel(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	assertHides(t, window, "Delete")
	selectInstance(t, window, "db")

	button := window.actions.button(lima.ActionDelete)
	if button.Disabled() || button.Importance != widget.DangerImportance {
		t.Errorf("Delete: disabled = %t, importance = %v", button.Disabled(), button.Importance)
	}
}

func TestProtectedAndRunningInstancesCannotBeDeleted(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[0].Protected = true
	window := openWindow(t, fake)

	selectInstance(t, window, "db")
	if !window.actions.button(lima.ActionDelete).Disabled() {
		t.Error("Delete is enabled for a protected instance")
	}
	assertShows(t, window, "Instance is protected against deletion")
	if got := window.details.value("Deletion protection"); got != "Protected" {
		t.Errorf("Deletion protection = %q", got)
	}

	selectInstance(t, window, "web")
	if !window.actions.button(lima.ActionDelete).Disabled() {
		t.Error("Delete is enabled for a running instance")
	}
	if got := window.details.value("Deletion protection"); got != "Not protected" {
		t.Errorf("Deletion protection = %q", got)
	}
}

func TestDetailsShowTheProblemsReportedByLima(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[0].State = lima.StateBroken
	fake.instances[0].Message = "driver stopped"
	fake.instances[0].Errors = []string{"no pid file"}
	window := openWindow(t, fake)

	selectInstance(t, window, "db")
	assertShows(t, window, "Lima reports a problem:", "driver stopped", "no pid file")

	selectInstance(t, window, "web")
	assertHides(t, window, "Lima reports a problem:", "no pid file")
}

func TestDeletionProgressAndFailure(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	fake.runErr = &lima.Error{Context: "delete instance db", Cause: "boom"}
	window, entry := openDeleteDialog(t, fake)
	entry.SetText("db")
	test.Tap(findButton(t, window, "Delete"))

	openActivity(window)
	assertShows(t, window, "Deleting… 00:00", "Deleting…")

	held[0]()
	assertShows(t, window, "db Error", "Show details")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Failed: Could not delete instance db: boom.")
	assertHides(t, window, "was deleted")
}

// pressFocused sends a key to the widget that has the focus, as the driver does.
func pressFocused(t *testing.T, window *Window, key fyne.KeyName) {
	t.Helper()
	focused := window.window.Canvas().Focused()
	if focused == nil {
		t.Fatal("nothing has the focus")
	}
	focused.TypedKey(&fyne.KeyEvent{Name: key})
}

func TestDeleteWithTheKeyboard(t *testing.T) {
	for _, key := range []fyne.KeyName{fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace} {
		t.Run(string(key), func(t *testing.T) {
			fake := runningAndStopped()
			window, entry := openDeleteDialog(t, fake)
			entry.SetText("db")
			window.window.Canvas().Focus(findFocusable(t, window, "Delete"))

			pressFocused(t, window, key)

			if !slices.Equal(fake.ran, []string{"Delete db"}) {
				t.Errorf("ran = %v", fake.ran)
			}
			if window.window.Canvas().Focused() != window.listing.widget {
				t.Error("focus did not move to the list")
			}
		})
	}
}

func TestDeleteDialogButtonsHandleTheKeyboard(t *testing.T) {
	fake := runningAndStopped()
	window, _ := openDeleteDialog(t, fake)

	// A disabled button does nothing.
	window.window.Canvas().Focus(findFocusable(t, window, "Delete"))
	pressFocused(t, window, fyne.KeyReturn)
	if !dialogIsOpen(window) || len(fake.ran) != 0 {
		t.Fatalf("dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}
	pressFocused(t, window, fyne.KeyEscape)
	if dialogIsOpen(window) {
		t.Fatal("Escape on the Delete button did not cancel")
	}

	test.Tap(window.actions.button(lima.ActionDelete))
	window.window.Canvas().Focus(findFocusable(t, window, "Cancel"))
	pressFocused(t, window, fyne.KeyReturn)
	if dialogIsOpen(window) || len(fake.ran) != 0 {
		t.Errorf("Enter on Cancel: dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}
}

// findFocusable returns the visible button of a dialog that has a label.
func findFocusable(t *testing.T, window *Window, label string) *keyButton {
	t.Helper()
	var found *keyButton
	walkWindow(window, func(object fyne.CanvasObject) {
		if button, ok := object.(*keyButton); ok && button.Text == label {
			found = button
		}
	})
	if found == nil {
		t.Fatalf("no button %q", label)
	}
	return found
}
