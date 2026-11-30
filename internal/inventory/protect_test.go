package inventory

import (
	"testing"

	"lima-desktop/internal/lima"
)

func TestProtectionAvailability(t *testing.T) {
	for _, state := range []lima.State{lima.StateStopped, lima.StateRunning, lima.StateBroken} {
		for _, protected := range []bool{false, true} {
			instance := lima.Instance{Name: "dev", State: state, Protected: protected}
			protect := Check(readyEnv(), instance, false, lima.ActionProtect)
			unprotect := Check(readyEnv(), instance, false, lima.ActionUnprotect)
			if protect.Allowed == protected || unprotect.Allowed != protected {
				t.Errorf("%s protected %t: protect = %+v, unprotect = %+v", state, protected, protect, unprotect)
			}
		}
	}
	if busy := Check(readyEnv(), lima.Instance{Name: "dev"}, true, lima.ActionProtect); busy.Allowed {
		t.Error("protection is allowed during another operation")
	}
}

func TestProtectionIsConfirmedByLima(t *testing.T) {
	for name, test := range map[string]struct {
		action  lima.Action
		applies bool
		want    State
	}{
		"protect":            {lima.ActionProtect, true, StateSucceeded},
		"protect unchanged":  {lima.ActionProtect, false, StateUnconfirmed},
		"unprotect":          {lima.ActionUnprotect, true, StateSucceeded},
		"unprotect no event": {lima.ActionUnprotect, false, StateUnconfirmed},
	} {
		t.Run(name, func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(lima.StateRunning)
			fake.instances[0].Protected = test.action == lima.ActionUnprotect
			fake.effect = func(instance *lima.Instance, action lima.Action) {
				if test.applies {
					instance.Protected = action == lima.ActionProtect
				}
			}

			got := h.perform(t, h.request(fake, test.action))

			if got.State != test.want {
				t.Errorf("operation = %+v %+v", got, got.Result)
			}
			if !test.applies && got.Result.Message != "Completed, but Lima does not report the change" {
				t.Errorf("message = %q", got.Result.Message)
			}
		})
	}
}

func TestProtectionIsQuick(t *testing.T) {
	for _, action := range []lima.Action{lima.ActionProtect, lima.ActionUnprotect} {
		if got := (Operation{Action: action}).SlowThreshold(); got != slowStopThreshold {
			t.Errorf("%s: threshold = %v", action, got)
		}
	}
}
