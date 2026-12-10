package ui

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func (f *fakeServices) listNetworks(context.Context) ([]lima.Network, error) {
	f.networkListings++
	return slices.Clone(f.networks), f.networkListErr
}

// network simulates the commands on the networks.
func (f *fakeServices) network(
	_ context.Context, request lima.NetworkRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.networkRequests = append(f.networkRequests, request)
	f.report(progress)
	switch {
	case f.networkErr != nil:
		return f.diagnostic, f.networkErr
	case f.networkKeep:
	case request.Action == lima.ActionDelete:
		f.networks = slices.DeleteFunc(f.networks, func(n lima.Network) bool { return n.Name == request.Name })
	default:
		f.networks = append(f.networks, lima.Network{Name: request.Name, Mode: lima.NetworkModeUserV2})
	}
	return f.diagnostic, nil
}

func builtInNetworks() []lima.Network {
	const mask = "255.255.255.0"
	return []lima.Network{
		{Name: "bridged", Mode: lima.NetworkModeBridged, Interface: "br0"},
		{Name: "host", Mode: lima.NetworkModeHost, Gateway: "192.168.106.1", Netmask: mask, DHCPEnd: "192.168.106.254"},
		{Name: "shared", Mode: lima.NetworkModeShared, Gateway: "192.168.105.1", Netmask: mask, DHCPEnd: "192.168.105.254"},
		{Name: "user-v2", Mode: lima.NetworkModeUserV2, Gateway: "192.168.104.1", Netmask: mask},
	}
}

// networkServices has the instances "db" (stopped), connected to "lab", and
// "web" (running), and besides the default networks the user-v2 networks "lab"
// and "spare" and the bridged "lan", created with the CLI.
func networkServices() *fakeServices {
	fake := editableServices()
	fake.instances[0].Networks = []lima.InstanceNetwork{{Lima: "lab", Interface: "lima0", MACAddress: "52:55:55:00:00:01"}}
	fake.networks = append(builtInNetworks(),
		lima.Network{Name: "lab", Mode: lima.NetworkModeUserV2, Gateway: "192.168.42.1", Netmask: "255.255.255.0"},
		lima.Network{Name: "spare", Mode: lima.NetworkModeUserV2, Gateway: "192.168.43.1", Netmask: "255.255.255.0"},
		lima.Network{Name: "lan", Mode: lima.NetworkModeBridged, Interface: "br9"},
	)
	return fake
}

func openNetworks(t *testing.T, window *Window) *networkDialog {
	t.Helper()
	test.Tap(window.bar.networks)
	if window.networking == nil || !dialogIsOpen(window) {
		t.Fatal("the Network Manager is not open")
	}
	return window.networking
}

func ranNetworks(fake *fakeServices) []string {
	var got []string
	for _, request := range fake.networkRequests {
		got = append(got, strings.TrimSpace(strings.Join([]string{
			string(request.Action), request.Name, request.Subnet,
		}, " ")))
	}
	return got
}

func TestNetworksOpensListsAndCloses(t *testing.T) {
	var held []func()
	fake := networkServices()
	window := openWindow(t, fake)
	fake.held = &held
	d := openNetworks(t, window)

	assertShows(t, window, "Networks", readingNetworks)
	if !d.newNetwork.Disabled() {
		t.Error("New network enabled while reading")
	}
	held[len(held)-1]()
	// Only user-v2 networks are shown: nothing can be done with the others.
	assertShows(t, window, "user-v2", "lab", "spare", "New network", "192.168.104.0/24", "192.168.42.0/24",
		"192.168.43.0/24", otherNetworksNote, selectNetworkMessage)
	for name := range map[string]bool{"shared": true, "host": true, "bridged": true, "lan": true} {
		if _, found := d.rows[name]; found {
			t.Errorf("%s is listed", name)
		}
	}
	assertHides(t, window, "br0", "br9")
	assertHides(t, window, readingNetworks)

	test.Tap(window.bar.networks)
	if window.networking != d {
		t.Error("a second Network Manager was opened")
	}

	d.closer.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if dialogIsOpen(window) || window.networking != nil {
		t.Error("Esc did not close")
	}
	if window.window.Canvas().Focused() != window.bar.networks {
		t.Error("the focus did not return to Networks")
	}
	if len(fake.networkRequests) != 0 {
		t.Errorf("closing ran %v", fake.networkRequests)
	}
}

