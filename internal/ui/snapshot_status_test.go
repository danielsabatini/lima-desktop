package ui

import (
	"context"
	"errors"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

func snapshotField(window *Window) string { return window.details.snapshots.Text }

func highlighted(window *Window) bool {
	return window.actions.snapshots.Importance == widget.HighImportance
}

func TestSnapshotFieldFollowsTheState(t *testing.T) {
	fake := snapshotServices()
	var held []func()
	window := openWindow(t, fake)
	fake.held = &held

	selectInstance(t, window, "db")
	if snapshotField(window) != "Reading…" || highlighted(window) {
		t.Errorf("while reading: %q, highlighted = %t", snapshotField(window), highlighted(window))
	}
	held[len(held)-1]()
	if snapshotField(window) != "None" || highlighted(window) {
		t.Errorf("without snapshots: %q, highlighted = %t", snapshotField(window), highlighted(window))
	}

	selectInstance(t, window, "web")
	if snapshotField(window) != "When stopped" || highlighted(window) {
		t.Errorf("running: %q, highlighted = %t", snapshotField(window), highlighted(window))
	}
	fake.held = nil
	fake.snapshots = []string{"a", "a", "b"}
	selectInstance(t, window, "db")
	if snapshotField(window) != "3" || !highlighted(window) {
		t.Errorf("with snapshots: %q, highlighted = %t", snapshotField(window), highlighted(window))
	}

	fake.snapshotListErr = errors.New("raw disk")
	window.refresh()
	if snapshotField(window) != "Unavailable" || highlighted(window) {
		t.Errorf("failed: %q, highlighted = %t", snapshotField(window), highlighted(window))
	}
}

func TestSnapshotsAreReadOnlyForTheSelectedStoppedInstance(t *testing.T) {
	fake := snapshotServices("s1")
	window := openWindow(t, fake)
	if fake.snapshotListings != 0 {
		t.Fatalf("read without a selection: %d", fake.snapshotListings)
	}

	selectInstance(t, window, "web")
	if fake.snapshotListings != 0 {
		t.Errorf("read a running instance: %d", fake.snapshotListings)
	}
	selectInstance(t, window, "db")
	if fake.snapshotListings != 1 {
		t.Fatalf("selection read %d times", fake.snapshotListings)
	}

	// Automatic updates of the list do not read again.
	for range 5 {
		fake.poll(context.Background())
		window.render()
	}
	if fake.snapshotListings != 1 {
		t.Errorf("automatic updates read %d times", fake.snapshotListings)
	}

	// Selecting another instance and coming back reads again.
	selectInstance(t, window, "web")
	selectInstance(t, window, "db")
	if fake.snapshotListings != 2 {
		t.Errorf("reselection read %d times", fake.snapshotListings)
	}
}

func TestSnapshotFieldIsReadAgain(t *testing.T) {
	fake := snapshotServices("s1")
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	if snapshotField(window) != "1" || !highlighted(window) {
		t.Fatalf("start: %q", snapshotField(window))
	}

	// An operation of the application, whatever its outcome.
	d := openSnapshots(t, window, "db")
	d.name.SetText("s2")
	test.Tap(d.create)
	if snapshotField(window) != "1" {
		t.Errorf("during the operation: %q", snapshotField(window))
	}
	(*fake.heldOperations)[0]()
	if snapshotField(window) != "2" {
		t.Errorf("after creating: %q", snapshotField(window))
	}

	// A change made outside, found by the manual refresh.
	fake.snapshots = nil
	window.refresh()
	if snapshotField(window) != "None" || highlighted(window) {
		t.Errorf("after the refresh: %q, highlighted = %t", snapshotField(window), highlighted(window))
	}

	// The instance stops being stopped and becomes so again.
	fake.snapshots = []string{"x"}
	fake.instances[0].State = lima.StateRunning
	fake.poll(context.Background())
	if snapshotField(window) != "When stopped" {
		t.Errorf("while running: %q", snapshotField(window))
	}
	fake.instances[0].State = lima.StateStopped
	fake.poll(context.Background())
	if snapshotField(window) != "1" {
		t.Errorf("after stopping: %q", snapshotField(window))
	}
}

func TestSnapshotDialogFeedsTheField(t *testing.T) {
	fake := snapshotServices("s1")
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	fake.snapshots = []string{"s1", "s2", "s3"}

	openSnapshots(t, window, "db")

	if snapshotField(window) != "3" {
		t.Errorf("field = %q", snapshotField(window))
	}
}

func TestStaleSnapshotReadsAreDiscarded(t *testing.T) {
	fake := snapshotServices("s1")
	var held []func()
	window := openWindow(t, fake)
	fake.held = &held
	selectInstance(t, window, "db")
	stale := held[len(held)-1]

	// The reading in progress is replaced by a newer one.
	fake.snapshots = []string{"s1", "s2"}
	window.refresh()
	// The listing of the refresh starts the newer reading, among other work.
	for i := 1; i < len(held); i++ {
		held[i]()
	}
	if snapshotField(window) != "2" {
		t.Fatalf("newer reading: %q", snapshotField(window))
	}
	fake.snapshots = []string{"old"}
	stale()
	if snapshotField(window) != "2" {
		t.Errorf("the old reading changed the field: %q", snapshotField(window))
	}
}

func TestSnapshotFieldIgnoresAnotherInstance(t *testing.T) {
	fake := snapshotServices("s1")
	var held []func()
	window := openWindow(t, fake)
	fake.held = &held
	selectInstance(t, window, "db")
	read := held[len(held)-1]

	selectInstance(t, window, "web")
	read()

	if snapshotField(window) != "When stopped" || highlighted(window) {
		t.Errorf("web shows %q, highlighted = %t", snapshotField(window), highlighted(window))
	}
	selectInstance(t, window, "db")
	openStorage(window)
	if !slices.Contains(visibleTexts(window), "Reading…") && snapshotField(window) != "1" {
		t.Errorf("db shows %q", snapshotField(window))
	}
}

func visibleTexts(window *Window) []string {
	var texts []string
	walkWindow(window, func(object fyne.CanvasObject) {
		if label, ok := object.(*widget.Label); ok {
			texts = append(texts, label.Text)
		}
	})
	return texts
}

func TestSnapshotFieldFitsWindowSizes(t *testing.T) {
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		fake := snapshotServices("a", "b")
		window := openWindow(t, fake)
		window.window.Resize(size)
		selectInstance(t, window, "db")
		selectInstance(t, window, "web")

		field := window.details.snapshots
		driver := fyne.CurrentApp().Driver()
		position := driver.AbsolutePositionForObject(field)
		if position.X < 0 || position.X+field.MinSize().Width > size.Width {
			t.Errorf("%v: %q at %v needs %v", size, field.Text, position, field.MinSize())
		}
		window.Close()
	}
}
