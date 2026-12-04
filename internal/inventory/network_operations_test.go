package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"lima-desktop/internal/lima"
)

// fakeNetworks simulates the networks of Lima and the effect of the commands.
type fakeNetworks struct {
	mu       sync.Mutex
	networks []lima.Network
	listErr  error
	runErr   error
	noEffect bool
	ran      []string
}

func (f *fakeNetworks) list(context.Context) ([]lima.Network, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.networks), f.listErr
}

func (f *fakeNetworks) run(_ context.Context, action lima.Action, name string, _ lima.ProgressFunc) (lima.Diagnostic, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ran = append(f.ran, string(action)+" "+name)
	if f.runErr != nil {
		return lima.Diagnostic{ExitCode: 1}, f.runErr
	}
	if f.noEffect {
		return lima.Diagnostic{}, nil
	}
	if action == lima.ActionCreate {
		f.networks = append(f.networks, userNetwork(name, "10.0.0.1"))
	} else {
		f.networks = slices.DeleteFunc(f.networks, func(n lima.Network) bool { return n.Name == name })
	}
	return lima.Diagnostic{}, nil
}

func (h *harness) networkRequest(networks *fakeNetworks, lister *fakeLima, action lima.Action, name string) Request {
	request := Request{
		Env: readyEnv(), Target: TargetNetwork, Action: action, Name: name, List: lister.list,
		Networks: networks.list, Run: networks.run,
		Network: lima.NetworkRequest{Name: name, Action: action},
	}
	if action == lima.ActionCreate {
		request.Network.Subnet = "10.0.0.0/24"
	}
	return request
}

// performNetwork runs a network operation and returns how it ended.
func (h *harness) performNetwork(t *testing.T, request Request) Operation {
	t.Helper()
	execute, err := h.tracker.Start(request)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	execute(context.Background())
	history := h.tracker.History()
	if len(history) == 0 || history[0].Target != TargetNetwork {
		t.Fatalf("history = %+v", history)
	}
	return history[0]
}

func knownLima() *fakeLima {
	fake := newFakeLima(lima.StateStopped)
	fake.instances[0].NetworksKnown = true
	return fake
}

func TestNetworkOperationsSucceedAfterTheListingShowsThem(t *testing.T) {
	for name, test := range map[string]struct {
		action   lima.Action
		networks []lima.Network
	}{
		"create": {lima.ActionCreate, nil},
		"delete": {lima.ActionDelete, []lima.Network{userNetwork("lab", "10.0.0.1")}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness()
			networks := &fakeNetworks{networks: test.networks}

			got := h.performNetwork(t, h.networkRequest(networks, knownLima(), test.action, "lab"))

			if got.State != StateSucceeded || got.Result.Outcome != OutcomeSucceeded ||
				!strings.Contains(got.Result.Context, "network lab") || len(networks.ran) != 1 ||
				got.Type() != TargetNetwork {
				t.Errorf("operation = %+v, ran = %v", got, networks.ran)
			}
		})
	}
}

func TestNetworkOperationsAreDiscardedWhenTheStateChanged(t *testing.T) {
	lab := userNetwork("lab", "172.16.0.1")
	clean := []lima.Instance{withNetworks("dev", lima.StateStopped)}
	uses := []lima.Instance{withNetworks("dev", lima.StateStopped, "lab")}
	unknown := []lima.Instance{{Name: "dev", State: lima.StateBroken}}
	for name, test := range map[string]struct {
		action     lima.Action
		networks   []lima.Network
		instances  []lima.Instance
		listErr    error
		networkErr error
		want       string
	}{
		"exists now":    {lima.ActionCreate, []lima.Network{lab}, clean, nil, nil, "already exists"},
		"subnet taken":  {lima.ActionCreate, []lima.Network{userNetwork("x", "10.0.0.9")}, clean, nil, nil, "overlaps"},
		"create unread": {lima.ActionCreate, nil, clean, nil, errDown, "down"},
		"gone":          {lima.ActionDelete, nil, clean, nil, nil, "no longer exists"},
		"connected now": {lima.ActionDelete, []lima.Network{lab}, uses, nil, nil, "connected to dev"},
		"unknown":       {lima.ActionDelete, []lima.Network{lab}, unknown, nil, nil, "unknown"},
		"no instances":  {lima.ActionDelete, []lima.Network{lab}, clean, errDown, nil, "down"},
		"delete unread": {lima.ActionDelete, []lima.Network{lab}, clean, nil, errDown, "down"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness()
			fake := newFakeLima(lima.StateStopped)
			fake.instances, fake.listErr = test.instances, test.listErr
			networks := &fakeNetworks{networks: test.networks, listErr: test.networkErr}

			got := h.performNetwork(t, h.networkRequest(networks, fake, test.action, "lab"))

			if got.State != StateDiscarded || len(networks.ran) != 0 || !strings.Contains(got.Result.Cause, test.want) {
				t.Errorf("state = %s, cause = %q, ran = %v", got.State, got.Result.Cause, networks.ran)
			}
		})
	}
}

