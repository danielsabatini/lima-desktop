package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

var errDown = errors.New("down")

// fakeLima simulates the instances and the effect of the commands.
type fakeLima struct {
	mu        sync.Mutex
	instances []lima.Instance
	listErr   error
	runErr    error
	// effect changes the state when a command succeeds.
	effect func(*lima.Instance, lima.Action)
	ran    []string
	// onRun runs after a command, before the confirmation listings.
	onRun func()
}

func newFakeLima(state lima.State) *fakeLima {
	return &fakeLima{
		instances: []lima.Instance{{Name: "dev", State: state}},
		effect: func(instance *lima.Instance, action lima.Action) {
			if action == lima.ActionStop {
				instance.State = lima.StateStopped
			} else {
				instance.State = lima.StateRunning
			}
		},
	}
}

func (f *fakeLima) list(context.Context) ([]lima.Instance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.instances), f.listErr
}

func (f *fakeLima) run(
	_ context.Context, action lima.Action, name string, _ lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ran = append(f.ran, string(action)+" "+name)
	if f.runErr != nil {
		return lima.Diagnostic{ExitCode: 1, Messages: []string{"boom"}}, f.runErr
	}
	for i := range f.instances {
		if f.instances[i].Name == name {
			f.effect(&f.instances[i], action)
		}
	}
	// An effect that clears the name removes the instance.
	f.instances = slices.DeleteFunc(f.instances, func(i lima.Instance) bool { return i.Name == "" })
	if f.onRun != nil {
		f.onRun()
	}
	return lima.Diagnostic{}, nil
}

type harness struct {
	tracker *Tracker
	store   *Store
	clock   *fakeClock
	mu      sync.Mutex
	states  []State
	// onWait runs at each pause between confirmation listings.
	onWait func()
}

func newHarness() *harness {
	h := &harness{}
	h.store, h.clock = newTestStore()
	wait := func(_ context.Context, delay time.Duration) bool {
		h.clock.advance(delay)
		if h.onWait != nil {
			h.onWait()
		}
		return true
	}
	h.tracker = NewTracker(h.store, h.clock.Now, wait, func(op Operation) {
		h.mu.Lock()
		h.states = append(h.states, op.State)
		h.mu.Unlock()
	})
	return h
}

func (h *harness) request(fake *fakeLima, action lima.Action) Request {
	return Request{Env: readyEnv(), Action: action, Name: "dev", List: fake.list, Run: fake.run}
}

func (h *harness) perform(t *testing.T, request Request) Operation {
	t.Helper()
	execute, err := h.tracker.Start(request)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	execute(context.Background())
	operation, ok := h.tracker.Operation(request.Name)
	if !ok {
		t.Fatal("operation not found")
	}
	return operation
}

func TestTrackerSucceeds(t *testing.T) {
	for action, initial := range map[lima.Action]lima.State{
		lima.ActionStart: lima.StateStopped, lima.ActionStop: lima.StateRunning, lima.ActionRestart: lima.StateRunning,
	} {
		t.Run(string(action), func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(initial)

			got := h.perform(t, h.request(fake, action))

			if got.State != StateSucceeded || got.Active() || got.Result == nil || got.Result.Outcome != OutcomeSucceeded {
				t.Errorf("operation = %+v", got)
			}
			if want := []State{StateRunning, StateConfirming, StateSucceeded}; !slices.Equal(h.states, want) {
				t.Errorf("states = %v, want %v", h.states, want)
			}
			// The store already shows the confirmed state.
			if state := h.store.Snapshot().Instances[0].State; (state == lima.StateStopped) != (action == lima.ActionStop) {
				t.Errorf("observed state = %q", state)
			}
		})
	}
}

func TestTrackerShell(t *testing.T) {
	for _, state := range []lima.State{lima.StateStopped, lima.StateRunning} {
		t.Run(string(state), func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(state)
			operation := h.perform(t, h.request(fake, lima.ActionShell))

			if state == lima.StateStopped {
				if operation.State != StateDiscarded || len(fake.ran) != 0 {
					t.Errorf("stopped shell: %+v, ran %v", operation, fake.ran)
				}
				return
			}
			if !slices.Equal(fake.ran, []string{"Shell dev"}) || operation.State != StateSucceeded ||
				operation.Result == nil || operation.Result.Message != "Terminal launched" ||
				!slices.Equal(h.states, []State{StateRunning, StateSucceeded}) {
				t.Errorf("shell: %+v, ran %v, states %v", operation, fake.ran, h.states)
			}
		})
	}
}

