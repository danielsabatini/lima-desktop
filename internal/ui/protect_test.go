package ui

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func TestOnlyTheApplicableProtectionIsOffered(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[1].Protected = true
	window := openWindow(t, fake)

	selectInstance(t, window, "db")
	if !window.actions.button(lima.ActionProtect).Visible() || window.actions.button(lima.ActionUnprotect).Visible() {
		t.Error("expected only Protect button visible for unprotected instance")
	}
	assertShows(t, window, "Not protected")

	selectInstance(t, window, "web")
	if window.actions.button(lima.ActionProtect).Visible() || !window.actions.button(lima.ActionUnprotect).Visible() {
		t.Error("expected only Unprotect button visible for protected instance")
	}
	assertShows(t, window, "Protected", "Instance is protected against deletion")
}

func TestProtectRunsAtOnce(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionProtect))

	if dialogIsOpen(window) || !slices.Equal(fake.ran, []string{"Protect db"}) {
		t.Fatalf("actions = %v", fake.ran)
	}
	if !window.actions.button(lima.ActionUnprotect).Visible() {
		t.Error("Unprotect button is not visible after protecting")
	}
	assertShows(t, window, "db Protected", "Instance is protected against deletion")
	if !window.actions.button(lima.ActionDelete).Disabled() {
		t.Error("a protected instance can be deleted")
	}
}

func TestUnprotectAsksFirst(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[0].Protected = true
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionUnprotect))

	assertShows(t, window, "Unprotect instance db?", "The instance can be deleted after this.",
		"limactl unprotect db")
	pressKey(window, fyne.KeyEscape)
	if len(fake.ran) != 0 {
		t.Fatalf("actions = %v", fake.ran)
	}

	test.Tap(window.actions.button(lima.ActionUnprotect))
	pressKey(window, fyne.KeyReturn)

	if !slices.Equal(fake.ran, []string{"Unprotect db"}) || window.actions.button(lima.ActionDelete).Disabled() {
		t.Errorf("actions = %v", fake.ran)
	}
}

func TestCommandsIncludeProtection(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "db")

	test.Tap(window.actions.commands)

	assertShows(t, window, "limactl protect db", "limactl unprotect db")
}

func TestCreationDialogOffersProtection(t *testing.T) {
	window := openWindow(t, creatingServices())
	d := openCreation(t, window)

	if d.protect.Checked {
		t.Error("protection starts checked")
	}
	assertShows(t, window, "The disk grows as it is used.")
	d.sections.Select(1)
	assertShows(t, window, "Protect the instance against deletion")
	d.sections.Select(2)
	assertHides(t, window, "limactl protect")

	d.sections.Select(1)
	d.protect.SetChecked(true)
	d.sections.Select(2)
	assertShows(t, window, "limactl protect <name>")
	d.sections.Select(0)
	d.name.SetText("dev")
	d.sections.Select(2)
	assertShows(t, window, "template:default\nlimactl protect dev")
}

func TestCreationThenProtectionThenStart(t *testing.T) {
	for name, scenario := range map[string]struct {
		protect, start bool
		want           []string
	}{
		"both":         {true, true, []string{"Protect dev", "Start dev"}},
		"only protect": {true, false, []string{"Protect dev"}},
		"only start":   {false, true, []string{"Start dev"}},
		"neither":      {false, false, nil},
	} {
		t.Run(name, func(t *testing.T) {
			fake := creatingServices()
			window := openWindow(t, fake)
			d := openCreation(t, window)
			d.name.SetText("dev")
			d.protect.SetChecked(scenario.protect)
			d.start.SetChecked(scenario.start)

			test.Tap(d.confirm)

			if !slices.Equal(fake.ran, scenario.want) || len(window.followUps) != 0 {
				t.Errorf("actions = %v, pending = %v", fake.ran, window.followUps)
			}
		})
	}
}

func TestFailedCreationIsNotProtected(t *testing.T) {
	fake := creatingServices()
	fake.createErr = &lima.Error{Context: "create instance dev", Cause: "disk full"}
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")
	d.protect.SetChecked(true)

	test.Tap(d.confirm)

	if len(fake.ran) != 0 || len(window.followUps) != 0 {
		t.Errorf("actions = %v, pending = %v", fake.ran, window.followUps)
	}
}

// A protection that fails is reported and does not prevent the start.
func TestStartFollowsAFailedProtection(t *testing.T) {
	fake := creatingServices()
	fake.runErr = &lima.Error{Context: "protect instance dev", Cause: "read-only file system"}
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")
	d.protect.SetChecked(true)

	test.Tap(d.confirm)

	if !slices.Equal(fake.ran, []string{"Protect dev", "Start dev"}) {
		t.Errorf("actions = %v", fake.ran)
	}
}

// The top action bar uses icon-only buttons at every supported window size.
func TestTopActionBarUsesIconsAndFits(t *testing.T) {
	for _, protected := range []bool{false, true} {
		assertTopActionBarFits(t, protected)
	}
}

func assertTopActionBarFits(t *testing.T, protected bool) {
	t.Helper()
	fake := runningAndStopped()
	fake.instances[0].Protected = protected
	window := openWindow(t, fake)
	defer window.Close()
	selectInstance(t, window, "db")

	action := lima.ActionProtect
	if protected {
		action = lima.ActionUnprotect
	}
	button := window.actions.button(action)
	driver := fyne.CurrentApp().Driver()
	for _, width := range []float32{windowWidth, minimumWidth} {
		window.window.Resize(fyne.NewSize(width, minimumHeight))
		if button.Text != "" || button.Icon == nil {
			t.Errorf("width %v: text = %q, icon = %v", width, button.Text, button.Icon)
		}
		if needed := window.window.Content().MinSize().Width; needed > width {
			t.Errorf("width %v: the content needs %v", width, needed)
		}
		end := driver.AbsolutePositionForObject(window.actions.restartSurface).X +
			window.actions.restartSurface.Size().Width
		if end > width {
			t.Errorf("width %v: Restart ends at %v", width, end)
		}
		deleteX := driver.AbsolutePositionForObject(window.actions.button(lima.ActionDelete)).X
		startX := driver.AbsolutePositionForObject(window.actions.button(lima.ActionStart)).X
		if deleteX >= startX {
			t.Errorf("width %v: expected Delete (%v) left of Start (%v)", width, deleteX, startX)
		}
	}
}

// The padlock shows the state of the instance, and the name what the button does.
func TestProtectionIconShowsTheState(t *testing.T) {
	for protected, want := range map[bool]struct {
		action lima.Action
		icon   string
	}{
		false: {lima.ActionProtect, "_unlock.svg"},
		true:  {lima.ActionUnprotect, "_lock.svg"},
	} {
		fake := runningAndStopped()
		fake.instances[0].Protected = protected
		window := openWindow(t, fake)
		selectInstance(t, window, "db")

		if name := window.actions.button(want.action).Icon.Name(); !strings.HasSuffix(name, want.icon) {
			t.Errorf("protected %t: icon = %q, want %q", protected, name, want.icon)
		}
		window.Close()
	}
}
