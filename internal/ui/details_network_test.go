package ui

import (
	"errors"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func openNetworkTab(window *Window) {
	test.Tap(&window.details.tabs.button(tabNetwork).Button)
}

func TestNetworkTabShowsTheNetworksOfTheInstance(t *testing.T) {
	fake := networkServices()
	fake.instances[0].Networks = append(fake.instances[0].Networks,
		lima.InstanceNetwork{Lima: "lan", Interface: "lima1", MACAddress: "52:55:55:00:00:02", Metric: 100})
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	assertShows(t, window, "Overview", "Storage", "Network (2)")

	openNetworkTab(window)
	// lab is user-v2: it is eth0, routed through the second address of its
	// subnet. The bridge has a lower metric and carries the default route.
	assertShows(t, window, nicTitle, networkNameTitle, networkAddressTitle, ipAddressTitle, gatewayFieldTitle,
		routeFieldTitle, "eth0", "lab", "192.168.42.0/24", addressWhileStopped, "192.168.42.2",
		"lima1", "lima:lan", defaultRouteText,
		"Host SSH access", "Not running", "Guest hostname", "lima-db")
	assertHides(t, window, "Guest OS", "52:55:55", "metric")

	// The tab stays, with the data of the new instance, which is running.
	selectInstance(t, window, "web")
	if window.details.tabs.selected != tabNetwork {
		t.Fatal("the tab changed with the selection")
	}
	assertShows(t, window, "eth0", defaultUserModeName, defaultUserModeSubnet, "Network (1)", "127.0.0.1:44585")
	assertHides(t, window, "192.168.42.0/24")
}

// The address comes from the guest, asked once while the instance runs.
func TestNetworkTabShowsTheAddressOfTheGuest(t *testing.T) {
	fake := networkServices()
	fake.instances[1].Networks = []lima.InstanceNetwork{{Lima: "lab"}}
	fake.addresses = map[string][]lima.GuestAddress{
		"web": {{Interface: "eth0", Address: netip.MustParsePrefix("192.168.42.1/24")}},
	}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openNetworkTab(window)

	assertShows(t, window, nicTitle, networkNameTitle, networkAddressTitle, ipAddressTitle, gatewayFieldTitle,
		"eth0", "lab", "192.168.42.0/24", "192.168.42.1", "192.168.42.2")
	// With eth0 alone, the route says nothing.
	assertHides(t, window, defaultRouteText)
	asked := fake.addressQuestions
	window.render()
	window.refreshSelection()
	if fake.addressQuestions != asked {
		t.Errorf("the guest was asked again: %d", fake.addressQuestions-asked)
	}
	// Refresh asks again.
	window.refresh()
	if fake.addressQuestions != asked+1 {
		t.Errorf("Refresh did not ask again: %d", fake.addressQuestions-asked)
	}
}

func TestNetworkTabWithoutTheAddressOfTheGuest(t *testing.T) {
	fake := networkServices()
	fake.addressesErr = errors.New("no ssh")
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openNetworkTab(window)
	assertShows(t, window, "eth0", defaultUserModeName, defaultUserModeSubnet, notAvailable, "192.168.5.2")
}

func TestNetworkTabNamesTheOtherKinds(t *testing.T) {
	instance := lima.Instance{NetworksKnown: true, State: lima.StateStopped, Networks: []lima.InstanceNetwork{
		{VZNAT: true, Interface: "lima0"}, {Socket: "~/s.sock"}, {VNL: "vde:///x"},
		{Lima: "shared", Interface: "lima3", Metric: 300},
	}}
	facts := networkFacts{
		modes: map[string]lima.NetworkMode{"shared": lima.NetworkModeShared},
		networks: map[string]lima.Network{
			"shared": {Name: "shared", Mode: lima.NetworkModeShared, Gateway: "192.168.105.1", Netmask: "255.255.255.0"},
		},
	}
	entries, status := networkEntries(instance, facts)
	if status != "" {
		t.Fatalf("status = %q", status)
	}
	want := []networkEntry{
		{nic: "eth0", name: defaultUserModeName, subnet: defaultUserModeSubnet, ip: addressWhileStopped, gateway: "192.168.5.2"},
		{nic: "lima0", name: "vzNAT", ip: addressWhileStopped, route: defaultRouteText},
		{nic: "lima1", name: "socket ~/s.sock", ip: addressWhileStopped},
		{nic: "lima2", name: "vnl vde:///x", ip: addressWhileStopped},
		{nic: "lima3", name: "shared", subnet: "192.168.105.0/24", ip: addressWhileStopped},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries = %+v, want %+v", entries, want)
	}
	// Without the mode, what eth0 is cannot be told.
	unknown := lima.Instance{NetworksKnown: true, Networks: []lima.InstanceNetwork{{Lima: "custom"}}}
	if _, status := networkEntries(unknown, networkFacts{}); status != eth0Unknown {
		t.Errorf("unknown mode = %q", status)
	}
	if _, status := networkEntries(lima.Instance{}, networkFacts{}); status != notAvailable {
		t.Errorf("unknown configuration = %q", status)
	}
}

// The networks of Lima are read once for each selection, for their modes and
// subnets; the automatic updates never read them again.
func TestNetworkNotesFollowTheSelection(t *testing.T) {
	fake := networkServices()
	fake.instances[1].Networks = []lima.InstanceNetwork{{Lima: "shared"}}
	window := openWindow(t, fake)
	before := fake.networkListings

	selectInstance(t, window, "web")
	assertShows(t, window, "The network shared needs root privileges", "disconnect it in Edit")
	if got := fake.networkListings - before; got != 1 {
		t.Errorf("listings = %d, want 1", got)
	}

	selectInstance(t, window, "db")
	assertShows(t, window, "lima-db.internal")
	assertHides(t, window, "needs root privileges")
	window.render()
	window.showSelection(&window.listing.instances[0])
	if got := fake.networkListings - before; got != 2 {
		t.Errorf("listings = %d, want 2", got)
	}
}

func TestNetworkNotesOnOldLinuxAndAfterAFailedReading(t *testing.T) {
	instance := lima.Instance{Name: "db", Networks: []lima.InstanceNetwork{{Lima: "shared"}, {Lima: "lab"}}}
	notes := strings.Join(networkNotes(instance, knownModes(instance, nil), "linux", "v2.0.0"), "\n")
	if !strings.Contains(notes, "Lima 2.3.0 or later") || strings.Contains(notes, "internal") {
		t.Errorf("notes = %q", notes)
	}

	fake := networkServices()
	fake.networkListErr = &lima.Error{Context: "list networks", Cause: "boom"}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")
	assertHides(t, window, "lima-db.internal")
	window.showSelection(&window.listing.instances[0])
	if got := fake.networkListings; got != 1 {
		t.Errorf("a failed reading was repeated: %d", got)
	}
	// The manual refresh reads again.
	fake.networkListErr = nil
	window.refresh()
	assertShows(t, window, "lima-db.internal")
}

func TestNetworkTabFitsWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight)} {
			fake := networkServices()
			for range 30 {
				fake.instances[0].Networks = append(fake.instances[0].Networks,
					lima.InstanceNetwork{Lima: "a-network-with-a-rather-long-name", Interface: "lima1"})
			}
			window := openWindow(t, fake)
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			selectInstance(t, window, "db")
			window.details.relayout()
			before := window.details.others.MinSize().Height
			openNetworkTab(window)
			assertDetailsFit(t, window, string(choice)+" network")
			if after := window.details.others.MinSize().Height; after != before {
				t.Errorf("%s %v: height changed from %v to %v", choice, size, before, after)
			}
		}
	}
}

