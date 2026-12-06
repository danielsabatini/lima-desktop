package ui

import (
	"context"
	"testing"
	"time"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestRecognizedStartAppearsAndFinishes(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[0].State = lima.StateRunning
	window := openWindow(t, fake)
	t0 := fake.clock.Add(-20 * time.Second)

	fake.emit(lima.Event{
		Instance: "db", Time: t0, Step: 1, Total: 5, Description: "SSH connection",
	})
	fake.poll(context.Background())
	assertHides(t, window, "outside Lima Desktop")
	fake.poll(context.Background())

	// Conflict prevention keeps the start from being requested again.
	selectInstance(t, window, "db")
	if !window.actions.button(lima.ActionStart).Disabled() {
		t.Error("Start is enabled during a recognized start")
	}
	openActivity(window)
	assertShows(t, window, "Starting… (outside Lima Desktop)", "Step 1 of 5: SSH connection",
		"Another operation is in progress")

	// The recognized operation finishes when Lima reports running.
	fake.emit(lima.Event{Instance: "db", Time: t0.Add(30 * time.Second), Running: true})
	fake.poll(context.Background())

	assertShows(t, window, "db Started", "Started")
	assertHides(t, window, "outside Lima Desktop")
	if !window.actions.button(lima.ActionStop).Visible() || window.actions.button(lima.ActionStop).Disabled() {
		t.Error("Stop is not enabled after the start finished")
	}
}

func TestRecognizedStopAppears(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)

	fake.emit(lima.Event{Instance: "web", Time: fake.clock, Exiting: true})
	fake.poll(context.Background())
	fake.poll(context.Background())

	openActivity(window)
	assertShows(t, window, "Stopping… (outside Lima Desktop)")

	fake.instances[1].State = lima.StateStopped
	fake.poll(context.Background())
	assertShows(t, window, "web Stopped", "Stopped")
}

func TestOldLimaWarnsAboutExternalOperations(t *testing.T) {
	fake := runningAndStopped()
	fake.env.LimaVersion = "v2.0.0"
	window := openWindow(t, fake)

	assertShows(t, window, "Operations started outside Lima Desktop are followed since Lima 2.1.0.")
	if fake.watchers != 0 {
		t.Errorf("watchers = %d", fake.watchers)
	}

	// Starting with Lima 2.1.0, the warning is not shown.
	fake.env.LimaVersion = "v2.1.0"
	window.discover()
	assertHides(t, window, "followed since Lima 2.1.0")
	if fake.watchers != 1 {
		t.Errorf("watchers = %d", fake.watchers)
	}
}

func TestWatcherIsCancelledWhenEnvironmentChanges(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	first := fake.watchCtx

	fake.env.Readiness = environment.LimaMissing
	window.discover()

	if first.Err() == nil {
		t.Error("the old watcher was not cancelled")
	}
}