func TestConsoleAvailability(t *testing.T) {
	cases := map[string]struct {
		instance lima.Instance
		active   lima.Action
		allowed  bool
		reason   string
	}{
		"running qemu with socket": {
			lima.Instance{Name: "dev", State: lima.StateRunning, VMType: "qemu", SerialConsole: true},
			"", true, "",
		},
		"starting qemu with socket": {
			lima.Instance{Name: "dev", State: lima.StateStopped, VMType: "qemu", SerialConsole: true},
			lima.ActionStart, true, "",
		},
		"restarting qemu with socket": {
			lima.Instance{Name: "dev", State: lima.StateStopped, VMType: "qemu", SerialConsole: true},
			lima.ActionRestart, true, "",
		},
		"stopping qemu with socket": {
			lima.Instance{Name: "dev", State: lima.StateRunning, VMType: "qemu", SerialConsole: true},
			lima.ActionStop, true, "",
		},
		"stopped qemu": {
			lima.Instance{Name: "dev", State: lima.StateStopped, VMType: "qemu"},
			"", false, "Not available while the instance is Stopped",
		},
		"non qemu driver": {
			lima.Instance{Name: "dev", State: lima.StateRunning, VMType: "vz", SerialConsole: true},
			"", false, "Serial console is only available for QEMU instances",
		},
		"missing socket": {
			lima.Instance{Name: "dev", State: lima.StateRunning, VMType: "qemu", SerialConsole: false},
			"", false, "Serial console is not available for this instance",
		},
		"blocked by edit": {
			lima.Instance{Name: "dev", State: lima.StateRunning, VMType: "qemu", SerialConsole: true},
			lima.ActionEdit, false, "Another operation is in progress for this instance",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := CheckAction(readyEnv(), tc.instance, tc.active, lima.ActionConsole)
			if got.Allowed != tc.allowed || got.Reason != tc.reason {
				t.Errorf("CheckAction() = %+v, want allowed=%t reason=%q", got, tc.allowed, tc.reason)
			}
		})
	}
}

func TestTrackerConsole(t *testing.T) {
	t.Run("running with socket succeeds", func(t *testing.T) {
		h, fake := newHarness(), newFakeLima(lima.StateRunning)
		fake.instances[0].VMType = "qemu"
		fake.instances[0].SerialConsole = true

		op := h.perform(t, h.request(fake, lima.ActionConsole))
		if !slices.Equal(fake.ran, []string{"Console dev"}) || op.State != StateSucceeded ||
			op.Result == nil || op.Result.Message != TerminalLaunched ||
			!slices.Equal(h.states, []State{StateRunning, StateSucceeded}) {
			t.Errorf("console = %+v, ran=%v, states=%v", op, fake.ran, h.states)
		}
	})

	t.Run("missing socket discards", func(t *testing.T) {
		h, fake := newHarness(), newFakeLima(lima.StateRunning)
		fake.instances[0].VMType = "qemu"
		fake.instances[0].SerialConsole = false

		op := h.perform(t, h.request(fake, lima.ActionConsole))
		if op.State != StateDiscarded || len(fake.ran) != 0 {
			t.Errorf("discarded console = %+v, ran=%v", op, fake.ran)
		}
	})

	t.Run("allowed during active Start, Restart or Stop without interrupting", func(t *testing.T) {
		for _, activeAction := range []lima.Action{lima.ActionStart, lima.ActionRestart, lima.ActionStop} {
			t.Run(string(activeAction), func(t *testing.T) {
				testConsoleDuringActive(t, activeAction)
			})
		}
	})
}

