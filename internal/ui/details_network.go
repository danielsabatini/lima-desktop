package ui

import (
	"net"
	"net/netip"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	eth0Unknown           = "eth0 · Reading the networks…"
	networksTitle         = "Networks"
	nicTitle              = "NIC"
	networkNameTitle      = "Network name"
	networkAddressTitle   = "Network address"
	ipAddressTitle        = "IP address"
	gatewayFieldTitle     = "Gateway"
	routeFieldTitle       = "Route"
	hostSSHTitle          = "Host SSH access"
	guestHostnameTitle    = "Guest hostname"
	forwardedPortsTitle   = "Forwarded ports"
	forwardedPortsFrom210 = "Shown from Lima " + lima.WatchMinimumVersion
	defaultUserModeName   = "Default user-mode"
	// defaultNetworkTile is the default user-mode network in the narrow tile.
	defaultNetworkTile     = "Default"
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

type labeledField struct {
	title string
	value string
}

// networkView is the Network tab: the networks of the configuration of the
// instance and how it is reached, laid out in a three-column sequence with no
// skipped cells.
type networkView struct {
	rows     *fyne.Container
	fields   []*detailCell
	ports    *widget.Label
	portsBox fyne.CanvasObject
	content  *container.Scroll
	// layoutKey tracks the field titles so automatic updates reuse the widgets
	// without rebuilding or dropping text selections.
	layoutKey string
	// instance is the one shown, to return to the top when it changes.
	instance string
}

type detailCell struct {
	caption *widget.Label
	value   *widget.Label
	content fyne.CanvasObject
}

func newDetailCell() *detailCell {
	value := newNetworkValueLabel()
	caption := detailCaptionLabel("")
	return &detailCell{caption: caption, value: value, content: tightBox(caption, value)}
}

func newNetworkValueLabel() *widget.Label {
	label := widget.NewLabel("")
	label.Selectable = true
	label.SizeName = sizeDetailText
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Wrapping = fyne.TextWrapWord
	return label
}

func newNetworkView() *networkView {
	ports := newNetworkValueLabel()
	view := &networkView{
		rows:     compactBox(),
		ports:    ports,
		portsBox: tightBox(detailCaptionLabel(forwardedPortsTitle), ports),
	}
	view.content = container.NewVScroll(view.rows)
	return view
}

func (v *networkView) show(instance lima.Instance, facts networkFacts) {
	cells, key := networkCells(instance, facts)
	v.showCells(cells, key)
	setText(v.ports, forwardedPortsText(instance, facts))
	if v.instance != instance.Name {
		v.instance = instance.Name
		v.content.ScrollToTop()
	}
	v.content.Refresh()
}

func (v *networkView) showCells(cells []labeledField, key string) {
	for len(v.fields) < len(cells) {
		v.fields = append(v.fields, newDetailCell())
	}
	for i, field := range cells {
		setText(v.fields[i].caption, field.title)
		setText(v.fields[i].value, field.value)
	}
	if v.layoutKey == key {
		return
	}
	v.layoutKey = key
	v.rows.Objects = buildNetworkRows(v.fields[:len(cells)], v.portsBox)
	v.rows.Refresh()
}

// buildNetworkRows places cells left-to-right in three-column rows without
// gaps, appending portsBox at the end (taking two columns when it follows a
// single cell on the last row, or a full row when starting a new one).
func buildNetworkRows(cells []*detailCell, portsBox fyne.CanvasObject) []fyne.CanvasObject {
	var rows []fyne.CanvasObject
	i := 0
	for len(cells)-i >= 3 {
		rows = append(rows, container.NewGridWithColumns(3,
			cells[i].content, cells[i+1].content, cells[i+2].content))
		i += 3
	}
	switch len(cells) - i {
	case 0:
		rows = append(rows, portsBox)
	case 1:
		// One cell on the left (1/3) and Forwarded ports on the right (2/3).
		rows = append(rows, container.New(rightTwoThirds{}, cells[i].content, portsBox))
	case 2:
		rows = append(rows, container.NewGridWithColumns(3,
			cells[i].content, cells[i+1].content, layout.NewSpacer()))
		rows = append(rows, portsBox)
	}
	return rows
}

func networkCells(instance lima.Instance, facts networkFacts) (cells []labeledField, key string) {
	entries, status := networkEntries(instance, facts)
	if status != "" {
		cells = append(cells, labeledField{title: networksTitle, value: status})
	} else {
		for _, entry := range entries {
			cells = appendEntryFields(cells, entry)
		}
	}
	cells = append(cells,
		labeledField{title: hostSSHTitle, value: formatSSHAccess(instance)},
		labeledField{title: guestHostnameTitle, value: orNotAvailable(instance.Access.Hostname)},
	)
	var titles strings.Builder
	for _, cell := range cells {
		titles.WriteString(cell.title)
		titles.WriteByte('\x00')
	}
	return cells, titles.String()
}

func appendEntryFields(cells []labeledField, entry networkEntry) []labeledField {
	cells = append(cells,
		labeledField{title: nicTitle, value: entry.nic},
		labeledField{title: networkNameTitle, value: entry.name},
	)
	if entry.subnet != "" {
		cells = append(cells, labeledField{title: networkAddressTitle, value: entry.subnet})
	}
	cells = append(cells, labeledField{title: ipAddressTitle, value: entry.ip})
	if entry.gateway != "" {
		cells = append(cells, labeledField{title: gatewayFieldTitle, value: entry.gateway})
	}
	if entry.route != "" {
		cells = append(cells, labeledField{title: routeFieldTitle, value: entry.route})
	}
	return cells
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

// connectedNetworkText names the network of the connection of Lima, followed by
// how many other networks the instance has.
func connectedNetworkText(instance lima.Instance, modes map[string]lima.NetworkMode) string {
	count := networkCount(instance, modes)
	if count == 0 {
		return notAvailable
	}
	name, _ := inventory.PrimaryNetwork(instance, modes)
	if name == "" {
		name = defaultNetworkTile
	}
	if others := count - 1; others > 0 {
		name += " +" + strconv.Itoa(others)
	}
	return name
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

func forwardedPortsText(instance lima.Instance, facts networkFacts) string {
	switch {
	case !facts.portsSupported:
		return forwardedPortsFrom210
	case instance.State != lima.StateRunning:
		return addressWhileStopped
	case len(facts.ports) == 0:
		return noneText
	}
	parts := make([]string, 0, len(facts.ports))
	for _, port := range facts.ports {
		parts = append(parts, formatForwardedPort(port))
	}
	return strings.Join(parts, ", ")
}

// formatForwardedPort writes a compact mapping: "hostPort:guestPort(proto)"
// when bound to loopback (the common case), keeping the host IP when exposed
// beyond loopback (for example "0.0.0.0:8080:8080(tcp)").
func formatForwardedPort(port inventory.ForwardedPort) string {
	mapping := portMapping(port)
	if !port.Failed {
		return mapping + "(" + port.Protocol + ")"
	}
	if port.Error == "" {
		return mapping + "(" + port.Protocol + ", failed)"
	}
	return mapping + "(" + port.Protocol + ", failed: " + port.Error + ")"
}

func portMapping(port inventory.ForwardedPort) string {
	if port.HostAddr == "" {
		return port.GuestPort
	}
	if port.Protocol == "unix" {
		return port.HostAddr + ":" + port.GuestPort
	}
	host, hostPort, err := net.SplitHostPort(port.HostAddr)
	if err != nil || hostPort == "" {
		return port.HostAddr + ":" + port.GuestPort
	}
	if addr, err := netip.ParseAddr(host); err == nil && addr.IsLoopback() {
		return hostPort + ":" + port.GuestPort
	}
	return port.HostAddr + ":" + port.GuestPort
}
