package ui

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func TestGuestOSOfRunningAndStoppedInstances(t *testing.T) {
	fake := runningAndStopped()
	fake.guests = map[string]string{"web": "Debian GNU/Linux 13 (trixie)", "db": "must not be asked"}
	window := openWindow(t, fake)

	assertShows(t, window, "Debian GNU/Linux 13 (trixie)", "Linux")
	assertHides(t, window, "must not be asked")
	if want := []string{"web"}; !slices.Equal(fake.guestQueries, want) {
		t.Errorf("queries = %v, want only the running instance", fake.guestQueries)
	}

	selectInstance(t, window, "web")
	if got := window.details.value("Guest OS"); got != "Debian GNU/Linux 13 (trixie)" {
		t.Errorf("Guest OS = %q", got)
	}
	selectInstance(t, window, "db")
	if got := window.details.value("Guest OS"); got != "Linux" {
		t.Errorf("Guest OS = %q, want the type reported by Lima", got)
	}

	// A known guest is not asked again.
	fake.poll(context.Background())
	if len(fake.guestQueries) != 1 {
		t.Errorf("queries = %v", fake.guestQueries)
	}
}

func TestGuestOSIsAskedAgainAfterAFailureAndAfterARestart(t *testing.T) {
	fake := runningAndStopped()
	fake.guestErr = errors.New("booting")
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	if got := window.details.value("Guest OS"); got != "Linux" {
		t.Errorf("Guest OS = %q while the guest does not answer", got)
	}

	fake.guestErr, fake.guests = nil, map[string]string{"web": "Alpine Linux v3.24"}
	fake.clock = fake.clock.Add(11 * time.Second)
	fake.poll(context.Background())
	if got := window.details.value("Guest OS"); got != "Alpine Linux v3.24" {
		t.Errorf("Guest OS = %q after the retry", got)
	}

	fake.guests["web"] = "Alpine Linux v3.25"
	test.Tap(window.actions.button(lima.ActionRestart))
	pressKey(window, "Return")
	fake.poll(context.Background())
	if got := window.details.value("Guest OS"); got != "Alpine Linux v3.25" {
		t.Errorf("Guest OS = %q after a restart", got)
	}
}
