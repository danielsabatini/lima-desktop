package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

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
		window.details.header, window.actions.content, window.feedback.content,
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
	assertShows(t, window, "Start and Delete: Not available while the instance is Running")

	selectInstance(t, window, "db")
	assertShows(t, window, "Stop and Restart: Not available while the instance is Stopped")
}

func TestReasonSharedByEveryAction(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))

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

// assertNoScroll checks that the whole panel is on screen.
func assertNoScroll(t *testing.T, window *Window, state string) {
	t.Helper()
	window.details.relayout()
	if need, have := window.details.instance.Content.MinSize().Height, window.details.instance.Size().Height; need > have {
		t.Errorf("%s: the panel needs %v and has %v", state, need, have)
	}
}

// Nothing needs scrolling in the smallest window (FR-019, SC-007).
func TestDetailsFitTheSmallestWindow(t *testing.T) {
	var held []func()
	fake := runningAndStopped()
	fake.heldOperations = &held
	fake.instances[0].Dir = "/home/a-rather-long-user-name/.lima/an-instance-with-a-long-name"
	fake.guests = map[string]string{"web": "Debian GNU/Linux 13 (trixie)"}
	window := openWindow(t, fake)
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))

	selectInstance(t, window, "web")
	assertNoScroll(t, window, "running")
	selectInstance(t, window, "db")
	assertNoScroll(t, window, "stopped")

	test.Tap(window.actions.button(lima.ActionStart))
	assertNoScroll(t, window, "starting")
	// The longest progress: late and already reported as running.
	fake.instances[0].State = lima.StateRunning
	fake.clock = fake.clock.Add(10 * time.Minute)
	window.refresh()
	assertShows(t, window, earlyRunningMessage, slowMessage)
	assertNoScroll(t, window, "slow start")

	fake.instances[0].State = lima.StateStopped
	held[0]()
	assertNoScroll(t, window, "succeeded")

	fake.runErr = &lima.Error{Context: "stop instance web", Cause: "limactl exited with code 1",
		SuggestedAction: "Check the diagnostic details and try again"}
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)
	held[1]()
	assertShows(t, window, "Show details")
	assertNoScroll(t, window, "failed")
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
