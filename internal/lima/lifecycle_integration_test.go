//go:build integration

package lima

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// lifecycleEnv enables the tests that boot a virtual machine. They download a
// system image and take about a minute for each Lima release.
const lifecycleEnv = "LIMA_DESKTOP_IT_LIFECYCLE"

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
// checks the commands of the application against it and removes it.
func TestIntegrationLifecycle(t *testing.T) {
	if os.Getenv(lifecycleEnv) != "1" {
		t.Skipf("%s is not 1", lifecycleEnv)
	}
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	const name = "lifecycle"
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()

	template := filepath.Join(t.TempDir(), "alpine.yaml")
	if err := os.WriteFile(template, []byte(alpineTemplate), 0o600); err != nil {
		t.Fatal(err)
	}
	if result, err := runner.Run(ctx, Command{Args: []string{"create", "--name=" + name, template}}); err != nil {
		t.Fatalf("create: %v\n%s", err, result.Stderr)
	}
	t.Cleanup(func() {
		// Forced removal is only used to clean up the disposable instance.
		if _, err := runner.Run(context.Background(), Command{Args: []string{"delete", "--force", name}}); err != nil {
			t.Error(err)
		}
	})

	assertState := func(want State) {
		t.Helper()
		instances, err := client.List(ctx)
		if err != nil || len(instances) != 1 || instances[0].State != want {
			t.Fatalf("List() = (%+v, %v), want %s", instances, err, want)
		}
	}
	do := func(action Action, want State) {
		t.Helper()
		if diagnostic, err := client.Do(ctx, action, name); err != nil {
			t.Fatalf("%s: %v %+v", action, err, diagnostic)
		}
		assertState(want)
	}

	do(ActionStart, StateRunning)
	system, err := client.GuestOS(ctx, name)
	if err != nil || !strings.Contains(system, "Alpine") {
		t.Fatalf("GuestOS() = (%q, %v), want Alpine", system, err)
	}
	t.Logf("guest system: %s", system)
	do(ActionRestart, StateRunning)
	do(ActionStop, StateStopped)
}
