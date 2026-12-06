package inventory

import (
	"errors"
	"slices"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

func linux(name string, state lima.State) lima.Instance {
	return lima.Instance{Name: name, State: state, OS: "Linux"}
}

func TestGuestsTargets(t *testing.T) {
	guests := NewGuests(nil)
	windows := linux("windows", lima.StateRunning)
	windows.OS = "Windows"
	newer := linux("newer", lima.StateRunning)
	newer.MinimumLimaVersion = "9.0.0"
	list := []lima.Instance{
		linux("ready", lima.StateRunning), linux("stopped", lima.StateStopped), windows, newer,
		linux("-unsafe", lima.StateRunning), linux("busy", lima.StateRunning),
	}

	got := guests.Targets(list, "v2.3.0", func(name string) bool { return name == "busy" })

	if want := []string{"ready"}; !slices.Equal(got, want) {
		t.Errorf("Targets() = %v, want %v", got, want)
	}
}

func TestGuestsRemembersAndForgets(t *testing.T) {
	guests := NewGuests(nil)
	running := []lima.Instance{linux("dev", lima.StateRunning)}
	idle := func(string) bool { return false }

	guests.Record("dev", "Alpine Linux", nil)

	if got := guests.Name("dev"); got != "Alpine Linux" {
		t.Fatalf("Name() = %q", got)
	}
	if got := guests.Targets(running, "v2.3.0", idle); len(got) != 0 {
		t.Errorf("Targets() = %v, want nothing for a known guest", got)
	}

	// The name is discarded when the instance stops running.
	guests.Observe([]lima.Instance{linux("dev", lima.StateStopped)})
	if got := guests.Name("dev"); got != "" {
		t.Errorf("Name() = %q after the instance stopped", got)
	}

	guests.Record("dev", "Alpine Linux", nil)
	guests.Observe(nil)
	if guests.Name("dev") != "" {
		t.Error("the name of a removed instance was kept")
	}

	guests.Record("dev", "Alpine Linux", nil)
	guests.Forget("dev")
	if got := guests.Targets(running, "v2.3.0", idle); len(got) != 1 {
		t.Errorf("Targets() = %v after Forget", got)
	}
}

func TestGuestsRetriesLater(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	guests := NewGuests(clock.Now)
	running := []lima.Instance{linux("dev", lima.StateRunning)}
	idle := func(string) bool { return false }

	guests.Record("dev", "", errors.New("the guest is still booting"))
	guests.Observe(running)

	clock.advance(10*time.Second - time.Millisecond)
	if got := guests.Targets(running, "v2.3.0", idle); len(got) != 0 {
		t.Errorf("Targets() = %v before 10 seconds", got)
	}
	clock.advance(time.Millisecond)
	if got := guests.Targets(running, "v2.3.0", idle); len(got) != 1 {
		t.Errorf("Targets() = %v after 10 seconds", got)
	}
	if guests.Name("dev") != "" {
		t.Errorf("Name() = %q after a failure", guests.Name("dev"))
	}
}