func TestNetworksEmptyFailureAndRefresh(t *testing.T) {
	fake := networkServices()
	fake.networks = nil
	window := openWindow(t, fake)
	d := openNetworks(t, window)
	assertShows(t, window, noNetworks)
	d.close()

	fake.networkListErr = &lima.Error{Context: "list networks", Cause: "limactl did not answer in time"}
	d = openNetworks(t, window)
	assertShows(t, window, "limactl did not answer in time", tryAgainLabel)
	// A failed listing is not the absence of networks.
	assertHides(t, window, noNetworks)
	if !d.newNetwork.Disabled() {
		t.Error("New network offered without a listing")
	}

	fake.networkListErr = nil
	fake.networks = builtInNetworks()
	test.Tap(findButton(t, window, tryAgainLabel))
	assertShows(t, window, "user-v2")
	assertHides(t, window, "did not answer")

	before := fake.networkListings
	fake.networks = append(fake.networks, lima.Network{Name: "fresh", Mode: lima.NetworkModeUserV2})
	test.Tap(&d.refresh.Button)
	assertShows(t, window, "fresh")
	if fake.networkListings != before+1 {
		t.Errorf("listings = %d, want %d", fake.networkListings, before+1)
	}
}

func TestNetworkDetails(t *testing.T) {
	window := openWindow(t, networkServices())
	d := openNetworks(t, window)

	d.selectNetwork("user-v2")
	assertShows(t, window, "Default", "192.168.104.0/24", gatewayTitle, "192.168.104.2", "lima-<instance>.internal", networkAttachNote,
		"The default networks of Lima cannot be deleted")
	assertHides(t, window, privilegedByCLINote, "Kind", "Mode", "255.255.255.0", "Netmask", "DHCP")
	if !d.remove.Disabled() || d.configured.Text != "None" {
		t.Errorf("default network: delete = %t, configured = %q", !d.remove.Disabled(), d.configured.Text)
	}

	// Hidden networks cannot be selected.
	d.selectNetwork("shared")
	if d.selected != "user-v2" {
		t.Errorf("selected = %q", d.selected)
	}

	d.selectNetwork("lab")
	assertShows(t, window, "Custom", "Disconnect it in Edit first")
	if !d.remove.Disabled() || d.configured.Text != "db" {
		t.Errorf("connected network: delete = %t, configured = %q", !d.remove.Disabled(), d.configured.Text)
	}

	d.selectNetwork("spare")
	if d.remove.Disabled() || d.cli.Disabled() {
		t.Errorf("free network: delete = %t, cli = %t", !d.remove.Disabled(), !d.cli.Disabled())
	}
}

func TestNetworkWithAnInvalidNameOffersNothing(t *testing.T) {
	fake := networkServices()
	fake.networks = []lima.Network{{Name: "lima:bad", Mode: lima.NetworkModeUserV2}}
	window := openWindow(t, fake)
	d := openNetworks(t, window)
	d.selectNetwork("lima:bad")
	assertShows(t, window, "The network name is not valid")
	if !d.remove.Disabled() || !d.cli.Disabled() {
		t.Error("an invalid name offers an action")
	}
}

func TestNetworkDeletionIsBlockedByUnknownConfiguration(t *testing.T) {
	fake := networkServices()
	fake.instances[1].NetworksKnown = false
	window := openWindow(t, fake)
	d := openNetworks(t, window)
	d.selectNetwork("spare")
	assertShows(t, window, "The networks of web are unknown")
	if !d.remove.Disabled() {
		t.Error("Delete offered without knowing who uses the network")
	}
}

