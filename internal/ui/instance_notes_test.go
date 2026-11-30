package ui

import (
	"testing"

	"lima-desktop/internal/lima"
)

const (
	editText    = `• To change CPUs, memory or disk, stop the instance and use "limactl edit". The disk can only grow.`
	guestText   = "• The Linux distribution is only shown while the instance is running."
	brokenText  = "• Start is accepted while the instance is Broken and may recover it."
	privateText = "• No folder of this computer is shared with the instance."
)

func TestInstanceInformationNotes(t *testing.T) {
	// since is the release that introduced an experimental guest.
	for system, since := range map[string]string{
		"Linux": "", "Windows": "2.2.0", "FreeBSD": "2.1.0",
	} {
		fake := runningAndStopped()
		fake.instances[0].OS = system
		window := openWindow(t, fake)

		selectInstance(t, window, "db")

		assertShows(t, window, "Instance information", "Good to know",
			"• The disk grows as it is used: the allocated size is its limit.",
			"• CPUs, memory and disk show what is allocated, not what is in use.", editText)
		warnings := []string{
			"• " + system + " guests are experimental in Lima (since version " + since + ").",
			"• Stopping may take a few minutes: Lima forces it if the guest does not respond.",
		}
		if since != "" {
			assertShows(t, window, warnings...)
			assertHides(t, window, guestText)
		} else {
			assertShows(t, window, guestText)
			assertHides(t, window, "experimental", "Stopping may take")
		}
		window.Close()
	}
}

// The user learns which folders of the computer an instance can reach.
func TestNotesTellTheSharedFolders(t *testing.T) {
	for name, test := range map[string]struct {
		known  bool
		mounts []lima.Mount
		want   []string
	}{
		"none": {true, nil, []string{privateText}},
		"both": {
			true,
			[]lima.Mount{{Location: "~"}, {Location: "/srv/a"}, {Location: "/tmp/lima", Writable: true}},
			[]string{
				"• The instance can read these folders of this computer: ~, /srv/a.",
				"• The instance can read and change these folders of this computer: /tmp/lima.",
			},
		},
		"unknown": {false, nil, nil},
	} {
		fake := runningAndStopped()
		fake.instances[0].MountsKnown, fake.instances[0].Mounts = test.known, test.mounts
		window := openWindow(t, fake)

		selectInstance(t, window, "db")

		assertShows(t, window, test.want...)
		if !test.known {
			assertHides(t, window, "shared with the instance", "folders of this computer")
		}
		if t.Failed() {
			t.Fatal(name)
		}
		window.Close()
	}
}

// The notes follow the selected instance and its state.
func TestNotesFollowTheSelection(t *testing.T) {
	fake := runningAndStopped()
	fake.instances = []lima.Instance{
		sampleInstance("broken", lima.StateBroken), sampleInstance("running", lima.StateRunning),
		sampleInstance("windows", lima.StateStopped),
	}
	fake.instances[2].OS = "Windows"
	window := openWindow(t, fake)

	selectInstance(t, window, "windows")
	assertShows(t, window, "experimental")
	assertHides(t, window, brokenText)
	selectInstance(t, window, "broken")
	assertShows(t, window, brokenText, guestText)
	assertHides(t, window, "experimental")
	selectInstance(t, window, "running")
	assertHides(t, window, brokenText, guestText)
}
