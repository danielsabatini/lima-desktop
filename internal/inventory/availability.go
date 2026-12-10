package inventory

import (
	"slices"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

// Availability tells whether an action may be requested and, if not, why.
type Availability struct {
	Allowed bool
	// Reason is shown to the user; it is empty when the action is allowed.
	Reason string
}

// eligibleStates returns the observed states in which Lima accepts an action.
func eligibleStates(action lima.Action) []lima.State {
	switch action {
	case lima.ActionStart:
		// "limactl start" also recovers instances left broken by a crash.
		return []lima.State{lima.StateStopped, lima.StateBroken}
	case lima.ActionStop, lima.ActionRestart, lima.ActionShell, lima.ActionDisplay:
		return []lima.State{lima.StateRunning}
	case lima.ActionDelete, lima.ActionEdit, lima.ActionRename, lima.ActionClone, lima.ActionSnapshots,
		lima.ActionSnapshotCreate, lima.ActionSnapshotApply, lima.ActionSnapshotDelete:
		// Editing, renaming, copying or removing another state would interrupt it,
		// force it or copy a disk in use.
		return []lima.State{lima.StateStopped}
	case lima.ActionProtect, lima.ActionUnprotect:
		// The protection does not depend on whether the instance runs.
		return []lima.State{lima.StateStopped, lima.StateRunning, lima.StateBroken}
	default:
		return nil
	}
}

// CheckAction is the single rule of action availability (FR-025). activeAction
// is the action currently in progress on the instance, or "" if none. Stopping
// is allowed while starting, and opening the serial console is allowed during
// lifecycle transitions (starting, restarting or stopping) while serial.sock exists.
func CheckAction(
	env environment.Environment, instance lima.Instance, activeAction, action lima.Action,
) Availability {
	reason := ""
	switch {
	case env.Readiness != environment.Ready:
		reason = "Lima is not ready"
	case !allowedAlongside(activeAction, action):
		reason = "Another operation is in progress for this instance"
	case lima.ValidateName(instance.Name) != nil:
		reason = "The instance name is not valid"
	case instance.RequiresNewerLima(env.LimaVersion):
		reason = "Requires Lima " + instance.MinimumLimaVersion + " or later"
	case action == lima.ActionConsole:
		reason = consoleReason(instance, activeAction)
	case action == lima.ActionDisplay:
		reason = displayReason(instance)
	case needsUnprotected(action) && instance.Protected:
		reason = "Instance is protected against deletion. Use Unprotect first"
	case action == lima.ActionProtect && instance.Protected:
		reason = "Instance is already protected"
	case action == lima.ActionUnprotect && !instance.Protected:
		reason = "Instance is not protected"
	case !slices.Contains(eligibleStates(action), instance.State):
		reason = notAvailableWhile(instance.State)
	case action == lima.ActionClone:
		reason = cloneReason(instance, env.LimaVersion)
	}
	return Availability{Allowed: reason == "", Reason: reason}
}

// The reasons why an instance cannot be cloned. Lima copies the references to
// the additional disks and not the disks, and before 2.3.0 a copy of a disk
// under another name would be formatted on its first boot.
const (
	CloneDisksReason        = "Lima before 2.3.0 cannot clone the additional disks. Detach them in Edit to clone"
	CloneDisksUnknownReason = "The additional disks of this instance are unknown"
)

func cloneReason(instance lima.Instance, limaVersion string) string {
	switch {
	case !instance.AdditionalDisksKnown:
		return CloneDisksUnknownReason
	case len(instance.AdditionalDisks) > 0 && !diskCopiesSupported(limaVersion):
		return CloneDisksReason
	default:
		return ""
	}
}

// notAvailableWhile explains an action that the state of the instance rules out.
func notAvailableWhile(state lima.State) string {
	return "Not available while the instance is " + string(state)
}

// needsUnprotected lists the actions that the protection against deletion
// blocks: those that lose data, or that would silently remove the protection.
func needsUnprotected(action lima.Action) bool {
	return action == lima.ActionDelete || action == lima.ActionRename ||
		action == lima.ActionSnapshotApply || action == lima.ActionSnapshotDelete
}

func allowedAlongside(activeAction, action lima.Action) bool {
	switch {
	case activeAction == "":
		return true
	case action == lima.ActionStop:
		return activeAction == lima.ActionStart
	case action == lima.ActionConsole:
		return isLifecycleTransition(activeAction)
	default:
		return false
	}
}

func isLifecycleTransition(action lima.Action) bool {
	return action == lima.ActionStart || action == lima.ActionRestart || action == lima.ActionStop
}

// The reasons why the display cannot be opened.
const (
	DisplayOffReason     = "Turn on Graphical display (VNC) in Edit while the instance is stopped"
	DisplayRestartReason = "Restart the instance to start its graphical display"
	// ViewerMissingReason is decided by the interface, which knows the computer.
	ViewerMissingReason = "Install remote-viewer (package virt-viewer) to open the display"
	// ViewerMissingMacOSReason is the same for macOS, where the viewer is Screen
	// Sharing, part of the system.
	ViewerMissingMacOSReason = "Screen Sharing is not available on this Mac, so the display cannot be opened"
	// The window of the vz driver is opened and managed by Lima, so there is
	// nothing for the application to open: it only says where the display is.
	DisplayInLimaWindowReason = "Shown in the Lima window of this instance. Closing that window stops the instance: use Stop"
	DisplayVZOffReason        = "Turn on Graphical display in Edit while the instance is stopped"
	DisplayKrunkitReason      = "This instance's driver does not offer a display to Lima Desktop"
)

// ViewerMissingReasonFor is the reason for a computer without the viewer of the
// display, which names the program that suits its system.
func ViewerMissingReasonFor(goos string) string {
	if goos == "darwin" {
		return ViewerMissingMacOSReason
	}
	return ViewerMissingReason
}

// displayReason explains why the display of a running instance is not offered.
func displayReason(instance lima.Instance) string {
	switch {
	case instance.State != lima.StateRunning:
		return notAvailableWhile(instance.State)
	case instance.VMType == driverKrunkit:
		return DisplayKrunkitReason
	case DisplayIsOther(instance):
		return "This instance uses another display" + displayName(instance.Display) +
			". Change it in Edit while the instance is stopped"
	case instance.VMType == driverVZ && DisplayChecked(instance):
		return DisplayInLimaWindowReason
	case instance.VMType == driverVZ:
		return DisplayVZOffReason
	case instance.Display != "vnc":
		return DisplayOffReason
	case !instance.DisplayActive:
		return DisplayRestartReason
	default:
		return ""
	}
}

func consoleReason(instance lima.Instance, activeAction lima.Action) string {
	switch {
	case instance.VMType != "qemu":
		return "Serial console is only available for QEMU instances"
	case instance.State != lima.StateRunning && !isLifecycleTransition(activeAction):
		return notAvailableWhile(instance.State)
	case !instance.SerialConsole:
		return "Serial console is not available for this instance"
	default:
		return ""
	}
}
