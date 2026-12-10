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

// The drivers whose graphical display the application treats differently. QEMU
// is the reference, and an unknown driver follows it, so Linux is unchanged.
const (
	driverVZ      = "vz"
	driverKrunkit = "krunkit"
)

// displayOn returns the video.display that turns the graphical display on for
// the driver of the instance, or "" when the driver offers none to the
// application. The window of the vz driver is opened by Lima itself.
func displayOn(instance lima.Instance) string {
	switch instance.VMType {
	case driverVZ:
		return "vz"
	case driverKrunkit:
		return ""
	default:
		return "vnc"
	}
}

// DisplayOption names the option of the graphical display of Edit for the
// driver of the instance. offered is false when the driver has none.
func DisplayOption(instance lima.Instance) (label string, offered bool) {
	switch instance.VMType {
	case driverVZ:
		return "Graphical display", true
	case driverKrunkit:
		return "", false
	default:
		return "Graphical display (VNC)", true
	}
}

// DisplayChecked reports that the graphical display of the instance is on: VNC
// for QEMU and the native window for vz, which Lima also enables with "default".
func DisplayChecked(instance lima.Instance) bool {
	switch instance.VMType {
	case driverVZ:
		return instance.Display == "vz" || instance.Display == "default"
	case driverKrunkit:
		return false
	default:
		return instance.Display == "vnc"
	}
}

// DisplayIsOther reports an instance whose display is neither the one the
// application manages for its driver nor none, such as the window of the
// Windows templates, which the application does not manage.
func DisplayIsOther(instance lima.Instance) bool {
	if instance.Display == "" || instance.Display == "none" || DisplayChecked(instance) {
		return false
	}
	return true
}

// DisplayChange returns the display to set for the state of the check box, or ""
// when nothing has to change. An instance with another display keeps it until
// the box is checked, and a driver without a display is never changed.
func DisplayChange(instance lima.Instance, checked bool) string {
	switch {
	case displayOn(instance) == "":
		return ""
	case checked == DisplayChecked(instance):
		return ""
	case checked:
		return displayOn(instance)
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
