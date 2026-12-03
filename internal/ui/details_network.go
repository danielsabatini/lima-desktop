package ui

import (
	"net/netip"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	eth0Unknown            = "eth0 · Reading the networks…"
	networksTitle          = "Networks"
	nicTitle               = "NIC"
	networkNameTitle       = "Network name"
	networkAddressTitle    = "Network address"
	ipAddressTitle         = "IP address"
	gatewayFieldTitle      = "Gateway"
	routeFieldTitle        = "Route"
	hostSSHTitle           = "Host SSH access"
	guestHostnameTitle     = "Guest hostname"
	defaultUserModeName    = "Default user-mode"
	defaultUserModeSubnet  = "192.168.5.0/24"
	defaultUserModeNetwork = "Default user-mode (192.168.5.0/24)"
	addressWhileStopped    = "Not running"
	addressReading         = "Reading…"
	defaultRouteText       = "Default route"
	// eth0Metric is the route metric that Lima gives eth0; the other networks
	// have 100 unless configured (research R10).
	eth0Metric    = 200
	defaultMetric = 100
)

// defaultUserModeGateway is the gateway of the default user-mode network: the
// second address of 192.168.5.0/24, as for user-v2 (research R13).
var defaultUserModeGateway = netip.MustParseAddr("192.168.5.2")

// networkEntry holds the fields shown for one network interface of an instance.
type networkEntry struct {
	nic     string
	name    string
	subnet  string
	ip      string
	gateway string
	route   string
}

// networkBlock holds the widgets of one interface in three columns, read left
// to right like the Overview tab. Automatic updates reuse it so text
// selections stay.
type networkBlock struct {
	nic, name, subnet, ip, gateway, route *widget.Label
	subnetBox, gatewayBox, routeBox       fyne.CanvasObject
	content                               *fyne.Container
}

func newNetworkBlock(withSeparator bool) *networkBlock {
	value := func() *widget.Label {
		label := widget.NewLabel("")
		label.Selectable = true
		label.SizeName = sizeDetailText
		label.TextStyle = fyne.TextStyle{Bold: true}
		label.Wrapping = fyne.TextWrapWord
		return label
	}
	b := &networkBlock{
		nic: value(), name: value(), subnet: value(), ip: value(), gateway: value(), route: value(),
	}
	b.subnetBox = tightBox(captionLabel(networkAddressTitle), b.subnet)
	b.gatewayBox = tightBox(captionLabel(gatewayFieldTitle), b.gateway)
	b.routeBox = tightBox(captionLabel(routeFieldTitle), b.route)
	rows := compactBox(
		container.NewGridWithColumns(3,
			tightBox(captionLabel(nicTitle), b.nic),
			tightBox(captionLabel(networkNameTitle), b.name),
			b.subnetBox),
		container.NewGridWithColumns(3,
			tightBox(captionLabel(ipAddressTitle), b.ip),
			b.gatewayBox,
			b.routeBox),
	)
	if withSeparator {
		b.content = container.NewVBox(widget.NewSeparator(), rows)
	} else {
		b.content = container.NewVBox(rows)
	}
	return b
}

func (b *networkBlock) show(entry networkEntry) {
	setText(b.nic, entry.nic)
	setText(b.name, entry.name)
	setText(b.subnet, entry.subnet)
	setVisible(b.subnetBox, entry.subnet != "")
	setText(b.ip, entry.ip)
	setText(b.gateway, entry.gateway)
	setVisible(b.gatewayBox, entry.gateway != "")
	setText(b.route, entry.route)
	setVisible(b.routeBox, entry.route != "")
	b.content.Show()
}

// networkView is the Network tab: the networks of the configuration of the
// instance and how it is reached.
type networkView struct {
	statusBox     fyne.CanvasObject
	status        *widget.Label
	blocksBox     *fyne.Container
	blocks        []*networkBlock
	ssh, hostname *widget.Label
	content       *container.Scroll
	// instance is the one shown, to return to the top when it changes.
	instance string
}

func newNetworkView() *networkView {
	value := func() *widget.Label {
		label := widget.NewLabel("")
		label.Selectable = true
		label.SizeName = sizeDetailText
		label.TextStyle = fyne.TextStyle{Bold: true}
		label.Wrapping = fyne.TextWrapBreak
		return label
	}
	status := value()
	status.Wrapping = fyne.TextWrapWord
	view := &networkView{
		status:    status,
		statusBox: tightBox(captionLabel(networksTitle), status),
		blocksBox: container.NewVBox(),
		ssh:       value(),
		hostname:  value(),
	}
	access := container.NewGridWithColumns(3,
		tightBox(captionLabel(hostSSHTitle), view.ssh),
		tightBox(captionLabel(guestHostnameTitle), view.hostname),
		layout.NewSpacer(),
	)
	view.content = container.NewVScroll(compactBox(view.statusBox, view.blocksBox, access))
	return view
}

func (v *networkView) show(instance lima.Instance, facts networkFacts) {
	entries, status := networkEntries(instance, facts)
	setText(v.status, status)
	setVisible(v.statusBox, status != "")
	v.showEntries(entries)
	setText(v.ssh, formatSSHAccess(instance))
	setText(v.hostname, orNotAvailable(instance.Access.Hostname))
	if v.instance != instance.Name {
		v.instance = instance.Name
		v.content.ScrollToTop()
	}
	v.content.Refresh()
}

