package lima

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// NetworkMode is how Lima connects the instances of a network.
type NetworkMode string

// Modes of "limactl network". All but user-v2 need a privileged helper, set up
// by the user with "limactl sudoers", and the application only reads them:
// Lima Desktop creates and connects user-v2 networks only (018 research R11).
const (
	NetworkModeUserV2  NetworkMode = "user-v2"
	NetworkModeShared  NetworkMode = "shared"
	NetworkModeHost    NetworkMode = "host"
	NetworkModeBridged NetworkMode = "bridged"
)

// NetworkModes are the modes of Lima, each the name of one of its default
// networks.
var NetworkModes = []NetworkMode{NetworkModeUserV2, NetworkModeShared, NetworkModeHost, NetworkModeBridged}

// Privileged reports a mode that needs root, granted outside the application.
func (m NetworkMode) Privileged() bool {
	return m == NetworkModeShared || m == NetworkModeHost || m == NetworkModeBridged
}

// A gateway needs room for itself and for at least one instance, and Lima
// networks are not larger than a class A.
const (
	minimumPrefixBits = 8
	maximumPrefixBits = 30
)

// Network is a named network of Lima ("limactl network").
type Network struct {
	// Name identifies the network. It is external input: validate it with
	// ValidateName before passing it to a command.
	Name string
	// Mode is as reported, which may be none of the known ones.
	Mode NetworkMode
	// Gateway and Netmask are empty for a bridged network.
	Gateway string
	Netmask string
	DHCPEnd string
	// Interface is the one of the computer that a bridged network uses.
	Interface string
}

// IsBuiltInNetwork reports one of the networks that Lima defines by itself,
// each named after its mode.
func IsBuiltInNetwork(name string) bool {
	return slices.Contains(NetworkModes, NetworkMode(name))
}

// BuiltIn reports a network that Lima defines by itself.
func (n Network) BuiltIn() bool {
	return IsBuiltInNetwork(n.Name)
}

// Privileged reports a network that needs root to be used.
func (n Network) Privileged() bool {
	return n.Mode.Privileged()
}

// Prefix returns the gateway with the length of its subnet, or false if the
// network has none that can be understood.
func (n Network) Prefix() (netip.Prefix, bool) {
	gateway, err := netip.ParseAddr(n.Gateway)
	if err != nil || !gateway.Is4() {
		return netip.Prefix{}, false
	}
	mask, err := netip.ParseAddr(n.Netmask)
	if err != nil || !mask.Is4() {
		return netip.Prefix{}, false
	}
	raw := mask.As4()
	value := binary.BigEndian.Uint32(raw[:])
	ones := bits.LeadingZeros32(^value)
	// The ones of a mask are all at its start.
	if bits.OnesCount32(value) != ones {
		return netip.Prefix{}, false
	}
	return netip.PrefixFrom(gateway, ones), true
}

// Subnet returns the network of the gateway and netmask, such as
// "192.168.104.0/24", or "" if they cannot be understood.
func (n Network) Subnet() string {
	if prefix, ok := n.Prefix(); ok {
		return prefix.Masked().String()
	}
	return ""
}

// UserV2Gateway is the gateway, and DNS server, of a user-v2 network: Lima
// always takes the second address of the subnet, whatever gateway it was
// given. The first one goes to an instance (research R13).
func UserV2Gateway(subnet netip.Prefix) netip.Addr {
	return subnet.Masked().Addr().Next().Next()
}

// ParseSubnetCIDR reads a subnet such as "10.0.0.0/24". The address must be
// that of the subnet itself, so that what is typed is what Lima uses.
func ParseSubnetCIDR(text string) (netip.Prefix, error) {
	prefix, err := netip.ParsePrefix(text)
	if err != nil || !prefix.Addr().Is4() {
		return netip.Prefix{}, errors.New("the subnet is not an IPv4 address with a prefix length")
	}
	if prefix.Bits() < minimumPrefixBits || prefix.Bits() > maximumPrefixBits {
		return netip.Prefix{}, errors.New("the prefix length must be from " + strconv.Itoa(minimumPrefixBits) +
			" to " + strconv.Itoa(maximumPrefixBits))
	}
	if prefix != prefix.Masked() {
		return netip.Prefix{}, errors.New("the subnet must start at its network address, " + prefix.Masked().String())
	}
	return prefix, nil
}

// networkEntry lists the fields of "limactl network list --json".
type networkEntry struct {
	Name      string `json:"name"`
	Mode      string `json:"mode"`
	Gateway   string `json:"gateway"`
	DHCPEnd   string `json:"dhcpEnd"`
	Netmask   string `json:"netmask"`
	Interface string `json:"interface"`
}

