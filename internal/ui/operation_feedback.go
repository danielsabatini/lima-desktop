package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// slowMessage explains the warning of an operation that takes long.
const slowMessage = "This is taking longer than usual. Lima is still working."

const (
	errorStatus   = "Error"
	warningStatus = "Warning"
)

// progressLabel describes an action while it runs.
func progressLabel(action lima.Action) string {
	switch action {
	case lima.ActionCreate:
		return "Creating…"
	case lima.ActionEdit:
		return "Editing…"
	case lima.ActionRename:
		return "Renaming…"
	case lima.ActionClone:
		return "Cloning…"
	case lima.ActionShell:
		return "Launching terminal…"
	case lima.ActionConsole:
		return "Launching console…"
	case lima.ActionDisplay:
		return "Launching viewer…"
	case lima.ActionProtect:
		return "Protecting…"
	case lima.ActionUnprotect:
		return "Unprotecting…"
	case lima.ActionStart:
		return "Starting…"
	case lima.ActionStop:
		return "Stopping…"
	case lima.ActionDelete:
		return "Deleting…"
	case lima.ActionDiskResize:
		return "Resizing…"
	case lima.ActionDiskUnlock:
		return "Unlocking…"
	default:
		return "Restarting…"
	}
}

// snapshotVerbs are the words of a snapshot action while it runs and after it
// succeeded.
var snapshotVerbs = map[lima.Action][2]string{
	lima.ActionSnapshotCreate: {"Creating", "created"},
	lima.ActionSnapshotApply:  {"Applying", "applied"},
	lima.ActionSnapshotDelete: {"Deleting", "deleted"},
}

// runningLabel describes an operation while it runs, naming its snapshot.
func runningLabel(operation inventory.Operation) string {
	if verbs, ok := snapshotVerbs[operation.Action]; ok {
		return verbs[0] + " " + operation.Snapshot + "…"
	}
	return progressLabel(operation.Action)
}

// doneLabel names an operation that succeeded.
func doneLabel(operation inventory.Operation) string {
	if verbs, ok := snapshotVerbs[operation.Action]; ok {
		return operation.Snapshot + " " + verbs[1]
	}
	return pastTense(operation.Action)
}

// targetLabel names what an operation acts on. A disk or a network is told
// from an instance of the same name.
func targetLabel(operation inventory.Operation) string {
	if kind := operation.Type(); kind != inventory.TargetInstance {
		return string(kind) + " " + operation.InstanceName
	}
	return operation.InstanceName
}

// progressText is the progress of an active operation with its elapsed time.
func progressText(operation inventory.Operation, now time.Time) string {
	return runningLabel(operation) + " " + FormatElapsed(operation.Elapsed(now))
}

// resultText describes how an operation ended, naming the action.
func resultText(operation inventory.Operation) string {
	result := operation.Result
	if result.Outcome != inventory.OutcomeFailed {
		return string(operation.Action) + ": " + result.Message
	}
	prefix := "Failed: "
	if operation.State == inventory.StateDiscarded {
		prefix = "Not performed: "
	}
	return prefix + FormatError("Could not "+result.Context, result.Cause, result.SuggestedAction)
}

// statusText is the word that tells how an operation is going or how it ended.
// The explanation is in its details.
func statusText(operation inventory.Operation, now time.Time) string {
	switch {
	case operation.Slow(now):
		return warningStatus
	case operation.Active():
		label := runningLabel(operation)
		if operation.Recognized {
			return label + " (outside Lima Desktop)"
		}
		return label
	case operation.State == inventory.StateSucceeded:
		return doneLabel(operation)
	case operation.State == inventory.StateFailed:
		return errorStatus
	case operation.State == inventory.StateInterrupted:
		return "Interrupted"
	case operation.State == inventory.StateForced:
		return "Forced"
	default:
		// Not confirmed by Lima, or not performed.
		return warningStatus
	}
}

// pastTense names an action that succeeded.
func pastTense(action lima.Action) string {
	switch action {
	case lima.ActionCreate:
		return "Created"
	case lima.ActionEdit:
		return "Edited"
	case lima.ActionRename:
		return "Renamed"
	case lima.ActionClone:
		return "Cloned"
	case lima.ActionShell, lima.ActionConsole:
		return inventory.TerminalLaunched
	case lima.ActionDisplay:
		return inventory.ViewerLaunched
	case lima.ActionProtect:
		return "Protected"
	case lima.ActionUnprotect:
		return "Unprotected"
	case lima.ActionStart:
		return "Started"
	case lima.ActionStop:
		return "Stopped"
	case lima.ActionDelete:
		return "Deleted"
	case lima.ActionDiskResize:
		return "Resized"
	case lima.ActionDiskUnlock:
		return "Unlocked"
	default:
		return "Restarted"
	}
}

// needsAttention reports a status that offers details.
func needsAttention(status string) bool {
	return status == errorStatus || status == warningStatus || status == "Interrupted" || status == "Forced"
}

// Original status pictograms for the Activity tinted badges.
const (
	activityRunningGlyph   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M12 4a8 8 0 0 0-7.55 5.33h2.3A5.8 5.8 0 0 1 16.5 8.1L14.2 10.4H20V4.6l-1.9 1.9A7.96 7.96 0 0 0 12 4zm7.55 10.67h-2.3a5.8 5.8 0 0 1-9.75 1.23L9.8 13.6H4v5.8l1.9-1.9A8 8 0 0 0 19.55 14.67z"/></svg>`
	activitySucceededGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M9.5 16.2 5.3 12l-1.4 1.4 5.6 5.6 11-11-1.4-1.4-9.6 9.6z"/></svg>`
	activityWarningGlyph   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M11 5h2v9h-2V5zm0 11h2v2.5h-2V16z"/></svg>`
	activityFailedGlyph    = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M18.3 5.7 12 12l6.3 6.3-1.4 1.4L10.6 13.4 4.3 19.7 2.9 18.3 9.2 12 2.9 5.7 4.3 4.3l6.3 6.3 6.3-6.3 1.4 1.4z"/></svg>`
)

// resultIcon tells each Activity state apart by shape and colour.
func resultIcon(state inventory.State) fyne.Resource {
	switch state {
	case inventory.StateRequested, inventory.StateRunning:
		return theme.NewPrimaryThemedResource(fyne.NewStaticResource("activity-running.svg", []byte(activityRunningGlyph)))
	case inventory.StateSucceeded:
		return theme.NewSuccessThemedResource(fyne.NewStaticResource("activity-succeeded.svg", []byte(activitySucceededGlyph)))
	case inventory.StateFailed:
		return theme.NewErrorThemedResource(fyne.NewStaticResource("activity-failed.svg", []byte(activityFailedGlyph)))
	default:
		return theme.NewWarningThemedResource(fyne.NewStaticResource("activity-warning.svg", []byte(activityWarningGlyph)))
	}
}

// resultSurface returns the tinted square background matching resultIcon.
func resultSurface(state inventory.State) fyne.ThemeColorName {
	switch state {
	case inventory.StateRequested, inventory.StateRunning:
		return theme.ColorNameSelection
	case inventory.StateSucceeded:
		return colorSuccessSurface
	case inventory.StateFailed:
		return colorDangerSurface
	default:
		return colorWarningSurface
	}
}