func (v *networkView) showEntries(entries []networkEntry) {
	changed := false
	for len(v.blocks) < len(entries) {
		block := newNetworkBlock(len(v.blocks) > 0)
		v.blocks = append(v.blocks, block)
		v.blocksBox.Add(block.content)
		changed = true
	}
	for i, block := range v.blocks {
		if i < len(entries) {
			block.show(entries[i])
		} else {
			block.content.Hide()
		}
	}
	setVisible(v.blocksBox, len(entries) > 0)
	if changed {
		v.blocksBox.Refresh()
	}
}

// wrappedCaption is a small explanation that wraps.
func wrappedCaption(text string) *widget.Label {
	label := captionLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

// networkCount is the number of interfaces of the instance: eth0, always there,
// and each other network. A user-v2 network that is eth0 is counted once. It is
// zero, and no number is shown, while that cannot be told.
func networkCount(instance lima.Instance, modes map[string]lima.NetworkMode) int {
	if !instance.NetworksKnown {
		return 0
	}
	primary, known := inventory.PrimaryNetwork(instance, modes)
	if !known {
		return 0
	}
	count := 1 + len(instance.Networks)
	if primary != "" {
		count--
	}
	return count
}

// networkKindText names a network of the configuration.
func networkKindText(network lima.InstanceNetwork) string {
	switch {
	case network.Lima != "":
		return "lima:" + network.Lima
	case network.VZNAT:
		return "vzNAT"
	case network.Socket != "":
		return "socket " + network.Socket
	default:
		return "vnl " + network.VNL
	}
}

// networkEntries returns one entry for each interface of the instance: eth0
// first, the connection of Lima, then the other networks. Each has its network
// name and subnet, its IPv4 address as the guest reports it, its gateway when
// Lima sets it, and which one carries the default route: the lowest metric.
// Lima gives eth0 its own MAC address, whatever the configuration of a user-v2
// network says, so none is shown. What Lima did not report is not the same as
// none.
func networkEntries(instance lima.Instance, facts networkFacts) ([]networkEntry, string) {
	if !instance.NetworksKnown {
		return nil, notAvailable
	}
	primary, known := inventory.PrimaryNetwork(instance, facts.modes)
	if !known {
		return nil, eth0Unknown
	}
	route := routeInterface(instance, primary)
	name, subnet := eth0Network(primary, facts)
	entries := []networkEntry{{
		nic:     "eth0",
		name:    name,
		subnet:  subnet,
		ip:      interfaceIP(instance, facts, "eth0"),
		gateway: eth0Gateway(primary, facts),
		route:   routeLabel("eth0", route),
	}}
	skipped := false
	for i, network := range instance.Networks {
		if network.Lima == primary && primary != "" && !skipped {
			skipped = true
			continue
		}
		iface := otherInterface(network, i)
		netName, netSubnet := networkKindText(network), ""
		if network.Lima != "" {
			if s := facts.networks[network.Lima].Subnet(); s != "" {
				netName, netSubnet = network.Lima, s
			}
		}
		entries = append(entries, networkEntry{
			nic:    iface,
			name:   netName,
			subnet: netSubnet,
			ip:     interfaceIP(instance, facts, iface),
			route:  routeLabel(iface, route),
		})
	}
	return entries, ""
}

func routeLabel(iface, route string) string {
	if iface == route {
		return defaultRouteText
	}
	return ""
}

// eth0Network names the network of eth0 and its subnet.
func eth0Network(primary string, facts networkFacts) (name, subnet string) {
	if primary == "" {
		return defaultUserModeName, defaultUserModeSubnet
	}
	return primary, facts.networks[primary].Subnet()
}

// eth0Gateway is the gateway of eth0: Lima takes the second address of the
// subnet. It is "" while the subnet of a user-v2 network is not known.
func eth0Gateway(primary string, facts networkFacts) string {
	if primary == "" {
		return defaultUserModeGateway.String()
	}
	if subnet, err := lima.ParseSubnetCIDR(facts.networks[primary].Subnet()); err == nil {
		return lima.UserV2Gateway(subnet).String()
	}
	return ""
}

// otherInterface is the name of the interface of a network other than eth0 in
// the guest: the configured one, or the one Lima gives by position.
func otherInterface(network lima.InstanceNetwork, index int) string {
	if network.Interface != "" {
		return network.Interface
	}
	return "lima" + strconv.Itoa(index)
}

// routeInterface is the interface with the lowest metric, which carries the
// default route, or "" with eth0 alone, where it says nothing.
func routeInterface(instance lima.Instance, primary string) string {
	others := len(instance.Networks)
	if primary != "" {
		others--
	}
	if others == 0 {
		return ""
	}
	route, lowest := "eth0", eth0Metric
	skipped := false
	for i, network := range instance.Networks {
		if network.Lima == primary && primary != "" && !skipped {
			skipped = true
			continue
		}
		metric := network.Metric
		if metric == 0 {
			metric = defaultMetric
		}
		if metric < lowest {
			route, lowest = otherInterface(network, i), metric
		}
	}
	return route
}

// interfaceIP returns the IPv4 address of an interface as the guest reports it.
func interfaceIP(instance lima.Instance, facts networkFacts, iface string) string {
	switch {
	case instance.State != lima.StateRunning:
		return addressWhileStopped
	case !facts.addressesRead:
		return addressReading
	default:
		if address, ok := facts.address(iface); ok {
			return address.Addr().String()
		}
		return notAvailable
	}
}
