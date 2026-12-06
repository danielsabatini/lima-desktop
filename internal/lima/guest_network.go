package lima

import (
	"bytes"
	"context"
	"net/netip"
	"regexp"
	"strings"
)

// GuestAddress is an IPv4 address of an interface of a running guest.
type GuestAddress struct {
	Interface string
	Address   netip.Prefix
}

var (
	// guestLinkLine starts the lines of "ip addr" that name an interface, such
	// as "2: eth0: <...>" or "3: eth0@if5: <...>".
	guestLinkLine = regexp.MustCompile(`^\d+: ([A-Za-z0-9][A-Za-z0-9._-]{0,14})(@[^:]*)?: `)
	// guestInetLine is an IPv4 address of the interface named before it.
	guestInetLine = regexp.MustCompile(`^\s+inet (\S+) `)
)

// GuestAddresses returns the IPv4 addresses of a running Linux instance, as the
// guest reports them. Lima does not report them: only the guest knows the
// address that DHCP gave it.
//
// It runs a fixed command that only reads, and never starts the instance. The
// answer comes from the guest, so only well-formed interfaces and addresses
// are kept, and the loopback is left out.
func (c Client) GuestAddresses(ctx context.Context, name string) ([]GuestAddress, error) {
	what := "read the addresses of instance " + name
	if err := ValidateName(name); err != nil {
		return nil, &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}
	// BusyBox, in Alpine, has no "ip -o": the full output is read instead.
	output, err := c.query(ctx, what, maxOSReleaseBytes,
		"shell", "--start=false", "--workdir=/", name, "ip", "-4", "addr")
	if err != nil {
		return nil, err
	}
	return parseGuestAddresses(output), nil
}

func parseGuestAddresses(output []byte) []GuestAddress {
	var addresses []GuestAddress
	current := ""
	for line := range bytes.Lines(output) {
		text := strings.TrimRight(string(line), "\r\n")
		if match := guestLinkLine.FindStringSubmatch(text); match != nil {
			current = match[1]
			continue
		}
		match := guestInetLine.FindStringSubmatch(text)
		if match == nil || current == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(match[1])
		if err != nil || !prefix.Addr().Is4() || prefix.Addr().IsLoopback() {
			continue
		}
		addresses = append(addresses, GuestAddress{Interface: current, Address: prefix})
	}
	return addresses
}
