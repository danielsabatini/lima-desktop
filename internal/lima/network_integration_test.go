//go:build integration

package lima

import (
	"errors"
	"slices"
	"testing"
)

// TestIntegrationNetworks checks, on both Lima releases, the whole life of a
// network and its connection to a stopped instance (018 SC-001). Only
// definitions are written: none needs privileges until an instance starts.
func TestIntegrationNetworks(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}

	names := func() []string {
		t.Helper()
		networks, err := client.Networks(t.Context())
		if err != nil {
			t.Fatalf("Networks() = %v", err)
		}
		var names []string
		for _, network := range networks {
			names = append(names, network.Name)
		}
		slices.Sort(names)
		return names
	}
	defaults := []string{"bridged", "host", "shared", "user-v2"}
	if got := names(); !slices.Equal(got, defaults) {
		t.Fatalf("default networks = %v", got)
	}

	do := func(request NetworkRequest) error {
		_, err := client.Network(t.Context(), request, nil)
		return err
	}
	for _, request := range []NetworkRequest{
		{Name: "lab", Action: ActionCreate, Subnet: "192.168.42.0/24"},
		{Name: "extra", Action: ActionCreate, Subnet: "10.11.0.0/16"},
	} {
		if err := do(request); err != nil {
			t.Fatalf("create %s = %v", request.Name, err)
		}
	}
	// A bridged network, as created with the CLI, is listed and can be deleted.
	mustRun(t, runner, "network", "create", "--mode=bridged", "--interface=br9", "--", "lan")
	var structured *Error
	err := do(NetworkRequest{Name: "lab", Action: ActionCreate, Subnet: "192.168.60.0/24"})
	if !errors.As(err, &structured) {
		t.Errorf("creating an existing network succeeded: %v", err)
	}

	// Each name stays with its own values, also where they come from the table.
	networks, err := client.Networks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"lab": "192.168.42.0/24", "extra": "10.11.0.0/16", "lan": "br9", "user-v2": "192.168.104.0/24"}
	for _, network := range networks {
		value := network.Subnet()
		if network.Mode == NetworkModeBridged {
			value = network.Interface
		}
		if expected, ok := want[network.Name]; ok && value != expected {
			t.Errorf("%s = %q, want %q", network.Name, value, expected)
		}
	}

	createInstance(t, runner, "vm")
	connectAndDisconnect(t, client, runner)

	if err := do(NetworkRequest{Name: "lan", Action: ActionDelete}); err != nil {
		t.Fatalf("delete = %v", err)
	}
	if got := names(); slices.Contains(got, "lan") || !slices.Contains(got, "lab") {
		t.Errorf("networks after the deletion = %v", got)
	}

	// Why the application never deletes a network in use: Lima does, and then
	// reports nothing of the configuration of the instance.
	if err := do(NetworkRequest{Name: "extra", Action: ActionDelete}); err != nil {
		t.Fatalf("delete = %v", err)
	}
	if instance := listSingle(t, client); instance.NetworksKnown {
		t.Errorf("instance with an undefined network = %+v", instance.Networks)
	}
}

// connectAndDisconnect changes the networks of a stopped instance and checks
// that an entry written outside the application keeps its options.
func connectAndDisconnect(t *testing.T, client Client, runner ExecRunner) {
	t.Helper()
	const address = "52:55:55:12:34:56"
	mustRun(t, runner, "edit", "--tty=false", "--set",
		`.networks = [{"lima": "extra", "macAddress": "`+address+`", "interface": "eth9", "metric": 250}]`, "--", "vm")
	kept := InstanceNetwork{Lima: "extra", Interface: "eth9", MACAddress: address, Metric: 250}

	connected := func() []InstanceNetwork {
		t.Helper()
		return listSingle(t, client).Networks
	}
	edit := func(request EditRequest) {
		t.Helper()
		request.Name = "vm"
		if _, err := client.Edit(t.Context(), request, nil); err != nil {
			t.Fatalf("Edit(%+v) = %v", request, err)
		}
	}

	edit(EditRequest{AttachNetworks: []string{"lab", "user-v2"}})
	got := connected()
	if len(got) != 3 || got[0] != kept || got[1].Lima != "lab" || got[2].Lima != "user-v2" {
		t.Fatalf("after connecting = %+v", got)
	}
	edit(EditRequest{DetachNetworks: []string{"lab", "user-v2"}})
	if got := connected(); len(got) != 1 || got[0] != kept {
		t.Errorf("after disconnecting = %+v", got)
	}

	// Rename takes the same expressions.
	edit(EditRequest{NewName: "vm2", AttachNetworks: []string{"lab"}})
	if got := connected(); len(got) != 2 || got[0] != kept || got[1].Lima != "lab" {
		t.Errorf("after renaming = %+v", got)
	}
}
