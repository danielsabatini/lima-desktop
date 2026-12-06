package inventory

import (
	"context"
	"net/netip"
	"slices"
	"strings"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

const (
	invalidNetworkName = "Use letters and numbers, separated by single dots, hyphens or underscores (76 at most)."
	invalidSubnet      = "Subnet must be an IPv4 network address with a prefix from /8 to /30, such as 10.0.0.0/24."
	// privilegedLinuxVersion is the first Lima with the shared, host and bridged
	// networks on Linux. Older ones reject the configuration of the instance.
	privilegedLinuxVersion = "2.3.0"
	needsNewerLimaOnLinux  = "requires Lima " + privilegedLinuxVersion + " or later on Linux"
)

// defaultUserModeSubnet is the network that every instance has unless a user-v2
// one replaces it.
var defaultUserModeSubnet = netip.MustParsePrefix("192.168.5.0/24")

// NetworkListFunc returns the networks of Lima, normally from
// lima.Client.Networks.
type NetworkListFunc func(ctx context.Context) ([]lima.Network, error)

// NetworkView is what the rules of a network need to know besides the network
// itself.
type NetworkView struct {
	// Instances are the last observed instances. InstancesKnown is false when
	// they could not be listed: nothing is then known about who uses a network.
	Instances      []lima.Instance
	InstancesKnown bool
	// NetworkActive reports an operation in progress on the network, or one that
	// is connecting it.
	NetworkActive bool
}

// networkNames are the networks of Lima that the configuration of an instance
// adds, each once.
func networkNames(instance lima.Instance) []string {
	var names []string
	for _, network := range instance.Networks {
		if network.Lima != "" && !slices.Contains(names, network.Lima) {
			names = append(names, network.Lima)
		}
	}
	return names
}

// NetworkInstances returns, sorted, the names of the instances whose
// configuration connects the network, whatever their state.
func NetworkInstances(network string, instances []lima.Instance) []string {
	var names []string
	for _, instance := range instances {
		if slices.Contains(networkNames(instance), network) {
			names = append(names, instance.Name)
		}
	}
	slices.Sort(names)
	return names
}

// CheckNetworkName explains why a name cannot be used for a new network, or
// returns "" if it can. An empty name is not explained, since nothing was typed.
func CheckNetworkName(typed string, existing []lima.Network) string {
	name := strings.TrimSpace(typed)
	switch {
	case name == "":
		return ""
	case lima.ValidateName(name) != nil:
		return invalidNetworkName
	case slices.ContainsFunc(existing, func(n lima.Network) bool { return n.Name == name }):
		return "A network named " + name + " already exists."
	default:
		return ""
	}
}

// CheckNetworkSubnet explains why a subnet cannot be used for a new network, or
// returns "". Lima accepts subnets that overlap, which then do not work.
func CheckNetworkSubnet(typed string, existing []lima.Network) string {
	text := strings.TrimSpace(typed)
	if text == "" {
		return ""
	}
	prefix, err := lima.ParseSubnetCIDR(text)
	if err != nil {
		if typed, parsed := netip.ParsePrefix(text); parsed == nil && typed.Addr().Is4() &&
			typed.Bits() >= 8 && typed.Bits() <= 30 && typed != typed.Masked() {
			masked := typed.Masked()
			return "Use the network address of the subnet: " + masked.Masked().String() + "."
		}
		return invalidSubnet
	}
	if prefix.Overlaps(defaultUserModeSubnet) {
		return "The subnet overlaps " + defaultUserModeSubnet.String() +
			", used by the default user-mode network of Lima."
	}
	for _, network := range existing {
		if other, ok := network.Prefix(); ok && prefix.Overlaps(other) {
			return "The subnet overlaps the network " + network.Name + " (" + other.Masked().String() + ")."
		}
	}
	return ""
}

// NetworkAttachBlock explains why an instance connected to a network with the
// Lima CLI cannot use it with this Lima, or returns "". An unknown version is
// treated as an old one.
func NetworkAttachBlock(network lima.Network, hostOS, limaVersion string) string {
	if !network.Privileged() || hostOS != "linux" {
		return ""
	}
	if supported, err := lima.AtLeast(limaVersion, privilegedLinuxVersion); err == nil && supported {
		return ""
	}
	return needsNewerLimaOnLinux
}

// CheckNetworkAction is the single rule of network action availability. It
// covers ActionDelete, and is pure.
func CheckNetworkAction(
	env environment.Environment, network lima.Network, view NetworkView, action lima.Action,
) Availability {
	reason := ""
	switch {
	case env.Readiness != environment.Ready:
		reason = "Lima is not ready"
	case view.NetworkActive:
		reason = "Another operation is in progress for this network"
	case lima.ValidateName(network.Name) != nil:
		reason = "The network name is not valid"
	case action != lima.ActionDelete:
		reason = "The action is not a network action"
	default:
		reason = deleteNetworkReason(network, view)
	}
	return Availability{Allowed: reason == "", Reason: reason}
}

// deleteNetworkReason explains a network that cannot be deleted. Lima deletes it
// anyway, and the instances connected to it then fail to load.
func deleteNetworkReason(network lima.Network, view NetworkView) string {
	switch {
	case network.BuiltIn():
		return "The default networks of Lima cannot be deleted"
	case !view.InstancesKnown:
		return "The instances could not be read, so it is not known whether the network is used"
	}
	if names := NetworkInstances(network.Name, view.Instances); len(names) > 0 {
		return "The network is connected to " + strings.Join(names, ", ") + ". Disconnect it in Edit first"
	}
	var unknown []string
	for _, instance := range view.Instances {
		if !instance.NetworksKnown {
			unknown = append(unknown, instance.Name)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		return "The networks of " + strings.Join(unknown, ", ") + " are unknown, so it may be used"
	}
	return ""
}

// PrimaryNetwork returns the network of eth0, which Lima uses for SSH and port
// forwarding: the first user-v2 network of the configuration, as Lima chooses
// it, or "" for the default user-mode one. The other networks are added as
// further interfaces; with a lower metric, one of them may carry the default
// route. known is false while the mode of a network before it is
// unknown, since that network could be the primary one.
func PrimaryNetwork(instance lima.Instance, modes map[string]lima.NetworkMode) (name string, known bool) {
	for _, network := range instance.Networks {
		if network.Lima == "" {
			continue
		}
		switch modes[network.Lima] {
		case lima.NetworkModeUserV2:
			return network.Lima, true
		case "":
			return "", false
		}
	}
	return "", true
}

// PrimaryChangeProblem explains a choice of networks that would not give the
// chosen primary network, or returns "". Lima takes the first user-v2 network of
// the configuration: another one kept would become the primary one instead.
func PrimaryChangeProblem(
	instance lima.Instance, modes map[string]lima.NetworkMode, primary string, additional []string,
) string {
	current, _ := PrimaryNetwork(instance, modes)
	if primary == current {
		return ""
	}
	if slices.ContainsFunc(additional, func(name string) bool { return modes[name] == lima.NetworkModeUserV2 }) {
		return "Disconnect the other user-v2 networks to change the Lima connection: Lima uses the first one."
	}
	return ""
}
