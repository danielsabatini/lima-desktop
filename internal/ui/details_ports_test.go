package ui

import (
	"fmt"
	"net/netip"
	"testing"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/lima"
)

func portEvent(instance string, kind lima.PortForwardType, proto, guest, host, failure string) lima.Event {
	return lima.Event{
		Instance: instance,
		Running:  true,
		PortForward: &lima.PortForwardEvent{
			Type:      kind,
			Protocol:  proto,
			GuestAddr: guest,
			HostAddr:  host,
			Error:     failure,
		},
	}
}

func TestNetworkTabShowsForwardedPortsLive(t *testing.T) {
	fake := networkServices()
	fake.addresses = map[string][]lima.GuestAddress{
		"web": {{Interface: "eth0", Address: netip.MustParsePrefix("192.168.5.15/24")}},
	}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openNetworkTab(window)

	assertShows(t, window, forwardedPortsTitle, noneText)

	// Ignored ports never appear.
	fake.emit(portEvent("web", lima.PortForwardNotForwarding, "tcp", "0.0.0.0:22", "", ""))
	assertShows(t, window, noneText)
	assertHides(t, window, "22")

	// Live forwarding updates without Refresh; IPv4+IPv6 deduplicate into one entry.
	fake.emit(portEvent("web", lima.PortForwardForwarding, "tcp", "0.0.0.0:8080", "127.0.0.1:8080", ""))
	fake.emit(portEvent("web", lima.PortForwardForwarding, "tcp", "0.0.0.0:9000", "127.0.0.1:9000", ""))
	fake.emit(portEvent("web", lima.PortForwardForwarding, "udp", "0.0.0.0:5353", "127.0.0.1:5353", ""))
	fake.emit(portEvent("web", lima.PortForwardForwarding, "udp", "[::]:5353", "127.0.0.1:5353", ""))
	assertShows(t, window, "8080:8080(tcp), 9000:9000(tcp), 5353:5353(udp)")
	// Network tab count stays on interfaces only, not forwarded ports.
	assertShows(t, window, "Network (1)")
	assertHides(t, window, "Network (4)")

	// Stopping removes the port live.
	fake.emit(portEvent("web", lima.PortForwardStopping, "tcp", "0.0.0.0:8080", "127.0.0.1:8080", ""))
	assertHides(t, window, "8080:8080(tcp)")
	assertShows(t, window, "9000:9000(tcp), 5353:5353(udp)")

	// Exiting clears the instance's ports.
	fake.emit(lima.Event{Instance: "web", Exiting: true})
	assertShows(t, window, noneText)
	assertHides(t, window, "5353")
}

func TestNetworkTabShowsForwardingFailuresAndLANExposure(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openNetworkTab(window)

	fake.emit(portEvent("web", lima.PortForwardFailed, "tcp", "0.0.0.0:80", "127.0.0.1:80", "permission denied"))
	fake.emit(portEvent("web", lima.PortForwardForwarding, "tcp", "0.0.0.0:8080", "0.0.0.0:8080", ""))
	assertShows(t, window,
		"0.0.0.0:8080:8080(tcp), 80:80(tcp, failed: permission denied)",
		"Forwarded ports exposed to the local network: 0.0.0.0:8080.",
	)

	// Failure without host address or error message still formats cleanly.
	fake.emit(portEvent("web", lima.PortForwardFailed, "udp", "0.0.0.0:53", "", ""))
	assertShows(t, window, "53(udp, failed)")
}

func TestNetworkTabForwardedPortsWhenStoppedOrOldLima(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	openNetworkTab(window)
	assertShows(t, window, forwardedPortsTitle, addressWhileStopped)

	old := networkServices()
	old.env.LimaVersion = "v2.0.0"
	window = openWindow(t, old)
	selectInstance(t, window, "web")
	openNetworkTab(window)
	assertShows(t, window, forwardedPortsTitle, forwardedPortsFrom210)
}

func TestNetworkTabForwardedPortsFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			fake := networkServices()
			window := openWindow(t, fake)
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			selectInstance(t, window, "web")
			window.details.relayout()
			before := window.details.others.MinSize().Height
			openNetworkTab(window)
			for i := range 30 {
				port := fmt.Sprintf("127.0.0.1:%d", 8000+i)
				fake.emit(portEvent("web", lima.PortForwardForwarding, "tcp", fmt.Sprintf("0.0.0.0:%d", 8000+i), port, ""))
			}
			assertDetailsFit(t, window, string(choice)+" forwarded ports")
			if after := window.details.others.MinSize().Height; after != before {
				t.Errorf("%s %v: height changed from %v to %v", choice, size, before, after)
			}
		}
	}
}
