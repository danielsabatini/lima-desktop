package inventory

import (
	"testing"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func readyEnv() environment.Environment {
	return environment.Environment{Readiness: environment.Ready, LimaVersion: "v2.3.0"}
}

// allowed lists the actions permitted in each state.
var allowed = map[lima.State][]lima.Action{
	lima.StateStopped:       {lima.ActionStart},
	lima.StateBroken:        {lima.ActionStart},
	lima.StateRunning:       {lima.ActionStop, lima.ActionRestart},
	lima.StateInstalling:    {},
	lima.StateUninitialized: {},
	lima.StateUnknown:       {},
}

func TestCheckByState(t *testing.T) {
	actions := []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionRestart}
	for state, permitted := range allowed {
		want := map[lima.Action]bool{}
		for _, action := range permitted {
			want[action] = true
		}
		for _, action := range actions {
			t.Run(string(state)+" "+string(action), func(t *testing.T) {
				assertAvailability(t, state, action, want[action])
			})
		}
	}
}

func assertAvailability(t *testing.T, state lima.State, action lima.Action, allowed bool) {
	t.Helper()
	got := check(readyEnv(), lima.Instance{Name: "dev", State: state}, false, action)

	reason := ""
	if !allowed {
		reason = "Not available while the instance is " + string(state)
	}
	if got.Allowed != allowed || got.Reason != reason {
		t.Errorf("Check() = %+v, want allowed %t with reason %q", got, allowed, reason)
	}
}

func TestCheckBlockingConditions(t *testing.T) {
	stopped := lima.Instance{Name: "dev", State: lima.StateStopped}
	notReady := readyEnv()
	notReady.Readiness = environment.PrerequisiteMissing

	tests := []struct {
		name     string
		env      environment.Environment
		instance lima.Instance
		active   bool
		action   lima.Action
		want     string
	}{
		{name: "environment not ready", env: notReady, instance: stopped, action: lima.ActionStart, want: "Lima is not ready"},
		{
			name: "operation in progress", env: readyEnv(), instance: stopped, active: true, action: lima.ActionStart,
			want: "Another operation is in progress for this instance",
		},
		{
			name: "invalid name", env: readyEnv(), action: lima.ActionStart,
			instance: lima.Instance{Name: "-f", State: lima.StateStopped}, want: "The instance name is not valid",
		},
		{
			name: "needs a newer Lima", env: readyEnv(), action: lima.ActionStart,
			instance: lima.Instance{Name: "dev", State: lima.StateStopped, MinimumLimaVersion: "9.0.0"},
			want:     "Requires Lima 9.0.0 or later",
		},
		{
			name: "unknown action", env: readyEnv(), instance: stopped, action: lima.Action("Format"),
			want: "Not available while the instance is Stopped",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := check(tt.env, tt.instance, tt.active, tt.action)

			if got.Allowed || got.Reason != tt.want {
				t.Errorf("Check() = %+v, want reason %q", got, tt.want)
			}
		})
	}
}

func TestCheckDelete(t *testing.T) {
	const protected = "Instance is protected against deletion. Use Unprotect first"
	tests := []struct {
		name      string
		state     lima.State
		protected bool
		want      string
	}{
		{name: "stopped", state: lima.StateStopped},
		{name: "running", state: lima.StateRunning, want: "Not available while the instance is Running"},
		{name: "broken needs a forced removal", state: lima.StateBroken, want: "Not available while the instance is Broken"},
		{name: "installing", state: lima.StateInstalling, want: "Not available while the instance is Installing"},
		{name: "protected and stopped", state: lima.StateStopped, protected: true, want: protected},
		{name: "protection is reported first", state: lima.StateRunning, protected: true, want: protected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := lima.Instance{Name: "dev", State: tt.state, Protected: tt.protected}

			got := check(readyEnv(), instance, false, lima.ActionDelete)

			if got.Allowed != (tt.want == "") || got.Reason != tt.want {
				t.Errorf("Check() = %+v, want reason %q", got, tt.want)
			}
		})
	}
}

// Protection only matters for deletion.
func TestCheckProtectedInstanceMayStart(t *testing.T) {
	instance := lima.Instance{Name: "dev", State: lima.StateStopped, Protected: true}

	if got := check(readyEnv(), instance, false, lima.ActionStart); !got.Allowed {
		t.Errorf("Check() = %+v", got)
	}
}

func TestStopIsAllowedWhileStarting(t *testing.T) {
	running := lima.Instance{Name: "dev", State: lima.StateRunning}
	stopped := lima.Instance{Name: "dev", State: lima.StateStopped}

	if got := CheckAction(readyEnv(), running, lima.ActionStart, lima.ActionStop); !got.Allowed {
		t.Errorf("Stop while starting: %+v", got)
	}
	for _, action := range []lima.Action{lima.ActionStart, lima.ActionRestart, lima.ActionDelete, lima.ActionProtect} {
		if got := CheckAction(readyEnv(), running, lima.ActionStart, action); got.Allowed {
			t.Errorf("%s was allowed while starting", action)
		}
	}
	// Before Lima reports Running, Stop is still unavailable.
	if got := CheckAction(readyEnv(), stopped, lima.ActionStart, lima.ActionStop); got.Allowed {
		t.Errorf("Stop while Stopped: %+v", got)
	}
	// During another action, Stop is blocked as before.
	if got := CheckAction(readyEnv(), running, lima.ActionRestart, lima.ActionStop); got.Allowed {
		t.Errorf("Stop during Restart: %+v", got)
	}
}

// check calls CheckAction with an operation in progress when active is true.
func check(env environment.Environment, instance lima.Instance, active bool, action lima.Action) Availability {
	var inProgress lima.Action
	if active {
		inProgress = lima.ActionRestart
	}
	return CheckAction(env, instance, inProgress, action)
}
