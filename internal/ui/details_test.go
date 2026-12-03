package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

// The panel reads from the identification to the remaining details (FR-018).
func TestDetailsOrder(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	test.Tap(window.actions.button(lima.ActionStart))

	driver := fyne.CurrentApp().Driver()
	parts := []fyne.CanvasObject{
		window.details.header, window.actions.content,
		window.details.resources, window.details.others,
	}
	for i := 1; i < len(parts); i++ {
		upper, lower := parts[i-1], parts[i]
		end := driver.AbsolutePositionForObject(upper).Y + upper.Size().Height
		if start := driver.AbsolutePositionForObject(lower).Y; start < end {
			t.Errorf("part %d starts at %v, before part %d ends at %v", i, start, i-1, end)
		}
	}
	assertShows(t, window, "db", "Allocated CPUs", "Allocated memory", "Allocated disk", "Guest OS", "Directory")
}

func TestUnavailableReasonsAreGrouped(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	selectInstance(t, window, "web")
	assertShows(t, window, "Start, Delete, Edit, Clone and Snapshots: Not available while the instance is Running")

	selectInstance(t, window, "db")
	assertShows(t, window, "Stop, Restart, Shell, Console and Display: Not available while the instance is Stopped")
}

func TestReasonSharedByEveryAction(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionProtect))

	assertShows(t, window, "All actions: Another operation is in progress for this instance")
}

func TestActionNames(t *testing.T) {
	for want, actions := range map[string][]lima.Action{
		"Start":                  {lima.ActionStart},
		"Start and Stop":         {lima.ActionStart, lima.ActionStop},
		"Start, Stop and Delete": {lima.ActionStart, lima.ActionStop, lima.ActionDelete},
	} {
		if got := actionNames(actions); got != want {
			t.Errorf("actionNames(%v) = %q, want %q", actions, got, want)
		}
	}
}

func TestCommandsOfEveryActionInOneDialog(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	assertHides(t, window, "limactl")
	height := window.details.body.MinSize().Height

	test.Tap(window.actions.commands)

	assertShows(t, window, "CLI commands for web", "limactl start web", "limactl stop web",
		"limactl restart web", "limactl delete web", "Copy")
	if got := window.details.body.MinSize().Height; got != height {
		t.Errorf("the panel changed from %v to %v", height, got)
	}
	pressKey(window, fyne.KeyEscape)
	if dialogIsOpen(window) || len(fake.ran) != 0 {
		t.Errorf("dialog = %t, ran = %v", dialogIsOpen(window), fake.ran)
	}
	if window.window.Canvas().Focused() != window.actions.commands {
		t.Error("the focus did not return to the button")
	}
}

func TestNoCommandsForAnUnsafeName(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		sampleInstance("-unsafe", lima.StateStopped),
	}}
	window := openWindow(t, fake)

	selectInstance(t, window, "-unsafe")

	if window.actions.commands.Visible() {
		t.Error("commands offered for a name that is not safe to paste")
	}
}

// assertDetailsFit checks that everything above the information is on screen.
func assertDetailsFit(t *testing.T, window *Window, state string) {
	t.Helper()
	window.details.relayout()
	end := window.details.body.Position().Y + window.details.body.MinSize().Height
	if have := window.details.instance.Size().Height; end > have {
		t.Errorf("%s: the details end at %v and the panel has %v", state, end, have)
	}
}

// assertDetailsScrollALittle is for the smallest window with the activity area
// open, where the tabs make the details scroll by a few units (019, FR-008).
func assertDetailsScrollALittle(t *testing.T, window *Window, state string) {
	t.Helper()
	const limit = 32
	window.details.relayout()
	end := window.details.body.Position().Y + window.details.body.MinSize().Height
	if have := window.details.instance.Size().Height; end > have+limit {
		t.Errorf("%s: the details end at %v and the panel has %v", state, end, have)
	}
}

