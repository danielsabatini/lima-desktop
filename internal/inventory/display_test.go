package inventory

import (
	"errors"
	"strings"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func displayInstance(state lima.State, display string, active bool) lima.Instance {
	return lima.Instance{Name: "dev", State: state, Display: display, DisplayActive: active, OS: "Linux"}
}

func TestDisplayAvailability(t *testing.T) {
	for name, test := range map[string]struct {
		instance lima.Instance
		active   lima.Action
		want     string
	}{
		"ready":         {instance: displayInstance(lima.StateRunning, "vnc", true)},
		"stopped":       {instance: displayInstance(lima.StateStopped, "vnc", false), want: "Not available while the instance is Stopped"},
		"broken":        {instance: displayInstance(lima.StateBroken, "vnc", false), want: "Not available while the instance is Broken"},
		"no display":    {instance: displayInstance(lima.StateRunning, "none", false), want: DisplayOffReason},
		"unreported":    {instance: displayInstance(lima.StateRunning, "", false), want: DisplayOffReason},
		"not started":   {instance: displayInstance(lima.StateRunning, "vnc", false), want: DisplayRestartReason},
		"other display": {instance: displayInstance(lima.StateRunning, "default", false), want: "This instance uses another display (default). Change it in Edit while the instance is stopped"},
		"odd display":   {instance: displayInstance(lima.StateRunning, "x\ny", false), want: "This instance uses another display. Change it in Edit while the instance is stopped"},
		"busy":          {instance: displayInstance(lima.StateRunning, "vnc", true), active: lima.ActionRestart, want: "Another operation is in progress for this instance"},
	} {
		got := CheckAction(readyEnv(), test.instance, test.active, lima.ActionDisplay)
		if got.Reason != test.want || got.Allowed != (test.want == "") {
			t.Errorf("%s: %+v, want %q", name, got, test.want)
		}
	}
	protected := displayInstance(lima.StateRunning, "vnc", true)
	protected.Protected = true
	if got := CheckAction(readyEnv(), protected, "", lima.ActionDisplay); !got.Allowed {
		t.Errorf("protection blocks the display: %+v", got)
	}
}

func TestDisplayChange(t *testing.T) {
	for name, test := range map[string]struct {
		display string
		checked bool
		want    string
	}{
		"turn on":          {"none", true, "vnc"},
		"turn on unset":    {"", true, "vnc"},
		"turn off":         {"vnc", false, "none"},
		"unchanged on":     {"vnc", true, ""},
		"unchanged off":    {"none", false, ""},
		"other untouched":  {"default", false, ""},
		"other replaced":   {"default", true, "vnc"},
		"other keeps vnc?": {"gtk,window-close=off", false, ""},
	} {
		if got := DisplayChange(lima.Instance{Display: test.display}, test.checked); got != test.want {
			t.Errorf("%s: DisplayChange() = %q, want %q", name, got, test.want)
		}
	}
	for display, want := range map[string]bool{"vnc": true, "none": false, "": false, "default": false} {
		if got := DisplayChecked(lima.Instance{Display: display}); got != want {
			t.Errorf("DisplayChecked(%q) = %t", display, got)
		}
	}
	for display, want := range map[string]bool{"vnc": false, "none": false, "": false, "default": true, "gtk,window-close=off": true} {
		if got := DisplayIsOther(lima.Instance{Display: display}); got != want {
			t.Errorf("DisplayIsOther(%q) = %t", display, got)
		}
	}
}

func TestEditConfirmsAndRechecksTheDisplay(t *testing.T) {
	request := lima.EditRequest{Name: "dev", Display: "vnc"}
	confirm := ConfirmEdit(request)
	if !confirm(lima.Instance{Display: "vnc"}, true) || confirm(lima.Instance{Display: "none"}, true) ||
		confirm(lima.Instance{Display: "vnc"}, false) {
		t.Error("ConfirmEdit() does not follow the display")
	}
	off := ConfirmEdit(lima.EditRequest{Name: "dev", Display: "none"})
	if !off(lima.Instance{Display: "none"}, true) || !off(lima.Instance{Display: ""}, true) || off(lima.Instance{Display: "vnc"}, true) {
		t.Error("ConfirmEdit() does not accept an unset display as none")
	}
	if !ConfirmEdit(lima.EditRequest{Name: "dev"})(lima.Instance{Display: "vnc"}, true) {
		t.Error("a request without a display checks it")
	}

	original := lima.Instance{Display: "none"}
	if err := RecheckEdit(request, original, lima.Instance{Display: "none"}); err != nil {
		t.Errorf("RecheckEdit() = %v", err)
	}
	if err := RecheckEdit(request, original, lima.Instance{Display: "default"}); err == nil ||
		!strings.Contains(err.Error(), "display") {
		t.Errorf("RecheckEdit() after a change = %v", err)
	}
	if err := RecheckEdit(lima.EditRequest{Name: "dev"}, original, lima.Instance{Display: "default"}); err != nil {
		t.Errorf("a request without a display was rechecked: %v", err)
	}
}

func TestGuestGraphics(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	guests := NewGuests(func() time.Time { return now })
	idle := func(string) bool { return false }
	ready := displayInstance(lima.StateRunning, "vnc", true)
	other := lima.Instance{Name: "web", State: lima.StateRunning, OS: "Linux", Display: "none"}
	windows := displayInstance(lima.StateRunning, "vnc", true)
	windows.Name, windows.OS = "win", "Windows"
	stopped := displayInstance(lima.StateStopped, "vnc", false)
	stopped.Name = "off"

	instances := []lima.Instance{ready, other, windows, stopped}
	if got := guests.GraphicsTargets(instances, "v2.3.0", idle); len(got) != 1 || got[0] != "dev" {
		t.Fatalf("GraphicsTargets() = %v", got)
	}
	if got := guests.GraphicsTargets(instances, "v2.3.0", func(string) bool { return true }); len(got) != 0 {
		t.Errorf("a busy instance was asked: %v", got)
	}
	if _, known := guests.Graphics("dev"); known {
		t.Error("graphics known before asking")
	}

	guests.RecordGraphics("dev", false, errors.New("not ready"))
	if got := guests.GraphicsTargets(instances, "v2.3.0", idle); len(got) != 0 {
		t.Errorf("asked again at once: %v", got)
	}
	now = now.Add(guestRetry)
	if got := guests.GraphicsTargets(instances, "v2.3.0", idle); len(got) != 1 {
		t.Errorf("not asked after the wait: %v", got)
	}
	guests.RecordGraphics("dev", false, nil)
	if has, known := guests.Graphics("dev"); has || !known {
		t.Errorf("Graphics() = (%t, %t)", has, known)
	}
	if got := guests.GraphicsTargets(instances, "v2.3.0", idle); len(got) != 0 {
		t.Errorf("asked after the answer: %v", got)
	}

	// A restart, or leaving the running state, forgets the answer.
	guests.Forget("dev")
	if _, known := guests.Graphics("dev"); known {
		t.Error("Forget() kept the graphics")
	}
	guests.RecordGraphics("dev", true, nil)
	guests.Observe([]lima.Instance{stopped, {Name: "dev", State: lima.StateStopped}})
	if _, known := guests.Graphics("dev"); known {
		t.Error("Observe() kept the graphics of a stopped instance")
	}
}
