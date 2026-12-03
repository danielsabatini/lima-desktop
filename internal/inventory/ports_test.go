package inventory

import (
	"reflect"
	"slices"
	"sync"
	"testing"

	"lima-desktop/internal/lima"
)

func pfEvent(instance string, kind lima.PortForwardType, proto, guest, host, failure string) lima.Event {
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

func TestPortForwardsOrderingAndDeduplication(t *testing.T) {
	ports := NewPortForwards()

	// Ignored ports never enter the list.
	if ports.Apply(pfEvent("dev", lima.PortForwardNotForwarding, "tcp", "0.0.0.0:22", "", "")) {
		t.Error("not-forwarding reported a change")
	}
	if got := ports.List("dev"); len(got) != 0 {
		t.Fatalf("List() = %+v, want empty", got)
	}

	// Dual-stack IPv4 + IPv6 for the same hostAddr appear once, and replaying
	// the same event is idempotent.
	if !ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "udp", "0.0.0.0:5353", "127.0.0.1:5353", "")) {
		t.Error("first forwarding did not report a change")
	}
	if !ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "udp", "[::]:5353", "127.0.0.1:5353", "")) {
		t.Error("IPv6 forwarding did not report a change")
	}
	if ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "udp", "[::]:5353", "127.0.0.1:5353", "")) {
		t.Error("replayed forwarding reported a change")
	}

	// Ordering: tcp before udp before unix, then numeric port, active before failed.
	ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "tcp", "0.0.0.0:8080", "127.0.0.1:8080", ""))
	ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "tcp", "0.0.0.0:80", "127.0.0.1:8080", ""))
	ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "unix", "/run/docker.sock", "~/.lima/dev/sock/docker.sock", ""))
	ports.Apply(pfEvent("dev", lima.PortForwardFailed, "tcp", "0.0.0.0:443", "127.0.0.1:443", "permission denied"))

	want := []ForwardedPort{
		{Protocol: "tcp", GuestPort: "80", HostAddr: "127.0.0.1:8080"},
		{Protocol: "tcp", GuestPort: "8080", HostAddr: "127.0.0.1:8080"},
		{Protocol: "udp", GuestPort: "5353", HostAddr: "127.0.0.1:5353"},
		{Protocol: "unix", GuestPort: "/run/docker.sock", HostAddr: "~/.lima/dev/sock/docker.sock"},
		{Protocol: "tcp", GuestPort: "443", HostAddr: "127.0.0.1:443", Failed: true, Error: "permission denied"},
	}
	if got := ports.List("dev"); !reflect.DeepEqual(got, want) {
		t.Errorf("List() = %+v\nwant %+v", got, want)
	}
}

func TestPortForwardsStoppingRecoveryAndExiting(t *testing.T) {
	ports := NewPortForwards()
	ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "udp", "0.0.0.0:5353", "127.0.0.1:5353", ""))
	ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "udp", "[::]:5353", "127.0.0.1:5353", ""))
	ports.Apply(pfEvent("dev", lima.PortForwardFailed, "tcp", "0.0.0.0:443", "127.0.0.1:443", "permission denied"))

	// Stopping only the IPv4 listener keeps the IPv6 one visible until both stop.
	ports.Apply(pfEvent("dev", lima.PortForwardStopping, "udp", "0.0.0.0:5353", "127.0.0.1:5353", ""))
	hasPort := func(guest string) bool {
		return slices.ContainsFunc(ports.List("dev"), func(p ForwardedPort) bool { return p.GuestPort == guest })
	}
	if !hasPort("5353") {
		t.Errorf("stopping one dual-stack listener dropped 5353: %+v", ports.List("dev"))
	}
	ports.Apply(pfEvent("dev", lima.PortForwardStopping, "udp", "[::]:5353", "127.0.0.1:5353", ""))
	if hasPort("5353") {
		t.Errorf("5353 stayed after both stopped: %+v", ports.List("dev"))
	}

	// A forwarding event clears an earlier failure for the same key.
	ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "tcp", "0.0.0.0:443", "127.0.0.1:443", ""))
	if got := ports.List("dev"); len(got) != 1 || got[0].Failed {
		t.Errorf("443 did not recover: %+v", got)
	}

	// Exiting clears only that instance.
	ports.Apply(pfEvent("other", lima.PortForwardForwarding, "tcp", "0.0.0.0:9000", "127.0.0.1:9000", ""))
	if !ports.Apply(lima.Event{Instance: "dev", Exiting: true}) {
		t.Error("exiting with ports did not report a change")
	}
	if ports.Apply(lima.Event{Instance: "dev", Exiting: true}) {
		t.Error("exiting without ports reported a change")
	}
	if len(ports.List("dev")) != 0 || len(ports.List("other")) != 1 {
		t.Errorf("after exit: dev=%+v other=%+v", ports.List("dev"), ports.List("other"))
	}

	ports.Reset()
	if len(ports.List("other")) != 0 {
		t.Error("Reset did not clear the table")
	}
}

func TestForwardedPortExposure(t *testing.T) {
	for name, tc := range map[string]struct {
		port     ForwardedPort
		loopback bool
		exposed  bool
	}{
		"ipv4 loopback": {ForwardedPort{HostAddr: "127.0.0.1:8080"}, true, false},
		"ipv6 loopback": {ForwardedPort{HostAddr: "[::1]:8080"}, true, false},
		"ipv4 all":      {ForwardedPort{HostAddr: "0.0.0.0:8080"}, false, true},
		"ipv6 all":      {ForwardedPort{HostAddr: "[::]:8080"}, false, true},
		"lan ip":        {ForwardedPort{HostAddr: "192.168.1.20:8080"}, false, true},
		"failed all":    {ForwardedPort{HostAddr: "0.0.0.0:8080", Failed: true}, false, false},
		"unix socket":   {ForwardedPort{Protocol: "unix", HostAddr: "~/.lima/dev/sock/docker.sock"}, false, false},
	} {
		if got := tc.port.Loopback(); got != tc.loopback {
			t.Errorf("%s: Loopback() = %t, want %t", name, got, tc.loopback)
		}
		if got := tc.port.ExposedBeyondLoopback(); got != tc.exposed {
			t.Errorf("%s: ExposedBeyondLoopback() = %t, want %t", name, got, tc.exposed)
		}
	}
}

func TestPortForwardsConcurrentAccess(_ *testing.T) {
	ports := NewPortForwards()
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			for range 50 {
				ports.Apply(pfEvent("dev", lima.PortForwardForwarding, "tcp", "0.0.0.0:8080", "127.0.0.1:8080", ""))
				_ = ports.List("dev")
				ports.Apply(pfEvent("dev", lima.PortForwardStopping, "tcp", "0.0.0.0:8080", "127.0.0.1:8080", ""))
			}
		})
	}
	group.Wait()
}
