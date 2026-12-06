package ui

import (
	"context"
	"net/netip"
	"slices"
	"strings"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// networkFacts is what the window knows about the networks of the selected
// instance, besides its configuration, which has only their names.
type networkFacts struct {
	// modes are the known modes of its networks of Lima.
	modes map[string]lima.NetworkMode
	// networks are those of Lima, by name, once read.
	networks map[string]lima.Network
	// addresses are those the guest reported; addressesRead tells that it
	// answered.
	addresses     []lima.GuestAddress
	addressesRead bool
	// ports are the forwarded ports reported by "limactl watch", and
	// portsSupported tells whether this Lima release supports watching them.
	ports          []inventory.ForwardedPort
	portsSupported bool
}

// address returns the IPv4 address of an interface of the guest.
func (f networkFacts) address(iface string) (netip.Prefix, bool) {
	for _, address := range f.addresses {
		if address.Interface == iface {
			return address.Address, true
		}
	}
	return netip.Prefix{}, false
}

// networkState holds what was read about the networks of the selection. It is
// used on the interface goroutine only.
type networkState struct {
	// networks are those read; nil until a reading succeeds or fails.
	networks map[string]lima.Network
	// last and lastState are the instance shown, and its state: the addresses
	// are read again when the instance starts.
	last      string
	lastState lima.State
	reading   bool
	addresses []lima.GuestAddress
	// addressesRead tells that the guest answered; askingAddresses that the
	// question is out.
	addressesRead, askingAddresses bool
	// generation discards a reading that was replaced.
	generation uint64
}

// forget drops what was read, so that it is read again.
func (s *networkState) forget() {
	s.networks, s.reading = nil, false
	s.addresses, s.addressesRead, s.askingAddresses = nil, false, false
	s.generation++
}

// knownModes are the modes of the networks of an instance that are known: those
// of the default networks, which are their names, and those already read.
func knownModes(instance lima.Instance, read map[string]lima.Network) map[string]lima.NetworkMode {
	modes := map[string]lima.NetworkMode{}
	for _, network := range instance.Networks {
		switch {
		case lima.IsBuiltInNetwork(network.Lima):
			modes[network.Lima] = lima.NetworkMode(network.Lima)
		case read[network.Lima].Mode != "":
			modes[network.Lima] = read[network.Lima].Mode
		}
	}
	return modes
}

// networkFacts returns what is known about the networks of the selected
// instance and reads, once, what is missing: the networks of Lima, for their
// modes and subnets, and the addresses of a running Linux guest. The automatic
// updates of the list never read again.
func (w *Window) networkFacts(instance lima.Instance) networkFacts {
	state := &w.networkStatus
	// Selecting another instance, or a change of its state, reads anew.
	if state.last != instance.Name || state.lastState != instance.State {
		state.last, state.lastState = instance.Name, instance.State
		state.forget()
	}
	uses := slices.ContainsFunc(instance.Networks, func(n lima.InstanceNetwork) bool { return n.Lima != "" })
	if uses && state.networks == nil && !state.reading {
		w.readNetworks()
	}
	if instance.State == lima.StateRunning && instance.OS == "Linux" &&
		!state.addressesRead && !state.askingAddresses {
		w.askAddresses(instance.Name)
	}
	supported, err := lima.AtLeast(w.env.LimaVersion, lima.WatchMinimumVersion)
	portsSupported := err == nil && supported
	var ports []inventory.ForwardedPort
	if portsSupported && instance.State == lima.StateRunning {
		ports = w.ports.List(instance.Name)
	}
	return networkFacts{
		modes: knownModes(instance, state.networks), networks: state.networks,
		addresses: state.addresses, addressesRead: state.addressesRead,
		ports: ports, portsSupported: portsSupported,
	}
}

// readNetworks lists the networks away from the interface.
func (w *Window) readNetworks() {
	list := w.creator.networks.List
	if list == nil || w.list == nil {
		return
	}
	state := &w.networkStatus
	state.reading = true
	generation := state.generation
	w.run(func(ctx context.Context) func() {
		networks, err := list(ctx)
		return func() {
			if state.generation != generation {
				return
			}
			read := map[string]lima.Network{}
			// A failed reading says nothing about the networks; it is not
			// repeated until the next selection or Refresh.
			if err != nil {
				w.logger.Warn("networks unavailable", "error", err)
				networks = nil
			}
			for _, network := range networks {
				read[network.Name] = network
			}
			state.networks, state.reading = read, false
			w.refreshSelection()
		}
	})
}

// askAddresses asks the guest for its addresses, away from the interface.
func (w *Window) askAddresses(name string) {
	ask := w.creator.guestAddresses
	if ask == nil || w.list == nil {
		return
	}
	state := &w.networkStatus
	state.askingAddresses = true
	generation := state.generation
	w.run(func(ctx context.Context) func() {
		addresses, err := ask(ctx, name)
		return func() {
			if state.generation != generation {
				return
			}
			// Asked once: a guest that did not answer is not asked again until
			// the next selection or Refresh, and shows no address.
			if err != nil {
				w.logger.Debug("guest addresses unavailable", "instance", name, "error", err)
				addresses = nil
			}
			state.addresses, state.askingAddresses, state.addressesRead = addresses, false, true
			w.refreshSelection()
		}
	})
}

// refreshSelection shows again the selected instance.
func (w *Window) refreshSelection() {
	for i := range w.listing.instances {
		if w.listing.instances[i].Name == w.listing.selected {
			w.showSelection(&w.listing.instances[i])
			return
		}
	}
}

// networkNotes tells what matters about the networks an instance uses.
func networkNotes(instance lima.Instance, modes map[string]lima.NetworkMode, hostOS, limaVersion string) []string {
	var userV2, privileged []string
	for _, network := range instance.Networks {
		mode := modes[network.Lima]
		switch {
		case mode == lima.NetworkModeUserV2:
			userV2 = append(userV2, network.Lima)
		case mode.Privileged():
			privileged = append(privileged, network.Lima)
		}
	}
	var notes []string
	if len(userV2) > 1 {
		notes = append(notes, "Lima cannot start an instance with more than one user-v2 network ("+
			strings.Join(userV2, ", ")+"). Disconnect all but one in Edit.")
	}
	if len(userV2) > 0 {
		notes = append(notes, "Instances on the same user-v2 network reach this one as lima-"+instance.Name+
			".internal. It replaces the default user-mode network.")
	}
	for _, name := range privileged {
		note := "The network " + name + " needs root privileges set up outside Lima Desktop " +
			"(limactl sudoers). If the instance does not start, disconnect it in Edit."
		network := lima.Network{Name: name, Mode: modes[name]}
		if reason := inventory.NetworkAttachBlock(network, hostOS, limaVersion); reason != "" {
			note += " It " + reason + "."
		}
		notes = append(notes, note)
	}
	return notes
}

// portExposureNotes warns when an active forwarded port binds outside loopback
// on the host (for example, 0.0.0.0 or [::]).
func portExposureNotes(instance lima.Instance, ports []inventory.ForwardedPort) []string {
	if instance.State != lima.StateRunning {
		return nil
	}
	var exposed []string
	for _, port := range ports {
		if port.ExposedBeyondLoopback() && !slices.Contains(exposed, port.HostAddr) {
			exposed = append(exposed, port.HostAddr)
		}
	}
	if len(exposed) == 0 {
		return nil
	}
	return []string{"Forwarded ports exposed to the local network: " + strings.Join(exposed, ", ") + "."}
}
