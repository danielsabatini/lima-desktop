package inventory

import (
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func connected(names ...string) []lima.InstanceNetwork {
	var networks []lima.InstanceNetwork
	for _, name := range names {
		networks = append(networks, lima.InstanceNetwork{Lima: name})
	}
	return networks
}

func withNetworks(name string, state lima.State, networks ...string) lima.Instance {
	return lima.Instance{Name: name, State: state, NetworksKnown: true, Networks: connected(networks...)}
}

func userNetwork(name, gateway string) lima.Network {
	return lima.Network{Name: name, Mode: lima.NetworkModeUserV2, Gateway: gateway, Netmask: "255.255.255.0"}
}

func TestNetworkInstances(t *testing.T) {
	instances := []lima.Instance{
		withNetworks("zeta", lima.StateStopped, "net"),
		withNetworks("other", lima.StateRunning, "user-v2"),
		withNetworks("alfa", lima.StateRunning, "user-v2", "net"),
	}
	if got := NetworkInstances("net", instances); !slices.Equal(got, []string{"alfa", "zeta"}) {
		t.Errorf("NetworkInstances() = %v", got)
	}
	// Other kinds of network have no name of Lima.
	if got := NetworkInstances("", []lima.Instance{{Networks: []lima.InstanceNetwork{{VZNAT: true}}}}); got != nil {
		t.Errorf("NetworkInstances(\"\") = %v", got)
	}
}

func TestCheckNetworkName(t *testing.T) {
	existing := []lima.Network{{Name: "net1"}}
	for typed, want := range map[string]string{
		"": "", "  ": "", "lab": "", " lab ": "",
		"-bad": "Use letters", "lima:a": "Use letters", "a b": "Use letters",
		"net1": "already exists",
	} {
		got := CheckNetworkName(typed, existing)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("CheckNetworkName(%q) = %q", typed, got)
		}
	}
}

