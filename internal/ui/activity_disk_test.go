package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func diskOperation(action lima.Action, state inventory.State) inventory.Operation {
	operation := inventory.Operation{
		Action: action, Target: inventory.TargetDisk, InstanceName: "data", State: state,
		StartedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	if state != inventory.StateRequested && state != inventory.StateRunning && state != inventory.StateConfirming {
		operation.FinishedAt = operation.StartedAt.Add(time.Second)
		operation.Result = &inventory.OperationResult{Outcome: inventory.OutcomeSucceeded, Message: "Succeeded"}
	}
	return operation
}

func TestDiskActionsHaveTheirOwnWords(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 5, 0, time.UTC)
	for action, words := range map[lima.Action][2]string{
		lima.ActionCreate:     {"Creating…", "Created"},
		lima.ActionDiskResize: {"Resizing…", "Resized"},
		lima.ActionDelete:     {"Deleting…", "Deleted"},
		lima.ActionDiskUnlock: {"Unlocking…", "Unlocked"},
	} {
		if got := statusText(diskOperation(action, inventory.StateRunning), now); got != words[0] {
			t.Errorf("%s running: %q", action, got)
		}
		if got := statusText(diskOperation(action, inventory.StateSucceeded), now); got != words[1] {
			t.Errorf("%s done: %q", action, got)
		}
	}
}

// The summary names the resource: a disk may be called like an instance.
func TestActivitySummaryNamesDisks(t *testing.T) {
	running := diskOperation(lima.ActionCreate, inventory.StateRunning)
	if got := activitySummary([]inventory.Operation{running}); got != "1 operation in progress" {
		t.Errorf("running = %q", got)
	}
	running.Steps = []inventory.Step{{Text: "Creating the disk"}}
	if got := activitySummary([]inventory.Operation{running}); got != "Disk data: Creating the disk" {
		t.Errorf("with a step = %q", got)
	}
	done := diskOperation(lima.ActionCreate, inventory.StateSucceeded)
	if got := activitySummary([]inventory.Operation{done}); got != "Disk data Created" {
		t.Errorf("done = %q", got)
	}
	instance := inventory.Operation{
		Action: lima.ActionStart, InstanceName: "data", State: inventory.StateSucceeded,
		Result: &inventory.OperationResult{Outcome: inventory.OutcomeSucceeded}, FinishedAt: done.FinishedAt,
	}
	if got := activitySummary([]inventory.Operation{instance}); got != "data Started" {
		t.Errorf("instance = %q", got)
	}
}

func TestActivityRowsShowTheTypeOfTheTarget(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 5, 0, time.UTC)
	row := newActivityRow(func(inventory.Operation, fyne.Focusable) {})
	row.show(diskOperation(lima.ActionDiskResize, inventory.StateSucceeded), now)
	if row.kind.Text != "Disk" || row.instance.Text != "data" || row.action.Text != "Resize" {
		t.Errorf("disk row = %q %q %q", row.kind.Text, row.instance.Text, row.action.Text)
	}
	row.show(inventory.Operation{Action: lima.ActionStart, InstanceName: "db", State: inventory.StateRunning}, now)
	if row.kind.Text != "Instance" || row.instance.Text != "db" {
		t.Errorf("instance row = %q %q", row.kind.Text, row.instance.Text)
	}
}

func TestActivityColumnsFitTheSmallestWindow(t *testing.T) {
	var total float32
	for _, width := range columnWidths {
		total += width
	}
	if total+minimumStatusWide > minimumWidth {
		t.Errorf("fixed columns %v + status %v exceed %v", total, minimumStatusWide, minimumWidth)
	}
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	openActivity(window)
	assertShows(t, window, "Time", "Type", "Name", "Action", "Status", "Duration")
}

func TestDisksButtonFollowsReadiness(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	if window.bar.disks.Disabled() {
		t.Error("Disks is disabled with Lima ready")
	}
	missing := runningAndStopped()
	missing.env = environment.Environment{Readiness: environment.LimaMissing}
	window = openWindow(t, missing)
	if !window.bar.disks.Disabled() || !window.bar.networks.Disabled() {
		t.Error("Disks or Networks is enabled without Lima")
	}
}

// A network may be called like a disk or an instance.
func TestActivityNamesNetworks(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 5, 0, time.UTC)
	done := diskOperation(lima.ActionDelete, inventory.StateSucceeded)
	done.Target = inventory.TargetNetwork
	if got := activitySummary([]inventory.Operation{done}); got != "Network data Deleted" {
		t.Errorf("summary = %q", got)
	}
	row := newActivityRow(func(inventory.Operation, fyne.Focusable) {})
	row.show(done, now)
	if row.kind.Text != "Network" || row.instance.Text != "data" || row.action.Text != "Delete" {
		t.Errorf("row = %q %q %q", row.kind.Text, row.instance.Text, row.action.Text)
	}
}
