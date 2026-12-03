package lima

import (
	"context"
	"errors"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// repliesRunner answers each command with the next prepared result.
type repliesRunner struct {
	results  []Result
	errs     []error
	commands []Command
}

func (r *repliesRunner) Run(_ context.Context, command Command) (Result, error) {
	i := len(r.commands)
	r.commands = append(r.commands, command)
	var result Result
	if i < len(r.results) {
		result = r.results[i]
	}
	var err error
	if i < len(r.errs) {
		err = r.errs[i]
	}
	return result, err
}

func wantNetworks(bridge string) []Network {
	const mask = "255.255.255.0"
	return []Network{
		{Name: "bridged", Mode: NetworkModeBridged, Interface: bridge},
		{Name: "host", Mode: NetworkModeHost, Gateway: "192.168.106.1", DHCPEnd: "192.168.106.254", Netmask: mask},
		{Name: "lan1", Mode: NetworkModeBridged, Interface: "br9"},
		{Name: "net1", Mode: NetworkModeUserV2, Gateway: "192.168.42.1", Netmask: mask},
		{Name: "shared", Mode: NetworkModeShared, Gateway: "192.168.105.1", DHCPEnd: "192.168.105.254", Netmask: mask},
		{Name: "user-v2", Mode: NetworkModeUserV2, Gateway: "192.168.104.1", Netmask: mask},
	}
}

// Lima 2.3.0 names each network in JSON; 2.0.0 does not, and the names come from
// the table.
func TestClientNetworksContract(t *testing.T) {
	for version, tc := range map[string]struct {
		bridge   string
		commands int
	}{"v2.0.0": {"en0", 2}, "v2.3.0": {"br0", 1}} {
		t.Run(version, func(t *testing.T) {
			runner := &repliesRunner{results: []Result{
				{Stdout: fixture(t, version, "network-list.jsonl")},
				{Stdout: fixture(t, version, "network-list.txt")},
			}}
			networks, err := Client{Runner: runner}.Networks(context.Background())
			if err != nil {
				t.Fatalf("Networks() error = %v", err)
			}
			if want := wantNetworks(tc.bridge); !reflect.DeepEqual(networks, want) {
				t.Errorf("Networks() = %+v, want %+v", networks, want)
			}
			if len(runner.commands) != tc.commands {
				t.Fatalf("commands = %+v", runner.commands)
			}
			first := runner.commands[0]
			if !slices.Equal(first.Args, []string{"network", "list", "--json"}) || first.StdoutLimit != 16<<20 ||
				first.Detached {
				t.Errorf("command = %+v", first)
			}
			if tc.commands == 2 && !slices.Equal(runner.commands[1].Args, []string{"network", "list"}) {
				t.Errorf("second command = %+v", runner.commands[1])
			}
		})
	}
}

func TestClientNetworksRefusesWhatItCannotTrust(t *testing.T) {
	const nameless = `{"mode":"user-v2","gateway":"192.168.42.1","netmask":"255.255.255.0"}` + "\n"
	const header = "NAME       MODE       GATEWAY             INTERFACE\n"
	row := func(name, mode, gateway, iface string) string {
		return strings.Join([]string{name, mode, gateway, iface}, "   ") + "\n"
	}
	good := row("net1", "user-v2", "192.168.42.1/24", "-")
	for name, outputs := range map[string][2]string{
		"not json":          {"nope\n", ""},
		"second bad":        {`{"name":"a","mode":"user-v2"}` + "\n{\n", ""},
		"no table":          {nameless, ""},
		"other header":      {nameless, "NAME MODE GATEWAY\n" + good},
		"fewer rows":        {nameless + nameless, header + good},
		"more rows":         {nameless, header + good + row("b", "user-v2", "192.168.42.1/24", "-")},
		"other mode":        {nameless, header + row("net1", "shared", "192.168.42.1/24", "-")},
		"other gateway":     {nameless, header + row("net1", "user-v2", "192.168.43.1/24", "-")},
		"other interface":   {nameless, header + row("net1", "user-v2", "192.168.42.1/24", "br0")},
		"name with a space": {nameless, header + row("my net", "user-v2", "192.168.42.1/24", "-")},
	} {
		runner := &repliesRunner{results: []Result{{Stdout: []byte(outputs[0])}, {Stdout: []byte(outputs[1])}}}
		networks, err := Client{Runner: runner}.Networks(context.Background())
		var structured *Error
		if networks != nil || !errors.As(err, &structured) || !structured.Retryable {
			t.Errorf("%s: Networks() = (%v, %v)", name, networks, err)
		}
	}
	for name, runner := range map[string]*repliesRunner{
		"json command fails":  {errs: []error{errors.New("boom")}},
		"table command fails": {results: []Result{{Stdout: []byte(nameless)}}, errs: []error{nil, errors.New("boom")}},
	} {
		if networks, err := (Client{Runner: runner}).Networks(context.Background()); err == nil || networks != nil {
			t.Errorf("%s: Networks() = (%v, %v)", name, networks, err)
		}
	}
	if networks, err := (Client{Runner: &fakeRunner{}}).Networks(context.Background()); err != nil || len(networks) != 0 {
		t.Errorf("empty output = (%v, %v)", networks, err)
	}
}

func TestNetworkProperties(t *testing.T) {
	networks := wantNetworks("br0")
	builtIn := map[string]bool{"bridged": true, "host": true, "shared": true, "user-v2": true}
	privileged := map[string]bool{"bridged": true, "host": true, "shared": true, "lan1": true}
	for _, network := range networks {
		if network.BuiltIn() != builtIn[network.Name] || network.Privileged() != privileged[network.Name] {
			t.Errorf("%s: BuiltIn = %t, Privileged = %t", network.Name, network.BuiltIn(), network.Privileged())
		}
	}
	if got := networks[3].Subnet(); got != "192.168.42.0/24" {
		t.Errorf("Subnet() = %q", got)
	}
	if prefix, ok := networks[3].Prefix(); !ok || prefix != netip.MustParsePrefix("192.168.42.1/24") {
		t.Errorf("Prefix() = (%v, %t)", prefix, ok)
	}
	for name, network := range map[string]Network{
		"bridged":      {},
		"bad gateway":  {Gateway: "x", Netmask: "255.255.255.0"},
		"bad mask":     {Gateway: "10.0.0.1", Netmask: "x"},
		"holey mask":   {Gateway: "10.0.0.1", Netmask: "255.0.255.0"},
		"ipv6 gateway": {Gateway: "fd00::1", Netmask: "255.255.255.0"},
	} {
		if _, ok := network.Prefix(); ok {
			t.Errorf("%s: Prefix() succeeded", name)
		}
	}
	if got := (Network{Gateway: "10.0.0.1"}).Subnet(); got != "" {
		t.Errorf("Subnet() without a mask = %q", got)
	}
}

func TestParseSubnetCIDR(t *testing.T) {
	for _, text := range []string{"192.168.42.0/24", "10.0.0.0/8", "192.168.42.4/30", "172.16.0.0/16"} {
		if prefix, err := ParseSubnetCIDR(text); err != nil || prefix.String() != text {
			t.Errorf("ParseSubnetCIDR(%q) = (%v, %v)", text, prefix, err)
		}
	}
	for _, text := range []string{
		"", "192.168.42.0", "notanip/24", "192.168.42.1/24", "192.168.42.255/24", "10.0.0.0/7",
		"192.168.42.0/31", "192.168.42.0/32", "192.168.42.0/33", "fd00::/64", " 192.168.42.0/24",
	} {
		if prefix, err := ParseSubnetCIDR(text); err == nil {
			t.Errorf("ParseSubnetCIDR(%q) = %v", text, prefix)
		}
	}
}

// Lima keeps only the subnet of the gateway it is given: the guest is
// routed through the second address (research R13).
func TestUserV2Gateway(t *testing.T) {
	for subnet, want := range map[string]string{
		"192.168.42.0/24": "192.168.42.2", "10.0.0.0/8": "10.0.0.2", "192.168.42.4/30": "192.168.42.6",
	} {
		if got := UserV2Gateway(netip.MustParsePrefix(subnet)).String(); got != want {
			t.Errorf("UserV2Gateway(%s) = %s, want %s", subnet, got, want)
		}
	}
}

func TestNetworkCommandsAndArguments(t *testing.T) {
	cases := []struct {
		request NetworkRequest
		args    []string
		command string
	}{
		{NetworkRequest{Name: "net1", Action: ActionCreate, Subnet: "192.168.42.0/24"},
			[]string{"network", "create", "--mode=user-v2", "--gateway=192.168.42.0/24", "--", "net1"},
			"limactl network create net1 --gateway 192.168.42.0/24"},
		{NetworkRequest{Name: "net1", Action: ActionCreate, Subnet: "10.1.0.0/16"},
			[]string{"network", "create", "--mode=user-v2", "--gateway=10.1.0.0/16", "--", "net1"},
			"limactl network create net1 --gateway 10.1.0.0/16"},
		// Lima refuses to delete a network without --force.
		{NetworkRequest{Name: "net1", Action: ActionDelete},
			[]string{"network", "delete", "--force", "--", "net1"},
			"limactl network delete --force net1"},
	}
	for _, tc := range cases {
		runner := &fakeRunner{}
		if _, err := (Client{Runner: runner}).Network(context.Background(), tc.request, nil); err != nil {
			t.Fatalf("%+v: %v", tc.request, err)
		}
		command := runner.commands[0]
		if !slices.Equal(command.Args, tc.args) || !command.Detached || runner.deadline != 0 {
			t.Errorf("command = %+v, want %v", command, tc.args)
		}
		if got, ok := NetworkCommand(tc.request); !ok || got != tc.command {
			t.Errorf("NetworkCommand() = (%q, %t), want %q", got, ok, tc.command)
		}
	}
}

func TestNetworkRefusesUnsafeInput(t *testing.T) {
	create := func(change func(*NetworkRequest)) NetworkRequest {
		request := NetworkRequest{Name: "n", Action: ActionCreate, Subnet: "10.0.0.0/24"}
		change(&request)
		return request
	}
	requests := map[string]NetworkRequest{
		"flag name":     create(func(r *NetworkRequest) { r.Name = "--force" }),
		"yq name":       create(func(r *NetworkRequest) { r.Name = `a" = {` }),
		"colon name":    create(func(r *NetworkRequest) { r.Name = "lima:a" }),
		"empty name":    create(func(r *NetworkRequest) { r.Name = "" }),
		"no subnet":     create(func(r *NetworkRequest) { r.Subnet = "" }),
		"host address":  create(func(r *NetworkRequest) { r.Subnet = "10.0.0.1/24" }),
		"other action":  {Name: "n", Action: ActionStart},
		"delete subnet": {Name: "n", Action: ActionDelete, Subnet: "10.0.0.0/24"},
		"delete a flag": {Name: "-n", Action: ActionDelete},
	}
	// With --force Lima deletes its own networks without complaint.
	for _, name := range []string{"user-v2", "shared", "host", "bridged"} {
		requests["delete "+name] = NetworkRequest{Name: name, Action: ActionDelete}
	}
	for name, request := range requests {
		runner := &fakeRunner{}
		var structured *Error
		if _, err := (Client{Runner: runner}).Network(context.Background(), request, nil); !errors.As(err, &structured) {
			t.Errorf("%s: error = %v", name, err)
		}
		if len(runner.commands) != 0 {
			t.Errorf("%s: limactl was run", name)
		}
		if _, ok := NetworkCommand(request); ok {
			t.Errorf("%s: command offered", name)
		}
	}
}

func TestNetworkFailureIsStructured(t *testing.T) {
	runner := &fakeRunner{
		err:    &ExitError{Code: 1},
		result: Result{ExitCode: 1, Stderr: []byte(`time="x" level=fatal msg="network net1 already exists"` + "\n")},
	}
	_, err := Client{Runner: runner}.Network(context.Background(),
		NetworkRequest{Name: "net1", Action: ActionCreate, Subnet: "10.0.0.0/24"}, nil)
	var structured *Error
	if !errors.As(err, &structured) || !strings.Contains(structured.Cause, "already exists") ||
		structured.Context != "create network net1" {
		t.Errorf("error = %+v", err)
	}
}
