package ui

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// displayServices has "web" running with the VNC display that Lima offers.
func displayServices() *fakeServices {
	fake := editableServices()
	fake.viewer = true
	for i := range fake.instances {
		if fake.instances[i].Name == "web" {
			fake.instances[i].Display, fake.instances[i].DisplayActive = "vnc", true
		}
	}
	return fake
}

func displayButton(window *Window) interface{ Disabled() bool } {
	return window.actions.button(lima.ActionDisplay)
}

func TestDisplayOpensTheViewerAndIsTracked(t *testing.T) {
	var log bytes.Buffer
	fake := displayServices()
	fake.logger = slog.New(slog.NewTextHandler(&log, nil))
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	if displayButton(window).Disabled() {
		t.Fatal("Display is disabled although everything is ready")
	}
	assertHides(t, window, "Display:")

	test.Tap(window.actions.button(lima.ActionDisplay))

	if len(fake.openedDisplays) != 1 || fake.openedDisplays[0].Name != "web" {
		t.Fatalf("opened = %+v", fake.openedDisplays)
	}
	openActivity(window)
	assertShows(t, window, "Display", inventory.ViewerLaunched)
	if !strings.Contains(log.String(), "action=Display instance=web") {
		t.Errorf("log = %s", log.String())
	}
	// Opening the viewer does not change the instance.
	if got := window.store.Snapshot().Instances; got[1].State != lima.StateRunning {
		t.Errorf("state = %s", got[1].State)
	}
	// And can be repeated once the first one is done.
	test.Tap(window.actions.button(lima.ActionDisplay))
	if len(fake.openedDisplays) != 2 {
		t.Errorf("opened = %d times", len(fake.openedDisplays))
	}
}

func TestDisplayFailureIsExplained(t *testing.T) {
	fake := displayServices()
	fake.openDisplayErr = errors.New("remote-viewer is not installed")
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	test.Tap(window.actions.button(lima.ActionDisplay))

	operation, _ := window.tracker.Operation("web")
	if operation.State != inventory.StateFailed || operation.Result.Cause != "remote-viewer is not installed" ||
		operation.Result.SuggestedAction == "" {
		t.Errorf("operation = %+v %+v", operation, operation.Result)
	}
}

func TestDisplayReasons(t *testing.T) {
	for name, scenario := range map[string]struct {
		change func(*fakeServices)
		want   string
	}{
		"ready":   {func(*fakeServices) {}, ""},
		"off":     {func(f *fakeServices) { f.instances[1].Display, f.instances[1].DisplayActive = "none", false }, inventory.DisplayOffReason},
		"unset":   {func(f *fakeServices) { f.instances[1].Display, f.instances[1].DisplayActive = "", false }, inventory.DisplayOffReason},
		"restart": {func(f *fakeServices) { f.instances[1].DisplayActive = false }, inventory.DisplayRestartReason},
		"viewer":  {func(f *fakeServices) { f.viewer = false }, inventory.ViewerMissingReasonFor(runtime.GOOS)},
		"other": {func(f *fakeServices) { f.instances[1].Display, f.instances[1].DisplayActive = "default", false },
			"This instance uses another display (default)."},
	} {
		t.Run(name, func(t *testing.T) {
			fake := displayServices()
			scenario.change(fake)
			window := openWindow(t, fake)
			selectInstance(t, window, "web")

			if scenario.want == "" {
				assertHides(t, window, "Display:")
				return
			}
			if !displayButton(window).Disabled() {
				t.Error("Display is enabled")
			}
			assertShows(t, window, "Display: "+scenario.want)
			test.Tap(window.actions.button(lima.ActionDisplay))
			if len(fake.openedDisplays) != 0 {
				t.Errorf("opened without the requirements: %+v", fake.openedDisplays)
			}
		})
	}
}

func TestDisplayNeedsARunningInstance(t *testing.T) {
	window := openWindow(t, displayServices())
	selectInstance(t, window, "db")
	if !displayButton(window).Disabled() {
		t.Error("Display is enabled while Stopped")
	}
	assertShows(t, window, "Stop, Restart, Shell, Console and Display: Not available while the instance is Stopped")
}

func TestDisplayCommandNeverShowsThePassword(t *testing.T) {
	fake := displayServices()
	dir := filepath.Join(t.TempDir(), "web")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"vncdisplay": "127.0.0.1:1", "vncpassword": "Zx9-secret"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fake.instances[1].Dir = dir
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	test.Tap(window.actions.commands)

	wantCommand := "remote-viewer vnc://127.0.0.1:5901"
	if runtime.GOOS == "darwin" {
		wantCommand = "open vnc://127.0.0.1:5901"
	}
	assertShows(t, window, wantCommand, filepath.Join(dir, "vncpassword"))
	if strings.Contains(visibleText(window), "Zx9-secret") {
		t.Error("the password is shown")
	}
}

