package inventory

import (
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

// driverInstance is an instance of the given driver, as Lima reports it.
func driverInstance(vmType string, state lima.State, display string) lima.Instance {
	return lima.Instance{Name: "dev", State: state, VMType: vmType, Display: display, OS: "Linux"}
}

// The window of the vz driver is opened and managed by Lima, so the action
// Display has nothing to open: it only tells where the display is. krunkit
// offers no display to the application, and QEMU keeps its VNC rules.
func TestDisplayAvailabilityByDriver(t *testing.T) {
	const otherVNC = "This instance uses another display (vnc). Change it in Edit while the instance is stopped"
	for name, test := range map[string]struct {
		instance lima.Instance
		want     string
	}{
		"vz window on":        {driverInstance("vz", lima.StateRunning, "vz"), DisplayInLimaWindowReason},
		"vz default is on":    {driverInstance("vz", lima.StateRunning, "default"), DisplayInLimaWindowReason},
		"vz window off":       {driverInstance("vz", lima.StateRunning, "none"), DisplayVZOffReason},
		"vz unreported":       {driverInstance("vz", lima.StateRunning, ""), DisplayVZOffReason},
		"vz stopped":          {driverInstance("vz", lima.StateStopped, "vz"), "Not available while the instance is Stopped"},
		"vz with vnc":         {driverInstance("vz", lima.StateRunning, "vnc"), otherVNC},
		"krunkit":             {driverInstance("krunkit", lima.StateRunning, "none"), DisplayKrunkitReason},
		"krunkit stopped":     {driverInstance("krunkit", lima.StateStopped, "none"), "Not available while the instance is Stopped"},
		"krunkit other":       {driverInstance("krunkit", lima.StateRunning, "vnc"), DisplayKrunkitReason},
		"qemu keeps its rule": {driverInstance("qemu", lima.StateRunning, "none"), DisplayOffReason},
	} {
		got := CheckAction(readyEnv(), test.instance, "", lima.ActionDisplay)
		if got.Reason != test.want || got.Allowed {
			t.Errorf("%s: %+v, want %q", name, got, test.want)
		}
	}
	qemu := driverInstance("qemu", lima.StateRunning, "vnc")
	qemu.DisplayActive = true
	if got := CheckAction(readyEnv(), qemu, "", lima.ActionDisplay); !got.Allowed {
		t.Errorf("a QEMU instance with VNC cannot open its display: %+v", got)
	}
}

// Only QEMU has a serial socket (Lima documents serial.sock as QEMU only).
func TestConsoleAvailabilityByDriver(t *testing.T) {
	for _, driver := range []string{"vz", "krunkit"} {
		instance := driverInstance(driver, lima.StateRunning, "none")
		instance.SerialConsole = true
		got := CheckAction(readyEnv(), instance, "", lima.ActionConsole)
		if got.Allowed || got.Reason != "Serial console is only available for QEMU instances" {
			t.Errorf("%s: %+v", driver, got)
		}
	}
	qemu := driverInstance("qemu", lima.StateRunning, "none")
	qemu.SerialConsole = true
	if got := CheckAction(readyEnv(), qemu, "", lima.ActionConsole); !got.Allowed {
		t.Errorf("qemu: %+v", got)
	}
}

func TestDisplayOptionByDriver(t *testing.T) {
	for vmType, want := range map[string]struct {
		label   string
		offered bool
	}{
		"qemu":    {"Graphical display (VNC)", true},
		"":        {"Graphical display (VNC)", true},
		"vz":      {"Graphical display", true},
		"krunkit": {"", false},
	} {
		label, offered := DisplayOption(lima.Instance{VMType: vmType})
		if label != want.label || offered != want.offered {
			t.Errorf("DisplayOption(%q) = (%q, %t), want (%q, %t)", vmType, label, offered, want.label, want.offered)
		}
	}
}

func TestDisplayStateByDriver(t *testing.T) {
	for name, test := range map[string]struct {
		vmType, display string
		checked, other  bool
	}{
		"vz on":         {"vz", "vz", true, false},
		"vz default":    {"vz", "default", true, false},
		"vz off":        {"vz", "none", false, false},
		"vz unreported": {"vz", "", false, false},
		"vz vnc":        {"vz", "vnc", false, true},
		"vz gtk":        {"vz", "gtk", false, true},
		"krunkit off":   {"krunkit", "none", false, false},
		"krunkit vnc":   {"krunkit", "vnc", false, true},
		"qemu vnc":      {"qemu", "vnc", true, false},
		"qemu vz":       {"qemu", "vz", false, true},
	} {
		instance := lima.Instance{VMType: test.vmType, Display: test.display}
		if got := DisplayChecked(instance); got != test.checked {
			t.Errorf("%s: DisplayChecked() = %t, want %t", name, got, test.checked)
		}
		if got := DisplayIsOther(instance); got != test.other {
			t.Errorf("%s: DisplayIsOther() = %t, want %t", name, got, test.other)
		}
	}
}

func TestDisplayChangeByDriver(t *testing.T) {
	for name, test := range map[string]struct {
		vmType, display string
		checked         bool
		want            string
	}{
		"vz turn on":         {"vz", "none", true, "vz"},
		"vz turn on unset":   {"vz", "", true, "vz"},
		"vz turn off":        {"vz", "vz", false, "none"},
		"vz default is on":   {"vz", "default", true, ""},
		"vz default off":     {"vz", "default", false, "none"},
		"vz other untouched": {"vz", "vnc", false, ""},
		"vz other replaced":  {"vz", "vnc", true, "vz"},
		"krunkit untouched":  {"krunkit", "none", true, ""},
		"krunkit off":        {"krunkit", "vnc", false, ""},
		"qemu turn on":       {"qemu", "none", true, "vnc"},
		"qemu vz is other":   {"qemu", "vz", true, "vnc"},
	} {
		instance := lima.Instance{VMType: test.vmType, Display: test.display}
		if got := DisplayChange(instance, test.checked); got != test.want {
			t.Errorf("%s: DisplayChange() = %q, want %q", name, got, test.want)
		}
	}
}

// The recheck before saving compares the display that was written.
func TestMatchesDisplayForVZ(t *testing.T) {
	if !matchesDisplay("vz", lima.Instance{VMType: "vz", Display: "vz"}) ||
		matchesDisplay("vz", lima.Instance{VMType: "vz", Display: "none"}) ||
		!matchesDisplay("none", lima.Instance{VMType: "vz", Display: ""}) {
		t.Error("matchesDisplay() does not follow the vz display")
	}
}

// The reason names the program the user can act on, so it differs by system.
func TestViewerMissingReasonFor(t *testing.T) {
	linux, darwin := ViewerMissingReasonFor("linux"), ViewerMissingReasonFor("darwin")
	if linux != ViewerMissingReason || !strings.Contains(linux, "remote-viewer") {
		t.Errorf("Linux reason = %q", linux)
	}
	if strings.Contains(darwin, "remote-viewer") || !strings.Contains(darwin, "Screen Sharing") {
		t.Errorf("macOS reason = %q", darwin)
	}
	if other := ViewerMissingReasonFor("windows"); other != ViewerMissingReason {
		t.Errorf("other systems keep the Linux text, got %q", other)
	}
}
