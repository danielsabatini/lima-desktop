package ui

import (
	_ "embed" // The icons are part of the program.

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"lima-desktop/internal/lima"
)

// unprotectWarning explains what is lost by removing the protection.
const unprotectWarning = "The instance can be deleted after this."

// The padlocks are original drawings of this project.
var (
	//go:embed assets/lock.svg
	lockContent []byte
	//go:embed assets/unlock.svg
	unlockContent []byte
)

// protectionIcon returns a padlock that follows the colour of the theme.
func protectionIcon(action lima.Action) fyne.Resource {
	name, content := "lock.svg", lockContent
	if action == lima.ActionUnprotect {
		name, content = "unlock.svg", unlockContent
	}
	return theme.NewThemedResource(fyne.NewStaticResource(name, content))
}

// protectionActions are offered one at a time: the one that changes the current
// protection.
var protectionActions = []lima.Action{lima.ActionProtect, lima.ActionUnprotect}

// applies reports that an action is offered for an instance.
func applies(action lima.Action, instance lima.Instance) bool {
	switch action {
	case lima.ActionProtect:
		return !instance.Protected
	case lima.ActionUnprotect:
		return instance.Protected
	default:
		return true
	}
}