func TestNetworkOperationsRefuseAnIncompleteRequest(t *testing.T) {
	h := newHarness()
	networks := &fakeNetworks{}
	request := h.networkRequest(networks, knownLima(), lima.ActionCreate, "lab")
	request.Network.Name = "another"
	if got := h.performNetwork(t, request); got.State != StateDiscarded || len(networks.ran) != 0 {
		t.Errorf("mismatched request: %+v", got)
	}
	request = h.networkRequest(networks, knownLima(), lima.ActionCreate, "lab2")
	request.Networks = nil
	if got := h.performNetwork(t, request); got.State != StateDiscarded || len(networks.ran) != 0 {
		t.Errorf("without a listing: %+v", got)
	}
	request = h.networkRequest(networks, knownLima(), lima.ActionCreate, "lab3")
	request.Env.Readiness = ""
	if got := h.performNetwork(t, request); got.State != StateDiscarded || len(networks.ran) != 0 {
		t.Errorf("not ready: %+v", got)
	}
}

func TestNetworkOperationsWithoutEffectAreUnconfirmed(t *testing.T) {
	for action, want := range map[lima.Action]string{
		lima.ActionCreate: "does not list the network",
		lima.ActionDelete: "still lists the network",
	} {
		h := newHarness()
		networks := &fakeNetworks{noEffect: true}
		if action == lima.ActionDelete {
			networks.networks = []lima.Network{userNetwork("lab", "10.0.0.1")}
		}
		got := h.performNetwork(t, h.networkRequest(networks, knownLima(), action, "lab"))
		if got.State != StateUnconfirmed || !strings.Contains(got.Result.Message, want) {
			t.Errorf("%s: %s %q", action, got.State, got.Result.Message)
		}
	}
	// A network listed with another mode is not what was asked for.
	h := newHarness()
	networks := &fakeNetworks{}
	request := h.networkRequest(networks, knownLima(), lima.ActionCreate, "lab")
	request.Run = func(_ context.Context, _ lima.Action, name string, _ lima.ProgressFunc) (lima.Diagnostic, error) {
		networks.networks = append(networks.networks, lima.Network{Name: name, Mode: lima.NetworkModeShared})
		return lima.Diagnostic{}, nil
	}
	if got := h.performNetwork(t, request); got.State != StateUnconfirmed {
		t.Errorf("other mode: %s", got.State)
	}
}

func TestNetworkOperationFailure(t *testing.T) {
	h := newHarness()
	networks := &fakeNetworks{runErr: errDown}
	got := h.performNetwork(t, h.networkRequest(networks, knownLima(), lima.ActionCreate, "lab"))
	if got.State != StateFailed || got.Result.Cause != "down" {
		t.Errorf("operation = %+v", got.Result)
	}
}

func TestNetworksDisksAndInstancesWithTheSameNameDoNotCollide(t *testing.T) {
	h, fake := newHarness(), knownLima()
	disks := &fakeDisks{disks: []lima.Disk{{Name: "dev", Size: 1 << 30}}}
	networks := &fakeNetworks{networks: []lima.Network{userNetwork("dev", "10.0.0.1")}}

	if _, err := h.tracker.Start(h.request(fake, lima.ActionStart)); err != nil {
		t.Fatal(err)
	}
	if _, err := h.tracker.Start(h.diskRequest(disks, fake, lima.ActionDiskResize, "dev")); err != nil {
		t.Fatal(err)
	}
	run, err := h.tracker.Start(h.networkRequest(networks, fake, lima.ActionDelete, "dev"))
	if err != nil {
		t.Fatalf("Start() on a network named like an instance and a disk: %v", err)
	}
	if !h.tracker.ActiveNetwork("dev") || h.tracker.ActiveCount() != 3 {
		t.Error("the three operations should be active")
	}
	if h.tracker.ActiveAction("dev") != lima.ActionStart {
		t.Errorf("ActiveAction() = %q", h.tracker.ActiveAction("dev"))
	}
	_, err = h.tracker.Start(h.networkRequest(networks, fake, lima.ActionDelete, "dev"))
	if !errors.Is(err, ErrOperationInProgress) {
		t.Errorf("second network operation: %v", err)
	}

	run(context.Background())
	if h.tracker.ActiveNetwork("dev") || !h.tracker.Active("dev") || !h.tracker.ActiveDisk("dev") {
		t.Error("the end of the network operation changed the others")
	}
	if operation, ok := h.tracker.Operation("dev"); !ok || operation.Type() != TargetInstance {
		t.Errorf("Operation(dev) = %+v, %t", operation, ok)
	}
	if operation, ok := h.tracker.latest("dev", TargetDisk); !ok || operation.Type() != TargetDisk {
		t.Errorf("latest disk operation of dev = %+v, %t", operation, ok)
	}
	if _, found := h.tracker.settled["dev"]; found {
		t.Error("a network operation settled an instance")
	}
	h.tracker.Forget("dev")
	if count := len(h.tracker.History()); count != 3 {
		t.Errorf("history has %d operations", count)
	}
}

