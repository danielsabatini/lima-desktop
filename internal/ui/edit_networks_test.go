package ui

import (
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

// networkCheck finds the check box of a network in the Edit dialog.
func networkCheck(t *testing.T, d *editDialog, name string) *keyCheck {
	t.Helper()
	index := slices.Index(d.networkNames, name)
	if index < 0 {
		t.Fatalf("no check box for the network %q", name)
	}
	return d.networkChecks[index]
}

func TestEditListsTheNetworksOfLima(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)

	assertShows(t, window, "Networks", limaConnectionLabel, networkEditNote)
	// lab is the user-v2 network of eth0. Only user-v2 networks are offered:
	// the others need root.
	if d.primary.Selected != "lab (192.168.42.0/24)" ||
		!slices.Equal(d.primary.Options, []string{
			defaultUserModeNetwork, "user-v2 (192.168.104.0/24)", "lab (192.168.42.0/24)", "spare (192.168.43.0/24)",
		}) {
		t.Errorf("primary = %q of %v", d.primary.Selected, d.primary.Options)
	}
	assertHides(t, window, additionalNetworksLabel, "bridged (", "shared (")
	if len(d.networkChecks) != 0 || !d.confirm.Disabled() {
		t.Errorf("checks = %d, save = %t", len(d.networkChecks), !d.confirm.Disabled())
	}
}

func TestEditShowsTheDefaultUserModeNetwork(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = nil
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)
	if d.primary.Selected != defaultUserModeNetwork || !d.confirm.Disabled() {
		t.Errorf("primary = %q, save = %t", d.primary.Selected, !d.confirm.Disabled())
	}
}

// A bridge connected with the CLI keeps the instance from starting while the
// computer is not prepared: it is offered to be disconnected.
func TestEditDisconnectsANetworkConnectedWithTheCLI(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = []lima.InstanceNetwork{{Lima: "bridged"}}
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)

	assertShows(t, window, additionalNetworksLabel, "bridged (bridged)")
	if d.primary.Selected != defaultUserModeNetwork {
		t.Errorf("primary = %q", d.primary.Selected)
	}
	networkCheck(t, d, "bridged").SetChecked(false)
	d.sections.Select(3)
	assertShows(t, window, `--set 'del(.networks[] | select(.lima == "bridged"))'`)
	d.submit()

	if len(fake.edited) != 1 {
		t.Fatalf("edited = %v", fake.edited)
	}
	request := fake.edited[0]
	if request.AttachNetworks != nil || !slices.Equal(request.DetachNetworks, []string{"bridged"}) {
		t.Errorf("request = %+v", request)
	}
	openActivity(window)
	assertShows(t, window, "Edited")
}

func TestEditSwitchesEth0ToAUserV2Network(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = nil
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)
	d.primary.SetSelected("user-v2 (192.168.104.0/24)")
	d.sections.Select(3)
	assertShows(t, window, `--set '.networks = (.networks // []) + [{"lima": "user-v2"}]'`)
	d.submit()
	if len(fake.edited) != 1 || !slices.Equal(fake.edited[0].AttachNetworks, []string{"user-v2"}) {
		t.Errorf("edited = %+v", fake.edited)
	}
}

func TestEditChangesTheUserV2NetworkOfEth0(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)
	d.primary.SetSelected("user-v2 (192.168.104.0/24)")
	request, _, _, _, valid, _ := d.request()
	if !valid || !slices.Equal(request.AttachNetworks, []string{"user-v2"}) ||
		!slices.Equal(request.DetachNetworks, []string{"lab"}) {
		t.Errorf("request = %+v, valid = %t", request, valid)
	}
}

// A second user-v2 network set outside the application would become eth0 in
// place of the chosen one.
func TestEditRefusesAConnectionThatLimaWouldNotUse(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = []lima.InstanceNetwork{{Lima: "user-v2"}, {Lima: "lab"}}
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)
	if d.primary.Selected != "user-v2 (192.168.104.0/24)" {
		t.Fatalf("primary = %q", d.primary.Selected)
	}
	extra := networkCheck(t, d, "lab")
	if !extra.Checked || extra.Disabled() || !strings.Contains(extra.Text, "another user-v2") {
		t.Errorf("extra = %q checked = %t", extra.Text, extra.Checked)
	}

	d.primary.SetSelected(defaultUserModeNetwork)
	assertShows(t, window, "Disconnect the other user-v2 networks")
	if !d.confirm.Disabled() {
		t.Error("Save enabled with a connection Lima would not use")
	}
	extra.SetChecked(false)
	assertHides(t, window, "Disconnect the other user-v2 networks")
	request, _, _, _, valid, _ := d.request()
	if !valid || !slices.Equal(request.DetachNetworks, []string{"user-v2", "lab"}) {
		t.Errorf("request = %+v, valid = %t", request, valid)
	}
}

func TestEditIsDiscardedWhenTheNetworkIsGone(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = nil
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)
	d.primary.SetSelected("lab (192.168.42.0/24)")
	fake.networks = builtInNetworks()

	d.submit()

	if len(fake.edited) != 0 {
		t.Fatalf("edited = %v", fake.edited)
	}
	operation, ok := window.tracker.LastFailure()
	if !ok || !strings.Contains(operation.Result.Message, "lab no longer exists") {
		t.Errorf("operation = %+v, %t", operation, ok)
	}
}

func TestEditShowsMissingAndInvalidNetworks(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = []lima.InstanceNetwork{{Lima: "lab"}, {Lima: "gone"}, {Lima: "lima:bad"}, {VZNAT: true}}
	fake.networks = append(fake.networks, lima.Network{Name: "lima:bad", Mode: lima.NetworkModeShared},
		lima.Network{Name: "lima:v2", Mode: lima.NetworkModeUserV2})
	window := openWindow(t, fake)
	d := openEdit(t, window, "db")
	d.sections.Select(2)

	assertShows(t, window, "gone (missing)")
	if check := networkCheck(t, d, "gone"); !check.Checked || check.Disabled() {
		t.Error("a missing network cannot be disconnected")
	}
	if !networkCheck(t, d, "lima:bad").Disabled() {
		t.Error("an invalid name can be changed")
	}
	if slices.ContainsFunc(d.primary.Options, func(option string) bool { return strings.HasPrefix(option, "lima:v2") }) {
		t.Error("an invalid name can be chosen for eth0")
	}
	networkCheck(t, d, "gone").SetChecked(false)
	request, _, _, _, valid, _ := d.request()
	if !valid || !slices.Equal(request.DetachNetworks, []string{"gone"}) || request.AttachNetworks != nil {
		t.Errorf("request = %+v, valid = %t", request, valid)
	}
}

func TestEditKeepsTheNetworksItCannotRead(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*fakeServices)
		want   string
	}{
		"listing fails": {
			func(f *fakeServices) { f.networkListErr = &lima.Error{Context: "list networks", Cause: "boom"} },
			networkReadFailure,
		},
		"unknown configuration": {
			func(f *fakeServices) { f.instances[0].NetworksKnown = false }, unknownNetworksNote,
		},
	} {
		fake := networkServices()
		test.change(fake)
		window := openWindow(t, fake)
		d := openEdit(t, window, "db")
		d.sections.Select(2)
		assertShows(t, window, test.want)
		if len(d.networkChecks) != 0 || d.primary != nil {
			t.Errorf("%s: check boxes offered", name)
		}
		d.cpus.SetText("3")
		request, _, _, _, valid, _ := d.request()
		if !valid || request.AttachNetworks != nil || request.DetachNetworks != nil {
			t.Errorf("%s: request = %+v", name, request)
		}
	}
}
