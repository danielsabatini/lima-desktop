package inventory

import (
	"cmp"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"sync"

	"lima-desktop/internal/lima"
)

// ForwardedPort is an active or failed port forwarding of an instance, ready
// for display.
type ForwardedPort struct {
	Protocol  string
	GuestPort string
	HostAddr  string
	Failed    bool
	Error     string
}

// Loopback reports an active forwarding bound to a loopback address on the
// host, such as 127.0.0.1 or ::1.
func (p ForwardedPort) Loopback() bool {
	addr, ok := p.hostIP()
	return ok && addr.IsLoopback()
}

// ExposedBeyondLoopback reports an active forwarding bound to a non-loopback
// address on the host, such as 0.0.0.0 or a LAN IP.
func (p ForwardedPort) ExposedBeyondLoopback() bool {
	addr, ok := p.hostIP()
	return ok && !addr.IsLoopback()
}

func (p ForwardedPort) hostIP() (netip.Addr, bool) {
	if p.Failed {
		return netip.Addr{}, false
	}
	host, _, err := net.SplitHostPort(p.HostAddr)
	if err != nil {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(host)
	return addr, err == nil
}

type portKey struct {
	protocol  string
	guestAddr string
}

type portRecord struct {
	hostAddr string
	failed   bool
	err      string
}

// PortForwards tracks the forwarded ports of each instance reported by
// "limactl watch". It is safe for concurrent use.
type PortForwards struct {
	mu     sync.Mutex
	byName map[string]map[portKey]portRecord
}

// NewPortForwards returns an empty port forwarding table.
func NewPortForwards() *PortForwards {
	return &PortForwards{byName: map[string]map[portKey]portRecord{}}
}

// Reset clears the table, for example when the watcher restarts.
func (p *PortForwards) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.byName = map[string]map[portKey]portRecord{}
}

// Apply updates the ports of event.Instance and reports whether the table
// changed.
func (p *PortForwards) Apply(event lima.Event) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if event.Exiting {
		if len(p.byName[event.Instance]) == 0 {
			return false
		}
		delete(p.byName, event.Instance)
		return true
	}
	pf := event.PortForward
	if pf == nil || pf.Type == lima.PortForwardNotForwarding {
		return false
	}
	key := portKey{protocol: pf.Protocol, guestAddr: pf.GuestAddr}
	switch pf.Type {
	case lima.PortForwardStopping:
		entries := p.byName[event.Instance]
		if _, found := entries[key]; !found {
			return false
		}
		delete(entries, key)
		return true
	case lima.PortForwardForwarding:
		return p.put(event.Instance, key, portRecord{hostAddr: pf.HostAddr})
	case lima.PortForwardFailed:
		return p.put(event.Instance, key, portRecord{hostAddr: pf.HostAddr, failed: true, err: pf.Error})
	default:
		return false
	}
}

func (p *PortForwards) put(instance string, key portKey, record portRecord) bool {
	entries := p.byName[instance]
	if entries == nil {
		entries = map[portKey]portRecord{}
		p.byName[instance] = entries
	}
	if current, found := entries[key]; found && current == record {
		return false
	}
	entries[key] = record
	return true
}

// List returns the consolidated, deterministically sorted forwarded ports of
// instance. Dual-stack IPv4 and IPv6 listeners pointing to the same host
// address appear once.
func (p *PortForwards) List(instance string) []ForwardedPort {
	p.mu.Lock()
	entries := p.byName[instance]
	if len(entries) == 0 {
		p.mu.Unlock()
		return nil
	}
	seen := make(map[ForwardedPort]struct{}, len(entries))
	result := make([]ForwardedPort, 0, len(entries))
	for key, record := range entries {
		port := ForwardedPort{
			Protocol:  key.protocol,
			GuestPort: guestTarget(key.protocol, key.guestAddr),
			HostAddr:  record.hostAddr,
			Failed:    record.failed,
			Error:     record.err,
		}
		if _, duplicate := seen[port]; duplicate {
			continue
		}
		seen[port] = struct{}{}
		result = append(result, port)
	}
	p.mu.Unlock()

	slices.SortFunc(result, compareForwardedPorts)
	return result
}

func guestTarget(protocol, addr string) string {
	if protocol == "unix" {
		return addr
	}
	if _, port, err := net.SplitHostPort(addr); err == nil && port != "" {
		return port
	}
	return addr
}

func compareForwardedPorts(a, b ForwardedPort) int {
	if a.Failed != b.Failed {
		if a.Failed {
			return 1
		}
		return -1
	}
	if order := cmp.Compare(protocolOrder(a.Protocol), protocolOrder(b.Protocol)); order != 0 {
		return order
	}
	if order := compareGuestPort(a.GuestPort, b.GuestPort); order != 0 {
		return order
	}
	if order := cmp.Compare(a.HostAddr, b.HostAddr); order != 0 {
		return order
	}
	return cmp.Compare(a.Error, b.Error)
}

func protocolOrder(protocol string) int {
	switch protocol {
	case "tcp":
		return 0
	case "udp":
		return 1
	default:
		return 2
	}
}

func compareGuestPort(a, b string) int {
	pa, errA := strconv.Atoi(a)
	pb, errB := strconv.Atoi(b)
	if errA == nil && errB == nil {
		return cmp.Compare(pa, pb)
	}
	return cmp.Compare(a, b)
}