func testConsoleDuringActive(t *testing.T, activeAction lima.Action) {
	t.Helper()
	initial, final := lima.StateStopped, lima.StateRunning
	if activeAction == lima.ActionRestart {
		initial = lima.StateRunning
	}
	if activeAction == lima.ActionStop {
		initial, final = lima.StateRunning, lima.StateStopped
	}
	h, fake := newHarness(), newFakeLima(initial)
	fake.instances[0].VMType = "qemu"
	fake.instances[0].SerialConsole = true

	started := make(chan struct{})
	release := make(chan struct{})
	activeReq := Request{
		Env: readyEnv(), Action: activeAction, Name: "dev", List: fake.list,
		Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
			close(started)
			<-release
			fake.mu.Lock()
			fake.instances[0].State = final
			fake.mu.Unlock()
			return lima.Diagnostic{}, nil
		},
	}
	execActive, err := h.tracker.Start(activeReq)
	if err != nil {
		t.Fatalf("Start(%s) = %v", activeAction, err)
	}
	done := make(chan struct{})
	go func() {
		execActive(context.Background())
		close(done)
	}()
	<-started

	execConsole, err := h.tracker.Start(h.request(fake, lima.ActionConsole))
	if err != nil {
		t.Fatalf("Start(Console) during %s = %v", activeAction, err)
	}
	execConsole(context.Background())
	close(release)
	<-done

	if !slices.Equal(fake.ran, []string{"Console dev"}) {
		t.Errorf("ran = %v", fake.ran)
	}
	if h.tracker.ActiveAction("dev") != "" {
		t.Errorf("still active: %q", h.tracker.ActiveAction("dev"))
	}
}

func TestTrackerWaitsForTheObservedState(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	fake.effect = func(*lima.Instance, lima.Action) {}
	waits := 0
	h.onWait = func() {
		if waits++; waits == 3 {
			fake.instances[0].State = lima.StateRunning
		}
	}

	got := h.perform(t, h.request(fake, lima.ActionStart))

	if got.State != StateSucceeded || waits != 3 {
		t.Errorf("state = %q after %d waits", got.State, waits)
	}
}

func TestTrackerUnconfirmed(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakeLima, *harness)
		want  string
	}{
		{
			name:  "state differs",
			setup: func(f *fakeLima, _ *harness) { f.effect = func(*lima.Instance, lima.Action) {} },
			want:  "Completed, but Lima reports Stopped",
		},
		{
			name:  "instance disappears",
			setup: func(f *fakeLima, _ *harness) { f.effect = func(i *lima.Instance, _ lima.Action) { i.Name = "other" } },
			want:  "Completed, but Lima no longer reports the instance",
		},
		{
			name: "listing fails",
			setup: func(f *fakeLima, h *harness) {
				f.effect = func(*lima.Instance, lima.Action) {}
				h.onWait = func() { f.listErr = errors.New("down") }
			},
			want: "Completed, but the state could not be confirmed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(lima.StateStopped)
			tt.setup(fake, h)
			started := h.clock.now

			got := h.perform(t, h.request(fake, lima.ActionStart))

			if got.State != StateUnconfirmed || got.Result.Outcome != OutcomeUnconfirmed || got.Result.Message != tt.want {
				t.Errorf("operation = %+v, result = %+v", got, got.Result)
			}
			if elapsed := h.clock.now.Sub(started); elapsed != 10*time.Second {
				t.Errorf("gave up after %v, want 10s", elapsed)
			}
		})
	}
}

func TestTrackerFailure(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	fake.instances[0].Errors = []string{"driver error"}
	fake.runErr = &lima.Error{
		Context: "start instance dev", Cause: "boom", Retryable: true, SuggestedAction: "Try again",
	}

	got := h.perform(t, h.request(fake, lima.ActionStart))

	result := got.Result
	if got.State != StateFailed || result.Outcome != OutcomeFailed {
		t.Fatalf("operation = %+v", got)
	}
	if result.Context != "start instance dev" || result.Cause != "boom" || !result.Retryable ||
		result.SuggestedAction != "Try again" || result.Message != "Could not start instance dev: boom" {
		t.Errorf("result = %+v", result)
	}
	if result.Diagnostic.ExitCode != 1 || !slices.Equal(result.Diagnostic.InstanceErrors, []string{"driver error"}) {
		t.Errorf("diagnostic = %+v", result.Diagnostic)
	}
	if last, ok := h.tracker.LastFailure(); !ok || last.InstanceName != "dev" {
		t.Errorf("LastFailure() = (%+v, %t)", last, ok)
	}
}

