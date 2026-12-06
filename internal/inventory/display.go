package inventory

import (
	"errors"
	"regexp"

	"lima-desktop/internal/lima"
)

var plainDisplay = regexp.MustCompile(`^[a-z0-9][a-z0-9,=._-]{0,39}$`)

// displayName writes the value of another display for a message, or nothing if
// it has unusual characters.
func displayName(display string) string {
	if plainDisplay.MatchString(display) {
		return " (" + display + ")"
	}
	return ""
}

// DisplayChecked reports that the instance uses the VNC display.
func DisplayChecked(instance lima.Instance) bool {
	return instance.Display == "vnc"
}

// DisplayIsOther reports an instance whose display is neither VNC nor none, such
// as the window of the Windows templates, which the application does not manage.
func DisplayIsOther(instance lima.Instance) bool {
	return instance.Display != "" && instance.Display != "vnc" && instance.Display != "none"
}

// DisplayChange returns the display to set for the state of the check box, or ""
// when nothing has to change. An instance with another display keeps it until
// the box is checked.
func DisplayChange(instance lima.Instance, checked bool) string {
	switch {
	case checked == DisplayChecked(instance):
		return ""
	case checked:
		return "vnc"
	default:
		return "none"
	}
}

func matchesDisplay(requested string, instance lima.Instance) bool {
	switch requested {
	case "":
		return true
	case "none":
		return instance.Display == "none" || instance.Display == ""
	default:
		return instance.Display == requested
	}
}

// recheckDisplay refuses a display change over a display that changed meanwhile.
func recheckDisplay(request lima.EditRequest, original, current lima.Instance) error {
	if request.Display != "" && original.Display != current.Display {
		return errors.New("the display changed; reopen Edit to review the current display")
	}
	return nil
}
