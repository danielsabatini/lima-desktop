package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

// executeNetwork performs an operation on a network: it checks the action
// against new listings, runs it and waits until a listing shows the result.
// Nothing runs unless every listing needed to prove it safe succeeded.
func (t *Tracker) executeNetwork(ctx context.Context, id uint64, request Request) {
	what := strings.ToLower(string(request.Action)) + " network " + request.Name
	if err := t.checkNetwork(ctx, id, request); err != nil {
		t.finish(id, StateDiscarded, failure(what, err, lima.Diagnostic{}))
		return
	}

	t.advance(id, StateRunning)
	diagnostic, err := request.Run(ctx, request.Action, request.Name, t.reporter(id))
	if err != nil {
		t.finish(id, StateFailed, failure(what, err, diagnostic))
		return
	}
	t.advance(id, StateConfirming)
	t.confirm(ctx, id, request, what, diagnostic)
}

// checkNetwork validates the request against the current networks and, for a
// deletion, the current instances.
func (t *Tracker) checkNetwork(ctx context.Context, id uint64, request Request) error {
	if request.Networks == nil {
		return errors.New("the networks cannot be listed")
	}
	networks, err := request.Networks(ctx)
	if err != nil {
		return err
	}
	network, found := findNetwork(networks, request.Name)

	if request.Action == lima.ActionCreate {
		return checkNewNetwork(request, networks, found)
	}
	if !found {
		return errors.New("the network no longer exists")
	}
	instances, err := t.observeAll(ctx, request)
	if err != nil {
		return err
	}
	view := NetworkView{Instances: instances, InstancesKnown: true, NetworkActive: t.attaching(id, request.Name)}
	if availability := CheckNetworkAction(request.Env, network, view, request.Action); !availability.Allowed {
		return errors.New(availability.Reason)
	}
	return nil
}

func checkNewNetwork(request Request, networks []lima.Network, found bool) error {
	asked := request.Network
	if _, valid := lima.NetworkCommand(asked); !valid || asked.Name != request.Name || asked.Action != request.Action {
		return errors.New("the network request is not valid")
	}
	switch {
	case request.Env.Readiness != environment.Ready:
		return &lima.Error{Context: "create network " + request.Name, Cause: "Lima is not ready"}
	case found:
		return errors.New("a network with this name already exists")
	}
	if problem := CheckNetworkSubnet(asked.Subnet, networks); problem != "" {
		return errors.New(problem)
	}
	return nil
}

func findNetwork(networks []lima.Network, name string) (lima.Network, bool) {
	index := slices.IndexFunc(networks, func(n lima.Network) bool { return n.Name == name })
	if index < 0 {
		return lima.Network{}, false
	}
	return networks[index], true
}

// networkConfirmed reports whether a new listing shows what the action produces.
func networkConfirmed(ctx context.Context, request Request) (bool, error) {
	networks, err := request.Networks(ctx)
	if err != nil {
		return false, err
	}
	network, found := findNetwork(networks, request.Name)
	if request.Action == lima.ActionDelete {
		return !found, nil
	}
	return found && network.Mode == lima.NetworkModeUserV2, nil
}

func unconfirmedNetworkMessage(action lima.Action, err error) string {
	switch {
	case err != nil:
		return "Completed, but the state could not be confirmed"
	case action == lima.ActionDelete:
		return "Completed, but Lima still lists the network"
	default:
		return "Completed, but Lima does not list the network as asked"
	}
}

// requireNetworks verifies against a new listing that the networks an edit
// connects still exist and are user-v2 networks, the only ones that need no
// root.
func requireNetworks(ctx context.Context, request Request) error {
	if request.Networks == nil {
		return errors.New("the networks cannot be listed")
	}
	networks, err := request.Networks(ctx)
	if err != nil {
		return err
	}
	for _, name := range request.RequireNetworks {
		network, found := findNetwork(networks, name)
		if !found {
			return errors.New("the network " + name + " no longer exists")
		}
		if network.Mode != lima.NetworkModeUserV2 {
			return errors.New("the network " + name + " is not a user-v2 network")
		}
	}
	return nil
}

// changing refuses a network that an active operation is creating or deleting:
// the listing does not show yet how it will end.
func (t *Tracker) changing(names []string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, operation := range t.operations {
		if operation.Active() && operation.Type() == TargetNetwork && slices.Contains(names, operation.InstanceName) {
			return errors.New("another operation is in progress for the network " + operation.InstanceName)
		}
	}
	return nil
}

// attaching reports an active operation, other than self, that is connecting
// the network.
func (t *Tracker) attaching(self uint64, name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, operation := range t.operations {
		if id != self && operation.Active() && slices.Contains(operation.AttachingNetworks, name) {
			return true
		}
	}
	return false
}

// ActiveNetwork reports whether the network has an operation in progress or is
// being connected to an instance.
func (t *Tracker) ActiveNetwork(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, operation := range t.operations {
		if operation.Active() && (operation.Type() == TargetNetwork && operation.InstanceName == name ||
			slices.Contains(operation.AttachingNetworks, name)) {
			return true
		}
	}
	return false
}