func TestTrackerUnstructuredFailure(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	fake.runErr = errors.New("unexpected")

	got := h.perform(t, h.request(fake, lima.ActionStart))

	if got.Result.Message != "Could not start instance dev: unexpected" {
		t.Errorf("result = %+v", got.Result)
	}
}

// The action is checked against a new listing right before it runs, so it never
// acts on a stale screen. This also keeps "start" from creating an instance.
func TestTrackerRevalidatesBeforeRunning(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakeLima)
		want  string
	}{
		{
			name:  "state changed",
			setup: func(f *fakeLima) { f.instances[0].State = lima.StateRunning },
			want:  "Not available while the instance is Running",
		},
		{name: "instance deleted", setup: func(f *fakeLima) { f.instances = nil }, want: "no longer exists"},
		{name: "listing fails", setup: func(f *fakeLima) { f.listErr = errors.New("down") }, want: "down"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, fake := newHarness(), newFakeLima(lima.StateStopped)
			tt.setup(fake)

			got := h.perform(t, h.request(fake, lima.ActionStart))

			if got.State != StateDiscarded || len(fake.ran) != 0 {
				t.Fatalf("state = %q, ran = %v", got.State, fake.ran)
			}
			if !strings.Contains(got.Result.Message, tt.want) {
				t.Errorf("message = %q, want %q", got.Result.Message, tt.want)
			}
		})
	}
}

func TestTrackerOneOperationPerInstance(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	first, err := h.tracker.Start(h.request(fake, lima.ActionStart))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := h.tracker.Start(h.request(fake, lima.ActionStart)); !errors.Is(err, ErrOperationInProgress) {
		t.Errorf("second Start() error = %v", err)
	}
	other := h.request(fake, lima.ActionStart)
	other.Name = "other"
	if _, err := h.tracker.Start(other); err != nil {
		t.Errorf("Start() on another instance: %v", err)
	}
	if h.tracker.ActiveCount() != 2 || !h.tracker.Active("dev") {
		t.Errorf("ActiveCount() = %d", h.tracker.ActiveCount())
	}

	first(context.Background())

	if h.tracker.Active("dev") || h.tracker.ActiveCount() != 1 {
		t.Errorf("ActiveCount() = %d after the first ended", h.tracker.ActiveCount())
	}
	if _, err := h.tracker.Start(h.request(fake, lima.ActionStop)); err != nil {
		t.Errorf("Start() after the end: %v", err)
	}
}

// Closing the application stops the confirmation; Lima remains the truth.
func TestTrackerStopsConfirmingWhenCancelled(t *testing.T) {
	store, clock := newTestStore()
	fake := newFakeLima(lima.StateStopped)
	fake.effect = func(*lima.Instance, lima.Action) {}
	tracker := NewTracker(store, clock.Now, func(context.Context, time.Duration) bool { return false }, nil)
	execute, err := tracker.Start(Request{
		Env: readyEnv(), Action: lima.ActionStart, Name: "dev", List: fake.list, Run: fake.run,
	})
	if err != nil {
		t.Fatal(err)
	}

	execute(context.Background())

	if got, _ := tracker.Operation("dev"); got.State != StateConfirming {
		t.Errorf("state = %q", got.State)
	}
}

func TestOperationTiming(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for action, threshold := range map[lima.Action]time.Duration{
		lima.ActionStart: 3 * time.Minute, lima.ActionRestart: 3 * time.Minute, lima.ActionStop: time.Minute,
		lima.ActionDelete: time.Minute,
	} {
		operation := Operation{Action: action, StartedAt: start, State: StateRunning}

		if operation.SlowThreshold() != threshold {
			t.Errorf("%s threshold = %v", action, operation.SlowThreshold())
		}
		if operation.Slow(start.Add(threshold)) || !operation.Slow(start.Add(threshold+time.Second)) {
			t.Errorf("%s is slow only after %v", action, threshold)
		}
		if operation.Elapsed(start.Add(time.Hour)) != time.Hour {
			t.Errorf("Elapsed() = %v", operation.Elapsed(start.Add(time.Hour)))
		}
	}
	finished := Operation{StartedAt: start, FinishedAt: start.Add(time.Second), State: StateSucceeded}
	if finished.Elapsed(start.Add(time.Hour)) != time.Second || finished.Slow(start.Add(time.Hour)) {
		t.Error("a finished operation does not keep counting")
	}
}