func TestTabCountsIncludeTheRootDiskAndEth0(t *testing.T) {
	modes := map[string]lima.NetworkMode{"user-v2": lima.NetworkModeUserV2, "bridged": lima.NetworkModeBridged}
	for name, test := range map[string]struct {
		instance lima.Instance
		want     int
	}{
		"no networks":     {lima.Instance{NetworksKnown: true}, 1},
		"user-v2 is eth0": {lima.Instance{NetworksKnown: true, Networks: []lima.InstanceNetwork{{Lima: "user-v2"}}}, 1},
		"bridge added": {lima.Instance{NetworksKnown: true, Networks: []lima.InstanceNetwork{
			{Lima: "user-v2"}, {Lima: "bridged"}, {VZNAT: true},
		}}, 3},
		"mode not read": {lima.Instance{NetworksKnown: true, Networks: []lima.InstanceNetwork{{Lima: "custom"}}}, 0},
		"not reported":  {lima.Instance{}, 0},
	} {
		if got := networkCount(test.instance, modes); got != test.want {
			t.Errorf("%s: networkCount() = %d, want %d", name, got, test.want)
		}
	}
	disks := lima.Instance{AdditionalDisksKnown: true, AdditionalDisks: []lima.AdditionalDisk{{Name: "a"}}}
	if got := storageCount(disks); got != 2 {
		t.Errorf("storageCount() = %d", got)
	}
	if got := storageCount(lima.Instance{AdditionalDisksKnown: true}); got != 1 {
		t.Errorf("root disk only = %d", got)
	}
	if got := storageCount(lima.Instance{}); got != 0 {
		t.Errorf("unknown disks = %d", got)
	}
}

