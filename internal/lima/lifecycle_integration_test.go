//go:build integration

package lima_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// lifecycleEnv enables the tests that boot a virtual machine. They download a
// system image and take about a minute for each Lima release.
const lifecycleEnv = "LIMA_DESKTOP_IT_LIFECYCLE"

// externalChangeLimit is the time in which a change made with the command line
// must be seen (SC-006).
const externalChangeLimit = 5 * time.Second

// guestSystemLimit is the time in which the system of a ready guest must be
// shown (SC-011).
const guestSystemLimit = 15 * time.Second

// alpineTemplate declares the image itself, because not every Lima release is
// distributed with image templates. The image is pinned by its checksum.
const alpineTemplate = `vmType: qemu
arch: x86_64
cpus: 1
memory: 1GiB
disk: 5GiB
images:
- location: "https://dl-cdn.alpinelinux.org/alpine/v3.24/releases/cloud/alpine-3.24.4-x86_64-cloudinit-r0.qcow2"
  arch: x86_64
  digest: "sha512:deaf133ef03ea58fc38abcfe11ec8847d97a7e4b30b9ec5d9df62b945eead7a59638464bd4a421caca6498fe8e4ee5d0c8e21d828c34ec529aecc88ab6f01364"
mounts: []
containerd:
  system: false
  user: false
`

// TestIntegrationLifecycle boots a disposable instance in a temporary LIMA_HOME,
// checks the commands of the application against it and removes it. Changes made
// with the command line must reach the inventory through the polling.
func TestIntegrationLifecycle(t *testing.T) {
	if os.Getenv(lifecycleEnv) != "1" {
		t.Skipf("%s is not 1", lifecycleEnv)
	}
	runner, version := lima.IntegrationRunner(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	instance := disposable{ctx: ctx, runner: runner, client: lima.Client{Runner: runner}, name: "lifecycle"}
	store, tracker := startPolling(t, instance.client, version)

	instance.create(t)
	assertSeen(t, store, "create", only(lima.StateStopped))

	instance.do(t, lima.ActionStart, lima.StateRunning)
	if ok, _ := lima.AtLeast("v"+version, lima.WatchMinimumVersion); ok {
		// Because do() bypasses the tracker, the watch path recognizes the boot.
		op, found := tracker.Operation(instance.name)
		if !found || !op.Recognized || op.Action != lima.ActionStart {
			t.Errorf("recognized start = %+v (%t)", op, found)
		}
	}
	instance.assertGuestSystem(t, "Alpine")
	instance.do(t, lima.ActionRestart, lima.StateRunning)
	assertSeen(t, store, "restart", only(lima.StateRunning))

	instance.do(t, lima.ActionStop, lima.StateStopped)
	assertSeen(t, store, "stop", only(lima.StateStopped))

	instance.commandLine(t, "delete", instance.name)
	assertSeen(t, store, "delete", func(instances []lima.Instance) bool { return len(instances) == 0 })
}

// disposable is the instance created for the test.
type disposable struct {
	ctx    context.Context
	runner lima.ExecRunner
	client lima.Client
	name   string
}

func (d disposable) commandLine(t *testing.T, args ...string) {
	t.Helper()
	if result, err := d.runner.Run(d.ctx, lima.Command{Args: args}); err != nil {
		t.Fatalf("%s: %v\n%s", args[0], err, result.Stderr)
	}
}

func (d disposable) create(t *testing.T) {
	t.Helper()
	template := filepath.Join(t.TempDir(), "alpine.yaml")
	if err := os.WriteFile(template, []byte(alpineTemplate), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// Forced removal is only used to clean up the disposable instance. Lima
		// ignores an instance that no longer exists.
		command := lima.Command{Args: []string{"delete", "--force", d.name}}
		if _, err := d.runner.Run(context.Background(), command); err != nil {
			t.Error(err)
		}
	})
	d.commandLine(t, "create", "--name="+d.name, template)
}

// do performs an action as the application does and checks the resulting state.
func (d disposable) do(t *testing.T, action lima.Action, want lima.State) {
	t.Helper()
	var steps []string
	report := func(step lima.Step) { steps = append(steps, step.Text) }
	if diagnostic, err := d.client.Do(d.ctx, action, d.name, report); err != nil {
		t.Fatalf("%s: %v %+v", action, err, diagnostic)
	}
	text := strings.Join(steps, "; ")
	if action == lima.ActionStop {
		if !strings.Contains(text, "Asking the guest to shut down") ||
			!strings.Contains(text, "Waiting for the instance to shut down") {
			t.Errorf("%s: steps = %q", action, text)
		}
	} else if !strings.Contains(text, "Booting the virtual machine") || !strings.Contains(text, "tep 1 of ") {
		t.Errorf("%s: steps = %q", action, text)
	}
	t.Logf("%s: %s", action, text)
	instances, err := d.client.List(d.ctx)
	if err != nil || !only(want)(instances) {
		t.Fatalf("List() = (%+v, %v), want %s", instances, err, want)
	}
}

// assertGuestSystem checks that a ready guest names its system in time (SC-011).
func (d disposable) assertGuestSystem(t *testing.T, want string) {
	t.Helper()
	start := time.Now()
	system, err := d.client.GuestOS(d.ctx, d.name)
	if err != nil || !strings.Contains(system, want) {
		t.Fatalf("GuestOS() = (%q, %v), want %s", system, err, want)
	}
	// The application asks at the next polling cycle.
	elapsed := time.Since(start) + inventory.PollInterval
	if elapsed > guestSystemLimit {
		t.Errorf("guest system after %v, want %v at most", elapsed, guestSystemLimit)
	}
	t.Logf("guest system: %s, shown within %v", system, elapsed.Round(time.Millisecond))
}

// startPolling keeps a store and recognized operations updated as the
// application does.
func startPolling(t *testing.T, client lima.Client, version string) (*inventory.Store, *inventory.Tracker) {
	t.Helper()
	store := inventory.NewStore(nil)
	tracker := inventory.NewTracker(store, nil, nil, nil)
	phases := inventory.NewPhases()
	ctx, cancel := context.WithCancel(context.Background())
	watchDone := make(chan struct{})
	if ok, _ := lima.AtLeast("v"+version, lima.WatchMinimumVersion); ok {
		go func() {
			defer close(watchDone)
			if err := client.Watch(ctx, phases.Apply); err != nil {
				t.Error(err)
			}
		}()
	} else {
		close(watchDone)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(inventory.PollInterval)
		defer ticker.Stop()
		inventory.Poll(ctx, ticker.C, func(ctx context.Context) {
			inventory.Refresh(ctx, store, client.List)
			snap := store.Snapshot()
			tracker.Reconcile(phases, snap.Instances, snap.Loaded && snap.Err == nil)
		})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		<-watchDone
	})
	return store, tracker
}

func only(state lima.State) func([]lima.Instance) bool {
	return func(instances []lima.Instance) bool { return len(instances) == 1 && instances[0].State == state }
}

// assertSeen waits, from the end of a command, until the inventory shows its
// effect.
func assertSeen(t *testing.T, store *inventory.Store, change string, shown func([]lima.Instance) bool) {
	t.Helper()
	start := time.Now()
	for {
		snapshot := store.Snapshot()
		if snapshot.Loaded && snapshot.Err == nil && shown(snapshot.Instances) {
			t.Logf("%s seen after %v", change, time.Since(start).Round(time.Millisecond))
			return
		}
		if time.Since(start) > externalChangeLimit {
			t.Fatalf("%s not seen after %v: %+v", change, externalChangeLimit, snapshot)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