func TestEditTurnsTheDisplayOnAndOff(t *testing.T) {
	fake := editableServices()
	fake.viewer = true
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	if d.display.Checked || d.display.Disabled() {
		t.Fatalf("checked = %t, disabled = %t", d.display.Checked, d.display.Disabled())
	}
	assertShows(t, window, "Graphical display (VNC)", displayNote)
	if !d.confirm.Disabled() {
		t.Error("Save is enabled without a change")
	}

	d.display.SetChecked(true)
	d.sections.Select(3)
	assertShows(t, window, `limactl edit --set '.video.display="vnc"' db`)
	if d.confirm.Disabled() {
		t.Fatal("Save is disabled")
	}
	test.Tap(d.confirm)
	if len(fake.edited) != 1 || fake.edited[0].Display != "vnc" || fake.instances[0].Display != "vnc" {
		t.Fatalf("edited = %+v, display = %q", fake.edited, fake.instances[0].Display)
	}
	operation, _ := window.tracker.Operation("db")
	if operation.State != inventory.StateSucceeded {
		t.Fatalf("operation = %+v %+v", operation, operation.Result)
	}

	d = openEdit(t, window, "db")
	if !d.display.Checked {
		t.Fatal("the box does not show the VNC display")
	}
	d.display.SetChecked(false)
	d.sections.Select(3)
	assertShows(t, window, `limactl edit --set '.video.display="none"' db`)
	test.Tap(d.confirm)
	if fake.instances[0].Display != "none" {
		t.Errorf("display = %q", fake.instances[0].Display)
	}
}

func TestEditKeepsAnotherDisplayUntilVNCIsChosen(t *testing.T) {
	fake := editableServices()
	fake.instances[0].Display = "default"
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	if d.display.Checked {
		t.Fatal("the box is checked for another display")
	}
	assertShows(t, window, "This instance uses another display (default). Check the box to use VNC instead.")
	if !d.confirm.Disabled() {
		t.Error("an untouched box asks for a change")
	}
	d.cpus.SetText("4")
	d.sections.Select(3)
	assertShows(t, window, "limactl edit --cpus=4 db")
	assertHides(t, window, "--set")

	d.sections.Select(0)
	d.display.SetChecked(true)
	d.sections.Select(3)
	assertShows(t, window, `--set '.video.display="vnc"'`)
}

func TestEditRenameAndDisplayTogether(t *testing.T) {
	fake := editableServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.name.SetText("db-gui")
	d.display.SetChecked(true)

	d.sections.Select(3)
	assertShows(t, window, `limactl rename --set '.video.display="vnc"' db db-gui`)
}

func TestGuestWithoutGraphicsIsWarned(t *testing.T) {
	fake := displayServices()
	fake.graphics = map[string]bool{"web": false}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	assertShows(t, window, noGraphicsNote)
	if displayButton(window).Disabled() {
		t.Error("the warning disabled Display")
	}
	if len(fake.graphicsQueries) != 1 {
		t.Errorf("queries = %v", fake.graphicsQueries)
	}
	// A known answer is not asked again.
	fake.poll(context.Background())
	if len(fake.graphicsQueries) != 1 {
		t.Errorf("asked again: %v", fake.graphicsQueries)
	}

	for name, setup := range map[string]func(*fakeServices){
		"with graphics": func(f *fakeServices) { f.graphics = map[string]bool{"web": true} },
		"unreachable":   func(f *fakeServices) { f.graphicsErr = errors.New("booting") },
		"no display":    func(f *fakeServices) { f.instances[1].Display, f.instances[1].DisplayActive = "none", false },
	} {
		other := displayServices()
		setup(other)
		w := openWindow(t, other)
		selectInstance(t, w, "web")
		assertHides(t, w, noGraphicsNote)
		_ = name
	}
}

func TestGuestGraphicsIsAskedAgainAfterAFailure(t *testing.T) {
	fake := displayServices()
	fake.graphicsErr = errors.New("booting")
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	assertHides(t, window, noGraphicsNote)

	fake.graphicsErr, fake.graphics = nil, map[string]bool{"web": false}
	fake.clock = fake.clock.Add(11 * time.Second)
	fake.poll(context.Background())
	assertShows(t, window, noGraphicsNote)
}

func TestResolutionNoteFollowsTheDisplay(t *testing.T) {
	fake := displayServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	assertShows(t, window, resolutionNote)

	selectInstance(t, window, "db")
	assertHides(t, window, resolutionNote)
	fake.instances[0].Display = "vnc"
	window.refresh()
	assertShows(t, window, resolutionNote)
}