// Lima gives a second user-v2 network the same device twice, and QEMU refuses
// to start (018 research R12).
func TestNetworkNotesWarnAboutASecondUserV2Network(t *testing.T) {
	instance := lima.Instance{Name: "px", Networks: []lima.InstanceNetwork{{Lima: "user-v2"}, {Lima: "priv"}}}
	modes := map[string]lima.NetworkMode{"user-v2": lima.NetworkModeUserV2, "priv": lima.NetworkModeUserV2}
	notes := strings.Join(networkNotes(instance, modes, "linux", "v2.3.0"), "\n")
	if !strings.Contains(notes, "more than one user-v2 network (user-v2, priv)") {
		t.Errorf("notes = %q", notes)
	}
	one := lima.Instance{Name: "px", Networks: []lima.InstanceNetwork{{Lima: "priv"}}}
	if notes := strings.Join(networkNotes(one, modes, "linux", "v2.3.0"), "\n"); strings.Contains(notes, "more than one") {
		t.Errorf("one network = %q", notes)
	}
}

func TestConnectedNetworkText(t *testing.T) {
	modes := map[string]lima.NetworkMode{"lab": lima.NetworkModeUserV2, "bridged": lima.NetworkModeBridged}
	instance := func(networks ...lima.InstanceNetwork) lima.Instance {
		return lima.Instance{NetworksKnown: true, Networks: networks}
	}
	for name, test := range map[string]struct {
		instance lima.Instance
		want     string
	}{
		"default only":  {instance(), "Default"},
		"user-v2":       {instance(lima.InstanceNetwork{Lima: "lab"}), "lab"},
		"default and 1": {instance(lima.InstanceNetwork{Lima: "bridged"}), "Default +1"},
		"user-v2 and 2": {instance(
			lima.InstanceNetwork{Lima: "lab"}, lima.InstanceNetwork{Lima: "bridged"}, lima.InstanceNetwork{VZNAT: true},
		), "lab +2"},
		"mode not read": {instance(lima.InstanceNetwork{Lima: "custom"}), notAvailable},
		"not reported":  {lima.Instance{}, notAvailable},
	} {
		if got := connectedNetworkText(test.instance, modes); got != test.want {
			t.Errorf("%s: connectedNetworkText() = %q, want %q", name, got, test.want)
		}
	}
}