// Networks runs "limactl network list". It returns every network or an error,
// never a partial list, which could make an existing network look deleted.
func (c Client) Networks(ctx context.Context) ([]Network, error) {
	const what = "list networks"
	output, err := c.query(ctx, what, maxListBytes, "network", "list", "--json")
	if err != nil {
		return nil, err
	}
	var networks []Network
	nameless := false
	// The output has one JSON object per line.
	for line := range bytes.Lines(output) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var entry networkEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, unreadableOutput(what, fmt.Errorf("network %d: %w", len(networks)+1, err))
		}
		nameless = nameless || entry.Name == ""
		networks = append(networks, Network{
			Name: entry.Name, Mode: NetworkMode(entry.Mode), Gateway: entry.Gateway,
			Netmask: entry.Netmask, DHCPEnd: entry.DHCPEnd, Interface: entry.Interface,
		})
	}
	if !nameless {
		return networks, nil
	}

	// Lima 2.0.0 omits the names from the JSON; only its table has them.
	table, err := c.query(ctx, what, maxListBytes, "network", "list")
	if err != nil {
		return nil, err
	}
	if err := nameNetworks(networks, table); err != nil {
		return nil, unreadableOutput(what, err)
	}
	return networks, nil
}

// nameNetworks takes the names from the table, which lists the networks in the
// same order as the JSON. Every column both have must agree, so that a name is
// never given to the wrong network.
func nameNetworks(networks []Network, table []byte) error {
	var rows [][]string
	for line := range strings.Lines(string(table)) {
		if fields := strings.Fields(line); len(fields) > 0 {
			rows = append(rows, fields)
		}
	}
	if len(rows) == 0 || !slices.Equal(rows[0], []string{"NAME", "MODE", "GATEWAY", "INTERFACE"}) {
		return errors.New("the table of networks has unknown columns")
	}
	rows = rows[1:]
	if len(rows) != len(networks) {
		return errors.New("the table and the list of networks differ")
	}
	blank := func(text string) string {
		if text == "-" {
			return ""
		}
		return text
	}
	for i, row := range rows {
		if len(row) != 4 {
			return fmt.Errorf("network %d: the row cannot be read", i+1)
		}
		gateway, _, _ := strings.Cut(blank(row[2]), "/")
		network := &networks[i]
		if string(network.Mode) != row[1] || network.Gateway != gateway || network.Interface != blank(row[3]) {
			return fmt.Errorf("network %d: the table and the list differ", i+1)
		}
		network.Name = row[0]
	}
	return nil
}

// NetworkRequest creates a user-v2 network or deletes a network.
type NetworkRequest struct {
	Name   string
	Action Action
	// Subnet, such as "10.0.0.0/24", is required by ActionCreate and must be
	// empty for ActionDelete.
	Subnet string
}

// args validates the request and returns the subcommand and its flags.
func (r NetworkRequest) args() ([]string, error) {
	if ValidateName(r.Name) != nil {
		return nil, errors.New("the network name is not valid")
	}
	switch r.Action {
	case ActionDelete:
		if r.Subnet != "" {
			return nil, errors.New("a deletion takes only the name")
		}
		// Lima deletes its own networks without complaint.
		if IsBuiltInNetwork(r.Name) {
			return nil, errors.New("the default networks of Lima are not deleted")
		}
		// Lima refuses to delete a network without --force.
		return []string{"delete", "--force"}, nil
	case ActionCreate:
		return r.createArgs()
	default:
		return nil, errors.New("the action is not a network action")
	}
}

// createArgs creates a user-v2 network, the only mode that needs no root.
func (r NetworkRequest) createArgs() ([]string, error) {
	subnet, err := ParseSubnetCIDR(r.Subnet)
	if err != nil {
		return nil, err
	}
	// The mode is written although it is the default of Lima, so that a change
	// of the default never creates another kind of network.
	// Lima takes the subnet out of --gateway and ignores the rest: the subnet
	// itself is accepted and works (research R13).
	return []string{"create", "--mode=" + string(NetworkModeUserV2), "--gateway=" + subnet.String()}, nil
}

// NetworkCommand returns the CLI command of a network action, or false if the
// request is incomplete or unsafe. Every value it holds has been validated and
// needs no quoting.
func NetworkCommand(request NetworkRequest) (string, bool) {
	if _, err := request.args(); err != nil {
		return "", false
	}
	if request.Action == ActionDelete {
		return "limactl network delete --force " + request.Name, true
	}
	// user-v2 is the default mode of Lima. The subnet was validated by args.
	return "limactl network create " + request.Name + " --gateway " + request.Subnet, true
}

// Network runs a network action and waits for limactl to finish. The command is
// not cancelled by ctx and keeps running if the application is closed.
func (c Client) Network(ctx context.Context, request NetworkRequest, progress ProgressFunc) (Diagnostic, error) {
	what := strings.ToLower(string(request.Action)) + " network " + request.Name
	args, err := request.args()
	if err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}

	// "--" ends the flags, so the name can never be read as one.
	args = append(append([]string{"network"}, args...), "--", request.Name)
	result, err := c.Runner.Run(ctx, c.lifecycle(args, progress))
	diagnostic := NewDiagnostic(result, c.Redactor)
	if err == nil || (result.ExitCode == 0 && errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, nil
	}
	return diagnostic, &Error{
		Context: what, Cause: c.cause(result, err), Retryable: true,
		SuggestedAction: "Check the diagnostic details and try again", Err: err,
	}
}