func TestCheckNetworkSubnet(t *testing.T) {
	existing := []lima.Network{
		userNetwork("user-v2", "192.168.104.1"),
		{Name: "lan", Mode: lima.NetworkModeBridged, Interface: "br0"},
		{Name: "wide", Mode: lima.NetworkModeShared, Gateway: "10.8.0.1", Netmask: "255.255.0.0"},
	}
	for typed, want := range map[string]string{
		"":                 "",
		"192.168.42.0/24":  "",
		" 192.168.42.0/24": "",
		"10.9.0.0/16":      "",
		"192.168.42.1/24":  "Use the network address of the subnet: 192.168.42.0/24.",
		"192.168.42.0":     "Subnet must be",
		"192.168.42.0/31":  "Subnet must be",
		"fd00::/64":        "Subnet must be",
		"192.168.104.0/24": "user-v2 (192.168.104.0/24)",
		"192.168.0.0/16":   "overlaps",
		"10.8.7.0/24":      "wide (10.8.0.0/16)",
		"10.0.0.0/8":       "wide",
		"192.168.5.0/24":   "192.168.5.0/24",
		"192.168.4.0/22":   "192.168.5.0/24",
	} {
		got := CheckNetworkSubnet(typed, existing)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("CheckNetworkSubnet(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestNetworkAttachBlock(t *testing.T) {
	shared := lima.Network{Name: "shared", Mode: lima.NetworkModeShared}
	for name, test := range map[string]struct {
		network       lima.Network
		host, version string
		blocked       bool
	}{
		"shared on old linux":   {shared, "linux", "2.2.0", true},
		"host on old linux":     {lima.Network{Mode: lima.NetworkModeHost}, "linux", "2.0.0", true},
		"bridged on old linux":  {lima.Network{Mode: lima.NetworkModeBridged}, "linux", "2.0.0", true},
		"unknown version":       {shared, "linux", "", true},
		"shared on new linux":   {shared, "linux", "2.3.0", false},
		"user-v2 on old linux":  {userNetwork("user-v2", ""), "linux", "2.0.0", false},
		"shared on old darwin":  {shared, "darwin", "2.0.0", false},
		"custom name is shared": {lima.Network{Name: "lab", Mode: lima.NetworkModeShared}, "linux", "2.0.0", true},
	} {
		if got := NetworkAttachBlock(test.network, test.host, test.version); (got != "") != test.blocked {
			t.Errorf("%s: NetworkAttachBlock() = %q", name, got)
		}
	}
}

func TestCheckNetworkAction(t *testing.T) {
	custom := userNetwork("lab", "10.0.0.1")
	known := func(instances ...lima.Instance) NetworkView {
		return NetworkView{Instances: instances, InstancesKnown: true}
	}
	broken := lima.Instance{Name: "broken", State: lima.StateBroken}
	for name, test := range map[string]struct {
		env     environment.Environment
		network lima.Network
		view    NetworkView
		action  lima.Action
		want    string
	}{
		"unused":    {readyEnv(), custom, known(withNetworks("a", lima.StateRunning, "user-v2")), lima.ActionDelete, ""},
		"no vms":    {readyEnv(), custom, known(), lima.ActionDelete, ""},
		"not ready": {environment.Environment{}, custom, known(), lima.ActionDelete, "Lima is not ready"},
		"busy": {
			readyEnv(), custom, NetworkView{InstancesKnown: true, NetworkActive: true}, lima.ActionDelete,
			"Another operation",
		},
		"bad name": {readyEnv(), lima.Network{Name: "lima:bad"}, known(), lima.ActionDelete, "not valid"},
		"built in": {readyEnv(), userNetwork("user-v2", "10.0.0.1"), known(), lima.ActionDelete, "default"},
		"stopped instance": {
			readyEnv(), custom, known(withNetworks("b", lima.StateStopped, "lab"), withNetworks("a", lima.StateRunning, "lab")),
			lima.ActionDelete, "a, b. Disconnect it in Edit",
		},
		"not listed":     {readyEnv(), custom, NetworkView{}, lima.ActionDelete, "could not be read"},
		"unknown config": {readyEnv(), custom, known(broken), lima.ActionDelete, "broken"},
		"other action":   {readyEnv(), custom, known(), lima.ActionCreate, "not a network action"},
	} {
		got := CheckNetworkAction(test.env, test.network, test.view, test.action)
		if got.Allowed != (test.want == "") || !strings.Contains(got.Reason, test.want) {
			t.Errorf("%s: %+v, want %q", name, got, test.want)
		}
	}
}

func TestPrimaryNetwork(t *testing.T) {
	modes := map[string]lima.NetworkMode{
		"user-v2": lima.NetworkModeUserV2, "lab": lima.NetworkModeUserV2, "bridged": lima.NetworkModeBridged,
	}
	for name, test := range map[string]struct {
		networks []string
		primary  string
		known    bool
	}{
		"none":            {nil, "", true},
		"only bridged":    {[]string{"bridged"}, "", true},
		"first user-v2":   {[]string{"bridged", "lab", "user-v2"}, "lab", true},
		"unknown first":   {[]string{"custom", "lab"}, "", false},
		"known before it": {[]string{"lab", "custom"}, "lab", true},
	} {
		instance := withNetworks("dev", lima.StateStopped, test.networks...)
		primary, known := PrimaryNetwork(instance, modes)
		if primary != test.primary || known != test.known {
			t.Errorf("%s: PrimaryNetwork() = (%q, %t)", name, primary, known)
		}
	}
	// Entries that are not networks of Lima are never the primary one.
	other := lima.Instance{NetworksKnown: true, Networks: []lima.InstanceNetwork{{VZNAT: true}}}
	if primary, known := PrimaryNetwork(other, nil); primary != "" || !known {
		t.Errorf("other kinds = (%q, %t)", primary, known)
	}
}

func TestPrimaryChangeProblem(t *testing.T) {
	modes := map[string]lima.NetworkMode{
		"user-v2": lima.NetworkModeUserV2, "lab": lima.NetworkModeUserV2, "bridged": lima.NetworkModeBridged,
	}
	legacy := withNetworks("dev", lima.StateStopped, "user-v2", "lab")
	for name, test := range map[string]struct {
		instance   lima.Instance
		primary    string
		additional []string
		problem    bool
	}{
		"same primary":          {withNetworks("dev", lima.StateStopped, "user-v2"), "user-v2", nil, false},
		"swap to default":       {withNetworks("dev", lima.StateStopped, "user-v2"), "", []string{"bridged"}, false},
		"swap user-v2":          {withNetworks("dev", lima.StateStopped, "user-v2"), "lab", nil, false},
		"extra kept, unchanged": {legacy, "user-v2", []string{"lab"}, false},
		"extra kept, changed":   {legacy, "", []string{"lab"}, true},
		"extra removed":         {legacy, "", nil, false},
	} {
		if got := PrimaryChangeProblem(test.instance, modes, test.primary, test.additional); (got != "") != test.problem {
			t.Errorf("%s: PrimaryChangeProblem() = %q", name, got)
		}
	}
}
