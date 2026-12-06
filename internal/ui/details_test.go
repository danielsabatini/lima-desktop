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
		window.details.resources, window.details.access, window.details.others,
		window.details.information,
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

// assertDetailsFit checks that everything above the information is on screen,
// and that nothing is wider than the panel.
func assertDetailsFit(t *testing.T, window *Window, state string) {
	t.Helper()
	window.details.relayout()
	end := window.details.body.Position().Y + window.details.body.MinSize().Height
	if have := window.details.instance.Size().Height; end > have {
		t.Errorf("%s: the details end at %v and the panel has %v", state, end, have)
	}
	width := window.details.panel.MinSize().Width + 2*frameGap()
	if have := window.details.instance.Size().Width; width > have {
		t.Errorf("%s: the details need a width of %v and the panel has %v", state, width, have)
	}
}

// assertDetailsScrollALittle is for the smallest window with the activity area
// open, where the details scroll: the tabs (019, FR-008) and the tiles in two
// lines (032, FR-011).
func assertDetailsScrollALittle(t *testing.T, window *Window, state string) {
	t.Helper()
	const limit = 90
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

// samePosition ignores the rounding of the layout.
func samePosition(a, b float32) bool { return a-b > -0.01 && a-b < 0.01 }

// assertFrameGaps checks that each part is a frame gap below the one before it.
func assertFrameGaps(t *testing.T, parts ...fyne.CanvasObject) {
	t.Helper()
	driver := fyne.CurrentApp().Driver()
	for i := 1; i < len(parts); i++ {
		upper, next := parts[i-1], parts[i]
		below := driver.AbsolutePositionForObject(next).Y -
			(driver.AbsolutePositionForObject(upper).Y + upper.Size().Height)
		if !samePosition(below, frameGap()) || frameGap() < 2*theme.Padding() {
			t.Errorf("gap above part %d = %v, want %v", i, below, frameGap())
		}
	}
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
	if len(tiles) != 4 {
		t.Fatalf("tiles = %d, want 4", len(tiles))
	}

	// The access buttons are between the tiles and the frame of the tabs.
	lower := window.details.others
	assertFrameGaps(t, window.details.resources, window.details.access, lower, window.details.information)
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

// The access to the instance is outside the tabs, the same on all of them.
func TestAccessButtonsAreAboveTheTabs(t *testing.T) {
	window := openWindow(t, tabServices())
	selectInstance(t, window, "web")
	driver := fyne.CurrentApp().Driver()
	shell := window.actions.button(lima.ActionShell)
	before := driver.AbsolutePositionForObject(shell)

	walk(window.details.others, func(object fyne.CanvasObject) {
		if button, ok := object.(*widget.Button); ok && (button == shell || button == window.actions.commands) {
			t.Errorf("%q is inside the frame of the tabs", button.Text)
		}
	})
	for _, tab := range []detailTab{tabStorage, tabNetwork, tabOverview} {
		test.Tap(&window.details.tabs.button(tab).Button)
		if after := driver.AbsolutePositionForObject(shell); after != before || !shell.Visible() {
			t.Errorf("tab %v: Shell moved from %v to %v", tab, before, after)
		}
	}
}

// The fourth tile names the network in full in both window sizes and themes.
func TestConnectedNetworkTileIsNotCut(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			fake := runningAndStopped()
			fake.instances[0].Networks = []lima.InstanceNetwork{{VZNAT: true}}
			window := openWindow(t, fake)
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			selectInstance(t, window, "db")
			window.details.relayout()
			assertShows(t, window, "Connected network", "Default +1")
			for _, field := range []string{
				"Allocated CPUs", "Allocated memory", "Allocated disk", connectedNetworkTitle,
			} {
				value := window.details.values[field]
				text := fyne.MeasureText(value.Text, theme.Size(value.SizeName), value.TextStyle).Width
				if room := value.Size().Width - 2*theme.InnerPadding(); text > room {
					t.Errorf("%s %v: %q needs %v and has %v", choice, size, value.Text, text, room)
				}
			}
			assertDetailsFit(t, window, string(choice)+" tiles")
		}
	}
}

// The tiles share one line when they fit it, and two lines otherwise.
func TestTilesWrapInANarrowPanel(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")
	driver := fyne.CurrentApp().Driver()
	lines := func() int {
		tops := map[float32]bool{}
		walk(window.details.resources, func(object fyne.CanvasObject) {
			if tile, ok := object.(*frame); ok {
				tops[driver.AbsolutePositionForObject(tile).Y] = true
			}
		})
		return len(tops)
	}

	for _, step := range []struct {
		size fyne.Size
		want int
	}{
		{fyne.NewSize(windowWidth, windowHeight), 1},
		{fyne.NewSize(minimumWidth, minimumHeight), 2},
		{fyne.NewSize(windowWidth, windowHeight), 1},
	} {
		window.window.Resize(step.size)
		if got := lines(); got != step.want {
			t.Errorf("%v: the tiles take %d lines, want %d", step.size, got, step.want)
		}
		// The parts below follow the height of the tiles.
		assertFrameGaps(t, window.details.resources, window.details.access, window.details.others)
	}
}

// The access buttons are the columns of the tiles: same width and gap. With the
// tiles in two lines, each one spans two buttons.
func TestAccessButtonsAlignWithTheTiles(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	selectInstance(t, window, "web")
	driver := fyne.CurrentApp().Driver()
	edges := func(object fyne.CanvasObject) (left, right float32) {
		left = driver.AbsolutePositionForObject(object).X
		return left, left + object.Size().Width
	}
	buttons := []fyne.CanvasObject{
		window.actions.button(lima.ActionShell), window.actions.button(lima.ActionConsole),
		window.actions.button(lima.ActionDisplay), window.actions.commands,
	}

	for size, perTile := range map[fyne.Size]int{
		fyne.NewSize(windowWidth, windowHeight): 1, fyne.NewSize(minimumWidth, minimumHeight): 2,
	} {
		window.window.Resize(size)
		var tiles []fyne.CanvasObject
		walk(window.details.resources, func(object fyne.CanvasObject) {
			if tile, ok := object.(*frame); ok {
				tiles = append(tiles, tile)
			}
		})
		for i := 1; i < len(buttons); i++ {
			_, end := edges(buttons[i-1])
			if start, _ := edges(buttons[i]); !samePosition(start-end, frameGap()) {
				t.Errorf("%v: gap between buttons = %v, want %v", size, start-end, frameGap())
			}
		}
		for i := range len(buttons) / perTile {
			left, right := edges(tiles[i])
			first, _ := edges(buttons[i*perTile])
			_, last := edges(buttons[(i+1)*perTile-1])
			if !samePosition(left, first) || !samePosition(right, last) {
				t.Errorf("%v: tile %d spans %v to %v, its buttons %v to %v", size, i, left, right, first, last)
			}
		}
	}
}