// An edit that connects a network reserves it until it ends.
func TestNetworkIsReservedWhileAnEditConnectsIt(t *testing.T) {
	h, fake := newHarness(), knownLima()
	networks := &fakeNetworks{networks: []lima.Network{userNetwork("lab", "10.0.0.1")}}
	edit := h.request(fake, lima.ActionEdit)
	edit.Networks, edit.RequireNetworks = networks.list, []string{"lab"}
	if _, err := h.tracker.Start(edit); err != nil {
		t.Fatal(err)
	}
	if !h.tracker.ActiveNetwork("lab") {
		t.Error("the network is not reserved")
	}
	_, err := h.tracker.Start(h.networkRequest(networks, fake, lima.ActionDelete, "lab"))
	if !errors.Is(err, ErrOperationInProgress) {
		t.Errorf("deleting a network being connected: %v", err)
	}
}

func TestEditRequiresTheNetworksItConnects(t *testing.T) {
	present := []lima.Network{userNetwork("lab", "10.0.0.1")}
	shared := []lima.Network{{Name: "lab", Mode: lima.NetworkModeShared}}
	for name, test := range map[string]struct {
		networks NetworkListFunc
		host     string
		version  string
		want     State
	}{
		"exists":        {(&fakeNetworks{networks: present}).list, "linux", "v2.0.0", StateSucceeded},
		"shared new":    {(&fakeNetworks{networks: shared}).list, "linux", "v2.3.0", StateDiscarded},
		"deleted":       {(&fakeNetworks{}).list, "linux", "v2.3.0", StateDiscarded},
		"unread":        {(&fakeNetworks{listErr: errDown}).list, "linux", "v2.3.0", StateDiscarded},
		"no listing":    {nil, "linux", "v2.3.0", StateDiscarded},
		"unusable mode": {(&fakeNetworks{networks: shared}).list, "linux", "v2.0.0", StateDiscarded},
	} {
		h, fake := newHarness(), knownLima()
		fake.effect = func(*lima.Instance, lima.Action) {}
		request := h.request(fake, lima.ActionEdit)
		request.Env.HostOS, request.Env.LimaVersion = test.host, test.version
		request.Networks, request.RequireNetworks = test.networks, []string{"lab"}
		request.Confirm = func(lima.Instance, bool) bool { return true }
		if got := h.perform(t, request); got.State != test.want || (len(fake.ran) == 1) != (test.want == StateSucceeded) {
			t.Errorf("%s: state = %s, ran = %v", name, got.State, fake.ran)
		}
	}
}

func TestEditIsDiscardedWhileTheNetworkIsBeingChanged(t *testing.T) {
	h, fake := newHarness(), knownLima()
	networks := &fakeNetworks{networks: []lima.Network{userNetwork("lab", "10.0.0.1")}}
	if _, err := h.tracker.Start(h.networkRequest(networks, fake, lima.ActionDelete, "lab")); err != nil {
		t.Fatal(err)
	}
	edit := h.request(fake, lima.ActionEdit)
	edit.Networks, edit.RequireNetworks = networks.list, []string{"lab"}
	got := h.perform(t, edit)
	if got.State != StateDiscarded || len(fake.ran) != 0 || !strings.Contains(got.Result.Cause, "network lab") {
		t.Errorf("state = %s, cause = %+v", got.State, got.Result)
	}
}

func TestNetworkOperationsAreNotSlowSoSoon(t *testing.T) {
	for _, action := range []lima.Action{lima.ActionCreate, lima.ActionDelete} {
		operation := Operation{Action: action, Target: TargetNetwork}
		if got := operation.SlowThreshold(); got != slowStopThreshold {
			t.Errorf("%s: threshold = %v", action, got)
		}
	}
}
