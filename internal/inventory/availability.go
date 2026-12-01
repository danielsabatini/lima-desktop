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
	case lima.ActionStop, lima.ActionRestart, lima.ActionShell:
		return []lima.State{lima.StateRunning}
	case lima.ActionDelete, lima.ActionEdit:
		// Editing or removing another state would interrupt or force it.
		return []lima.State{lima.StateStopped}
	case lima.ActionProtect, lima.ActionUnprotect:
		// The protection does not depend on whether the instance runs.
		return []lima.State{lima.StateStopped, lima.StateRunning, lima.StateBroken}
	default:
		return nil
	}
}

// Check is the single rule of action availability (FR-025). It is a pure
// function: active tells whether the instance already has an operation.
func Check(env environment.Environment, instance lima.Instance, active bool, action lima.Action) Availability {
	var inProgress lima.Action
	if active {
		inProgress = lima.ActionRestart
	}
	return CheckAction(env, instance, inProgress, action)
}

// CheckAction is the single rule of action availability (FR-025). activeAction
// is the action currently in progress on the instance, or "" if none. Stopping
// and opening the serial console are allowed while an instance is starting.
func CheckAction(
	env environment.Environment, instance lima.Instance, activeAction, action lima.Action,
) Availability {
	allowedDuringStart := action == lima.ActionStop || action == lima.ActionConsole
	blockedByActive := activeAction != "" && (activeAction != lima.ActionStart || !allowedDuringStart)
	reason := ""
	switch {
	case env.Readiness != environment.Ready:
		reason = "Lima is not ready"
	case blockedByActive:
		reason = "Another operation is in progress for this instance"
	case lima.ValidateName(instance.Name) != nil:
		reason = "The instance name is not valid"
	case instance.RequiresNewerLima(env.LimaVersion):
		reason = "Requires Lima " + instance.MinimumLimaVersion + " or later"
	case action == lima.ActionConsole:
		reason = consoleReason(instance, activeAction)
	case action == lima.ActionDelete && instance.Protected:
		reason = "Instance is protected against deletion. Use Unprotect first"
	case action == lima.ActionProtect && instance.Protected:
		reason = "Instance is already protected"
	case action == lima.ActionUnprotect && !instance.Protected:
		reason = "Instance is not protected"
	case !slices.Contains(eligibleStates(action), instance.State):
		reason = "Not available while the instance is " + string(instance.State)
	}
	return Availability{Allowed: reason == "", Reason: reason}
}

func consoleReason(instance lima.Instance, activeAction lima.Action) string {
	switch {
	case instance.VMType != "qemu":
		return "Serial console is only available for QEMU instances"
	case instance.State != lima.StateRunning && activeAction != lima.ActionStart:
		return "Not available while the instance is " + string(instance.State)
	case !instance.SerialConsole:
		return "Serial console is not available for this instance"
	default:
		return ""
	}
}