func TestDisplayControlsFitWindowSizes(t *testing.T) {
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		fake := displayServices()
		window := openWindow(t, fake)
		window.window.Resize(size)
		selectInstance(t, window, "web")
		for _, action := range []lima.Action{lima.ActionShell, lima.ActionConsole, lima.ActionDisplay} {
			button := window.actions.button(action)
			position := fyne.CurrentApp().Driver().AbsolutePositionForObject(button)
			if position.X < 0 || position.X+button.Size().Width > size.Width ||
				position.Y+button.Size().Height > size.Height {
				t.Errorf("%v: %s at %v with %v", size, action, position, button.Size())
			}
		}
		window.Close()

		window = openWindow(t, fake)
		window.window.Resize(size)
		d := openEdit(t, window, "db")
		d.display.SetChecked(true)
		overlay := window.window.Canvas().Overlays().Top()
		if got := overlay.MinSize(); got.Width > size.Width || got.Height > size.Height {
			t.Errorf("%v: Edit needs %v", size, got)
		}
		window.Close()
	}
}

// The graphical display depends on the driver: VNC for QEMU, the window opened
// by Lima for vz, and nothing for krunkit.
func TestDisplayReasonsByDriver(t *testing.T) {
	for name, scenario := range map[string]struct {
		vmType, display string
		want            string
	}{
		"vz window on":  {"vz", "vz", inventory.DisplayInLimaWindowReason},
		"vz window off": {"vz", "none", inventory.DisplayVZOffReason},
		"krunkit":       {"krunkit", "none", inventory.DisplayKrunkitReason},
	} {
		t.Run(name, func(t *testing.T) {
			fake := displayServices()
			fake.instances[1].VMType, fake.instances[1].Display = scenario.vmType, scenario.display
			window := openWindow(t, fake)
			selectInstance(t, window, "web")

			if !displayButton(window).Disabled() {
				t.Error("Display is enabled")
			}
			assertShows(t, window, "Display: "+scenario.want)
			test.Tap(window.actions.button(lima.ActionDisplay))
			if len(fake.openedDisplays) != 0 {
				t.Errorf("opened a viewer for the display of Lima: %+v", fake.openedDisplays)
			}
		})
	}
}

func TestEditTurnsTheVZDisplayOnAndOff(t *testing.T) {
	fake := editableServices()
	fake.instances[0].VMType, fake.instances[0].Display = "vz", "none"
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	assertShows(t, window, "Graphical display", displayNoteVZ)
	assertHides(t, window, "Graphical display (VNC)", displayNote)
	if d.display.Checked || d.display.Disabled() {
		t.Fatalf("checked = %t, disabled = %t", d.display.Checked, d.display.Disabled())
	}

	d.display.SetChecked(true)
	d.sections.Select(3)
	assertShows(t, window, `limactl edit --set '.video.display="vz"' db`)
	test.Tap(d.confirm)
	if len(fake.edited) != 1 || fake.edited[0].Display != "vz" || fake.instances[0].Display != "vz" {
		t.Fatalf("edited = %+v, display = %q", fake.edited, fake.instances[0].Display)
	}

	d = openEdit(t, window, "db")
	if !d.display.Checked {
		t.Fatal("the box does not show the display of Lima")
	}
	d.display.SetChecked(false)
	d.sections.Select(3)
	assertShows(t, window, `limactl edit --set '.video.display="none"' db`)
}

// Lima accepts "default" for vz as the native window.
func TestEditShowsTheDefaultVZDisplayAsOn(t *testing.T) {
	fake := editableServices()
	fake.instances[0].VMType, fake.instances[0].Display = "vz", "default"
	d := openEdit(t, openWindow(t, fake), "db")

	if !d.display.Checked {
		t.Error("the box is not checked for the default display of vz")
	}
	assertHides(t, d.window, "uses another display")
}

func TestEditKeepsAnotherDisplayOfVZUntilTheWindowIsChosen(t *testing.T) {
	fake := editableServices()
	fake.instances[0].VMType, fake.instances[0].Display = "vz", "vnc"
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	if d.display.Checked {
		t.Fatal("the box is checked for another display")
	}
	assertShows(t, window, "This instance uses another display (vnc). Check the box to use the window of Lima instead.")
}

func TestEditOffersNoDisplayForKrunkit(t *testing.T) {
	fake := editableServices()
	fake.instances[0].VMType, fake.instances[0].Display = "krunkit", "none"
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")

	assertHides(t, window, "Graphical display")
	d.cpus.SetText("3")
	d.sections.Select(3)
	assertHides(t, window, ".video.display")
}