func TestCreatingANetwork(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	d := openNetworks(t, window)

	test.Tap(&d.newNetwork.Button)
	assertShows(t, window, "New user-v2 network", "Name", "Subnet (CIDR)", gatewayByLimaTitle, noNetworkCommand,
		"lima-<instance>.internal", privilegedByCLINote)
	assertHides(t, window, "Host interface", "Mode")
	if !d.createConfirm.Disabled() || !d.create.gateway.Disabled() {
		t.Error("Create enabled on an empty form, or the gateway can be typed")
	}

	d.createSubnet.SetText("192.168.50.0/24")
	for typed, want := range map[string]string{
		"lab":      "A network named lab already exists.",
		"user-v2":  "A network named user-v2 already exists.",
		"-bad":     "Use letters and numbers",
		"lima:bad": "Use letters and numbers",
	} {
		d.createName.SetText(typed)
		assertShows(t, window, want)
		if !d.createConfirm.Disabled() {
			t.Errorf("Create enabled for %q", typed)
		}
		d.submitCreate()
	}
	d.createName.SetText("net1")
	for subnet, want := range map[string]string{
		"192.168.50.1/24": "Use the network address of the subnet: 192.168.50.0/24.",
		"192.168.50.0":    "Subnet must be",
		"192.168.42.0/24": "overlaps the network lab",
		"192.168.5.0/24":  "overlaps 192.168.5.0/24",
		"":                "",
	} {
		d.createSubnet.SetText(subnet)
		assertShows(t, window, want)
		if !d.createConfirm.Disabled() || d.create.gateway.Text != "" {
			t.Errorf("Create enabled or gateway %q for subnet %q", d.create.gateway.Text, subnet)
		}
	}
	// The command takes the subnet; Lima routes through its second address.
	d.createSubnet.SetText("192.168.50.0/24")
	assertShows(t, window, "limactl network create net1 --gateway 192.168.50.0/24")
	if d.create.gateway.Text != "192.168.50.2" {
		t.Errorf("gateway = %q", d.create.gateway.Text)
	}
	d.createName.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	d.createSubnet.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !dialogIsOpen(window) || len(fake.networkRequests) != 0 {
		t.Fatal("Enter created the network")
	}

	test.Tap(&d.createConfirm.Button)

	if dialogIsOpen(window) || window.networking != nil {
		t.Error("the Network Manager stayed open after Create")
	}
	if got := ranNetworks(fake); !slices.Equal(got, []string{"Create net1 192.168.50.0/24"}) {
		t.Fatalf("ran = %v", got)
	}
	openActivity(window)
	assertShows(t, window, "Network", "net1", "Create", "Created")
}

func TestCreatingANetworkCancelReturnsToTheDetails(t *testing.T) {
	window := openWindow(t, networkServices())
	d := openNetworks(t, window)
	d.selectNetwork("lab")
	test.Tap(&d.newNetwork.Button)
	d.createName.SetText("x")
	test.Tap(&d.createCancel.Button)
	assertShows(t, window, "192.168.42.0/24")
	assertHides(t, window, "Subnet (CIDR)")
}

func TestDeletingANetworkNeedsItsName(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	d := openNetworks(t, window)
	d.selectNetwork("spare")

	test.Tap(&d.remove.Button)
	c := window.networkConfirm
	if c == nil {
		t.Fatal("no confirmation")
	}
	assertShows(t, window, "Delete network spare?", forceNote, "limactl network delete --force spare")
	if !c.confirm.Disabled() || window.window.Canvas().Focused() != c.entry {
		t.Error("the confirmation should start disabled with the name field focused")
	}
	for _, typed := range []string{"Spare", "spare ", "spar"} {
		c.entry.SetText(typed)
		if !c.confirm.Disabled() {
			t.Errorf("Delete enabled for %q", typed)
		}
	}
	c.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(fake.networkRequests) != 0 {
		t.Fatal("Enter deleted the network")
	}

	c.cancel.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if window.networkConfirm != nil || window.networking != d || len(fake.networkRequests) != 0 {
		t.Fatal("cancel changed something")
	}
	if window.window.Canvas().Focused() != d.remove {
		t.Error("cancelling Delete did not return focus to the network's Delete button")
	}

	test.Tap(&d.remove.Button)
	c = window.networkConfirm
	c.entry.SetText("spare")
	test.Tap(&c.confirm.Button)

	if dialogIsOpen(window) || window.networking != nil || !slices.Equal(ranNetworks(fake), []string{"Delete spare"}) {
		t.Errorf("open = %t, ran = %v", dialogIsOpen(window), ranNetworks(fake))
	}
	openActivity(window)
	assertShows(t, window, "Network", "spare", "Deleted")
}

// A listing newer than the screen proves that what was offered is no longer true.
func TestNetworkDeletionIsDiscardedWhenTheStateChanged(t *testing.T) {
	fake := networkServices()
	window := openWindow(t, fake)
	d := openNetworks(t, window)
	d.selectNetwork("spare")
	test.Tap(&d.remove.Button)
	c := window.networkConfirm
	c.entry.SetText("spare")
	fake.instances[1].Networks = []lima.InstanceNetwork{{Lima: "spare"}}

	test.Tap(&c.confirm.Button)

	if len(fake.networkRequests) != 0 {
		t.Fatalf("ran %v on a connected network", ranNetworks(fake))
	}
	operation, ok := window.tracker.LastFailure()
	if !ok || operation.State != inventory.StateDiscarded || !strings.Contains(operation.Result.Message, "connected to web") {
		t.Errorf("operation = %+v, %t", operation, ok)
	}
}

