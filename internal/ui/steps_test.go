package ui

import (
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

// reportedSteps are the ones the fake services report in each operation.
func reportedSteps() []lima.Step {
	return []lima.Step{
		{Key: "file image", Text: "Downloading the system image: not in the cache yet"},
		{Key: "disk", Text: "Preparing the disk"},
	}
}

// marks returns the mark of each visible step of an operation, oldest first.
func marks(row *activityRow) []stepMark {
	var all []stepMark
	for _, line := range row.lines[:row.visibleSteps] {
		all = append(all, line.mark)
	}
	return all
}

// listed returns the status of each line of the area, from top to bottom.
func listed(window *Window) []string {
	var statuses []string
	for _, object := range window.activity.rows.Objects {
		for _, row := range window.activity.byID {
			if row.content == object {
				statuses = append(statuses, row.status.Text)
			}
			for _, line := range row.lines {
				if line.content == object {
					statuses = append(statuses, line.text.Text)
				}
			}
		}
	}
	return statuses
}

// stepping opens a window with a creation that reports steps and is held after
// reporting them.
func stepping(t *testing.T, fake *fakeServices) (*Window, *createDialog) {
	t.Helper()
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")
	d.start.SetChecked(false)
	return window, d
}

func TestStepsAreShownWhileTheOperationRuns(t *testing.T) {
	fake := creatingServices()
	fake.steps = reportedSteps()
	var window *Window
	// Observed from inside the command, while it runs.
	fake.duringSteps = func() {
		fake.clock = fake.clock.Add(7 * time.Second)
		window.render()
		openActivity(window)
		assertShows(t, window, "dev: Preparing the disk", "Downloading the system image: not in the cache yet",
			"Preparing the disk", "00:07")
		assertHides(t, window, "Show steps", "Show details")
		if got := marks(window.activity.row(0)); !slices.Equal(got, []stepMark{stepDone, stepCurrent}) {
			t.Errorf("marks = %v", got)
		}
		// Each step is a whole line, the newest on top, above its operation.
		want := []string{"Preparing the disk", "Downloading the system image: not in the cache yet", "Creating…"}
		if got := listed(window); !slices.Equal(got, want) {
			t.Errorf("lines = %q, want %q", got, want)
		}
		line := window.activity.row(0).lines[1]
		if line.instance.Text != "dev" || line.action.Text != "Create" || line.started.Text == "" {
			t.Errorf("line = %q %q %q", line.started.Text, line.instance.Text, line.action.Text)
		}
	}
	window, d := stepping(t, fake)

	test.Tap(d.confirm)

	if len(fake.created) != 1 {
		t.Fatal("nothing was created")
	}
}

func TestStepsOfASuccessAreCollapsed(t *testing.T) {
	fake := creatingServices()
	fake.steps = reportedSteps()
	window, d := stepping(t, fake)
	test.Tap(d.confirm)
	openActivity(window)

	assertShows(t, window, "Created", "Show steps", "dev Created")
	assertHides(t, window, "Preparing the disk")
	if got := listed(window); !slices.Equal(got, []string{"Created"}) {
		t.Errorf("collapsed = %q", got)
	}

	test.Tap(findButton(t, window, "Show steps"))

	assertShows(t, window, "Preparing the disk", "Hide steps")
	if got := listed(window); len(got) != 3 || got[2] != "Created" {
		t.Errorf("expanded = %q", got)
	}
	// A refresh keeps the choice.
	window.render()
	assertShows(t, window, "Preparing the disk")

	test.Tap(findButton(t, window, "Hide steps"))

	assertHides(t, window, "Preparing the disk")
	if got := listed(window); !slices.Equal(got, []string{"Created"}) {
		t.Errorf("hidden = %q", got)
	}
}

func TestStepsOfAFailureStayVisible(t *testing.T) {
	fake := creatingServices()
	fake.steps = reportedSteps()
	fake.createErr = &lima.Error{Context: "create instance dev", Cause: "disk full"}
	window, d := stepping(t, fake)

	test.Tap(d.confirm)

	assertShows(t, window, "Error", "Show details", "Preparing the disk")
	assertHides(t, window, "Show steps")
	if got := marks(window.activity.row(0)); !slices.Equal(got, []stepMark{stepDone, stepFailed}) {
		t.Errorf("marks = %v", got)
	}
}

func TestStepsOfAStartAreShown(t *testing.T) {
	fake := runningAndStopped()
	fake.steps = []lima.Step{{Key: "boot", Text: "Booting the virtual machine"}}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	test.Tap(window.actions.button(lima.ActionStart))
	openActivity(window)
	test.Tap(findButton(t, window, "Show steps"))

	assertShows(t, window, "Booting the virtual machine")
}

// The current step is read in the summary even with the area collapsed.
func TestSummaryNamesTheOnlyOperation(t *testing.T) {
	fake := creatingServices()
	fake.steps = reportedSteps()[:1]
	var window *Window
	fake.duringSteps = func() {
		assertShows(t, window, "dev: Downloading the system image: not in the cache yet")
		if window.activity.open {
			t.Error("a step opened the area")
		}
	}
	window, d := stepping(t, fake)

	test.Tap(d.confirm)
}

func TestLongStepsFitTheSmallestWindow(t *testing.T) {
	fake := creatingServices()
	fake.steps = []lima.Step{{Key: "x", Text: "Final step 1 of 1: " +
		"boot scripts must have finished and every probe of the template must succeed before it is ready"}}
	window, d := stepping(t, fake)
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	test.Tap(d.confirm)
	openActivity(window)
	test.Tap(findButton(t, window, "Show steps"))

	line := window.activity.row(0).lines[0]
	right := fyne.CurrentApp().Driver().AbsolutePositionForObject(line.duration).X + line.duration.Size().Width
	if right > minimumWidth || line.text.Position().X+line.text.Size().Width > line.duration.Position().X {
		t.Errorf("the step does not fit: duration ends at %v", right)
	}
}