// The messages are below the details, so that nothing moves when their number
// of lines changes.
func TestMessagesDoNotMoveTheDetails(t *testing.T) {
	fake := runningAndStopped()
	fake.instances = append(fake.instances, sampleInstance("safe", lima.StateStopped))
	fake.instances[0].Protected = true
	fake.instances[0].Errors = []string{"the driver is not running"}
	window := openWindow(t, fake)
	driver := fyne.CurrentApp().Driver()
	positions := func(name string) []fyne.Position {
		selectInstance(t, window, name)
		var all []fyne.Position
		for _, object := range []fyne.CanvasObject{
			window.actions.button(lima.ActionStart), window.details.resources, window.details.others,
			window.details.information,
		} {
			all = append(all, driver.AbsolutePositionForObject(object))
		}
		return all
	}

	protected := positions("db")
	assertShows(t, window, "Instance information", "Use Unprotect first", "the driver is not running")
	if plain := positions("safe"); !slices.Equal(plain, protected) {
		t.Errorf("positions = %v, with more messages %v", plain, protected)
	}
	assertHides(t, window, "Use Unprotect first", "the driver is not running")

	reasons := driver.AbsolutePositionForObject(window.actions.reasons).Y
	if end := driver.AbsolutePositionForObject(window.details.others).Y + window.details.others.Size().Height; reasons < end {
		t.Errorf("the reasons start at %v, above the end of the details at %v", reasons, end)
	}
}

// In the smallest window only the information may need scrolling (004,
// FR-028).
func TestDetailsFitTheSmallestWindow(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	fake.instances[0].Dir = "/home/a-rather-long-user-name/.lima/an-instance-with-a-long-name"
	fake.guests = map[string]string{"web": "Debian GNU/Linux 13 (trixie)"}
	window := openWindow(t, fake)
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))

	selectInstance(t, window, "web")
	assertDetailsFit(t, window, "running")
	selectInstance(t, window, "db")
	assertDetailsFit(t, window, "stopped")

	test.Tap(window.actions.button(lima.ActionStart))
	assertDetailsFit(t, window, "starting")
	fake.instances[0].State = lima.StateStopped
	held[0]()
	assertDetailsFit(t, window, "succeeded")
}

// The frames are equally apart, side by side and one under the other.
func TestSpaceBetweenFrames(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")
	driver := fyne.CurrentApp().Driver()
	var tiles []*frame
	walk(window.details.resources, func(object fyne.CanvasObject) {
		if tile, ok := object.(*frame); ok {
			tiles = append(tiles, tile)
		}
	})
	if len(tiles) != 3 {
		t.Fatalf("tiles = %d, want 3", len(tiles))
	}

	upper, lower := window.details.resources, window.details.others
	below := driver.AbsolutePositionForObject(lower).Y -
		(driver.AbsolutePositionForObject(upper).Y + upper.Size().Height)
	if below != frameGap() || frameGap() < 2*theme.Padding() {
		t.Errorf("gap below the tiles = %v, want %v", below, frameGap())
	}
	for i := 1; i < len(tiles); i++ {
		left, right := tiles[i-1], tiles[i]
		beside := driver.AbsolutePositionForObject(right).X -
			(driver.AbsolutePositionForObject(left).X + left.Size().Width)
		if difference := beside - frameGap(); difference < -0.01 || difference > 0.01 {
			t.Errorf("gap between tiles = %v, want %v", beside, frameGap())
		}
		if difference := right.Size().Width - left.Size().Width; difference < -0.01 || difference > 0.01 {
			t.Errorf("tile widths = %v and %v", left.Size().Width, right.Size().Width)
		}
	}
	// The tiles use the same width as the frame below them.
	last := tiles[len(tiles)-1]
	end := driver.AbsolutePositionForObject(last).X + last.Size().Width
	want := driver.AbsolutePositionForObject(lower).X + lower.Size().Width
	if difference := end - want; difference < -0.01 || difference > 0.01 {
		t.Errorf("the tiles end at %v and the frame at %v", end, want)
	}
}

// The information is about the current state of the instance. What was done to
// it, including failures, belongs to the activity area (FR-029).
func TestInformationDoesNotRecordOperations(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	fake.runErr = &lima.Error{Context: "start instance db", Cause: "no space left", SuggestedAction: "Free some space"}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	texts := func() string {
		var all []string
		walk(window.details.information, func(object fyne.CanvasObject) {
			if label, ok := object.(*widget.Label); ok {
				all = append(all, label.Text)
			}
		})
		return strings.Join(all, "\n")
	}

	test.Tap(window.actions.button(lima.ActionStart))
	fake.clock = fake.clock.Add(time.Hour)
	window.render()
	// While it runs, only the reason of the unavailable actions changes.
	if got := texts(); !strings.Contains(got, "Another operation is in progress") ||
		strings.Contains(got, slowMessage) {
		t.Errorf("while running: %q", got)
	}

	held[0]()
	if got := texts(); strings.Contains(got, "no space left") || strings.Contains(got, "Failed") {
		t.Errorf("after a failure: %q", got)
	}
}