func TestNetworkCommandsAreListed(t *testing.T) {
	window := openWindow(t, networkServices())
	d := openNetworks(t, window)
	d.selectNetwork("spare")
	test.Tap(&d.cli.Button)
	assertShows(t, window, "CLI commands for network spare", "limactl network list",
		"limactl network delete --force spare")
	pressKey(window, fyne.KeyEscape)
	if window.window.Canvas().Focused() != d.cli {
		t.Error("closing CLI commands did not return focus to the network's CLI button")
	}

	d.selectNetwork("user-v2")
	test.Tap(&d.cli.Button)
	assertShows(t, window, "limactl network list")
	assertHides(t, window, "delete --force")
}

func TestNetworksDialogClosesWhenTheEnvironmentChanges(t *testing.T) {
	window := openWindow(t, networkServices())
	openNetworks(t, window)
	window.discover()
	if window.networking != nil || dialogIsOpen(window) {
		t.Error("the Network Manager stayed open")
	}
}

func TestNetworksIsNotOfferedWithoutLima(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.list = nil
	test.Tap(window.bar.networks)
	if window.networking != nil {
		t.Error("opened without Lima")
	}
}

func TestNetworkOperationsAreLogged(t *testing.T) {
	var out strings.Builder
	fake := networkServices()
	fake.logger = slog.New(slog.NewTextHandler(&out, nil))
	window := openWindow(t, fake)
	d := openNetworks(t, window)
	test.Tap(&d.newNetwork.Button)
	d.createName.SetText("logged")
	d.createSubnet.SetText("192.168.50.0/24")
	test.Tap(&d.createConfirm.Button)
	if log := out.String(); !strings.Contains(log, "type=network") || !strings.Contains(log, "network=logged") ||
		!strings.Contains(log, "action=Create") {
		t.Errorf("log = %s", log)
	}
}

func TestNetworkDialogsFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			window := openWindow(t, networkServices())
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			d := openNetworks(t, window)
			d.selectNetwork("lab")
			driver := fyne.CurrentApp().Driver()
			inside := func(name string, buttons ...*keyButton) {
				for _, button := range buttons {
					pos := driver.AbsolutePositionForObject(&button.Button)
					end := pos.Add(button.Size())
					if pos.X < 0 || pos.Y < 0 || end.X > size.Width || end.Y > size.Height {
						t.Errorf("%s %v: %s %q from %v to %v", choice, size, name, button.Text, pos, end)
					}
				}
			}
			inside("details", d.remove, d.cli, d.newNetwork, d.closer)
			test.Tap(&d.newNetwork.Button)
			inside("form", d.createCancel, d.createConfirm, d.closer)
			d.close()
		}
	}
}

// Hidden networks still count: a new network cannot take their name or subnet.
func TestCreatingANetworkChecksTheHiddenOnes(t *testing.T) {
	window := openWindow(t, networkServices())
	d := openNetworks(t, window)
	test.Tap(&d.newNetwork.Button)
	d.createName.SetText("lan")
	d.createSubnet.SetText("192.168.105.0/24")
	assertShows(t, window, "A network named lan already exists.", "overlaps the network shared")
}

func TestNoUserV2NetworkIsListed(t *testing.T) {
	fake := networkServices()
	fake.networks = []lima.Network{{Name: "lan", Mode: lima.NetworkModeBridged, Interface: "br9"}}
	window := openWindow(t, fake)
	openNetworks(t, window)
	assertShows(t, window, noNetworks, otherNetworksNote)
}

// The note about the hidden networks comes after the list, never over it.
func TestOtherNetworksNoteIsBelowTheList(t *testing.T) {
	window := openWindow(t, networkServices())
	d := openNetworks(t, window)
	driver := fyne.CurrentApp().Driver()
	listEnd := driver.AbsolutePositionForObject(d.listBox).Y + d.listBox.Size().Height
	if !d.others.Visible() || driver.AbsolutePositionForObject(d.others).Y < listEnd {
		t.Errorf("note at %v, list ends at %v", driver.AbsolutePositionForObject(d.others), listEnd)
	}
}