func TestSleepContext(t *testing.T) {
	if !sleep(context.Background(), time.Millisecond) {
		t.Error("sleep() = false")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if sleep(cancelled, time.Hour) {
		t.Error("sleep() = true with a cancelled context")
	}
	if NewTracker(NewStore(nil), nil, nil, nil) == nil {
		t.Error("NewTracker() = nil")
	}
}

func TestOperationsKeepTheirOwnStateByID(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	first, err := h.tracker.Start(h.request(fake, lima.ActionStart))
	if err != nil {
		t.Fatal(err)
	}
	first(context.Background())
	fake.runErr = errDown
	second, err := h.tracker.Start(h.request(fake, lima.ActionStop))
	if err != nil {
		t.Fatal(err)
	}
	second(context.Background())

	history := h.tracker.History()
	if len(history) != 2 || history[0].ID <= history[1].ID {
		t.Fatalf("history = %+v", history)
	}
	if history[1].State != StateSucceeded || history[0].State != StateFailed {
		t.Errorf("states = %s, %s", history[1].State, history[0].State)
	}
}

func TestForcedShutdownEndsAsForced(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateRunning)
	request := h.request(fake, lima.ActionStop)
	request.Run = func(
		ctx context.Context, action lima.Action, name string, progress lima.ProgressFunc,
	) (lima.Diagnostic, error) {
		progress(lima.Step{Key: "powerdown", Text: "Asking the guest to shut down"})
		progress(lima.Step{Key: "force", Text: "Forcing", Warning: true})
		return fake.run(ctx, action, name, nil)
	}

	got := h.perform(t, request)

	if got.State != StateForced || !strings.Contains(got.Result.Message, "forced") {
		t.Errorf("operation = %+v %+v", got, got.Result)
	}
}

func TestStopWhileStartingInterruptsTheStart(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	startDone := make(chan struct{})
	startReq := h.request(fake, lima.ActionStart)
	startReq.Run = func(
		_ context.Context, _ lima.Action, _ string, _ lima.ProgressFunc,
	) (lima.Diagnostic, error) {
		fake.mu.Lock()
		fake.instances[0].State = lima.StateRunning
		fake.mu.Unlock()
		<-startDone
		fake.mu.Lock()
		fake.instances[0].State = lima.StateStopped
		fake.mu.Unlock()
		return lima.Diagnostic{ExitCode: 1}, &lima.Error{Context: "start instance dev", Cause: "exiting"}
	}
	execStart, err := h.tracker.Start(startReq)
	if err != nil {
		t.Fatal(err)
	}
	go execStart(context.Background())

	// Wait until the start is running and Lima reports Running.
	for {
		op, _ := h.tracker.Operation("dev")
		instances, _ := fake.list(context.Background())
		if op.State == StateRunning && instances[0].State == lima.StateRunning {
			break
		}
		time.Sleep(time.Millisecond)
	}

	// Only Stop may run alongside an active Start.
	if _, err := h.tracker.Start(h.request(fake, lima.ActionRestart)); err == nil {
		t.Error("Restart was allowed while starting")
	}
	// The stop command is what ends the start. Ending it earlier would race with
	// the check of the stop, which refuses an instance already stopped.
	stopReq := h.request(fake, lima.ActionStop)
	stopReq.Run = func(
		ctx context.Context, action lima.Action, name string, progress lima.ProgressFunc,
	) (lima.Diagnostic, error) {
		close(startDone)
		return fake.run(ctx, action, name, progress)
	}
	execStop, err := h.tracker.Start(stopReq)
	if err != nil {
		t.Fatalf("Stop during Start: %v", err)
	}
	// A second Stop is refused while the first runs.
	if _, err := h.tracker.Start(h.request(fake, lima.ActionStop)); err == nil {
		t.Error("second Stop was allowed")
	}

	execStop(context.Background())
	for h.tracker.Active("dev") {
		time.Sleep(time.Millisecond)
	}

	history := h.tracker.History()
	if len(history) != 2 || history[0].Action != lima.ActionStop || history[0].State != StateSucceeded ||
		history[1].Action != lima.ActionStart || history[1].State != StateInterrupted {
		t.Errorf("history = %+v", history)
	}
}
