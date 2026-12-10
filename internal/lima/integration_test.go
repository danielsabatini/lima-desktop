//go:build integration

package lima

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"lima-desktop/internal/platform"
)

// These tests run a real limactl against a temporary LIMA_HOME, so they never
// touch the instances of the user. "make test-integration" runs them once for
// the oldest and once for the newest supported Lima release.

// integrationVersionEnv names the Lima release under test. It is required, so
// that these tests never pick up a limactl by accident.
const integrationVersionEnv = "LIMA_DESKTOP_IT_VERSION"

// defaultVMType is the driver that Lima picks when a template names none.
func defaultVMType() string {
	if runtime.GOOS == "darwin" {
		return "vz"
	}
	return "qemu"
}

// requireQEMU skips a test that needs QEMU, with the reason, when it is not
// installed. The application does not need QEMU on a Mac; only these tests do.
func requireQEMU(t *testing.T) {
	t.Helper()
	program, ok := platform.QEMUBinary(runtime.GOARCH, os.Getenv)
	if !ok {
		t.Skipf("QEMU does not support the architecture %s", runtime.GOARCH)
	}
	for _, needed := range []string{program, "qemu-img"} {
		if _, err := exec.LookPath(needed); err != nil {
			t.Skipf("%s is not installed; install QEMU to run this test", needed)
		}
	}
}

// shortTempBase is where the Lima home of a test is created. A Unix socket path
// is limited to 104 characters on macOS, and Lima puts ssh.sock.<number> inside
// the directory of each instance; the temporary directory of macOS
// (/var/folders/xx/.../T) already takes half of that, so /tmp is used there.
func shortTempBase() string {
	if runtime.GOOS == "darwin" {
		return "/tmp"
	}
	return ""
}

// integrationRunner prepares an isolated Lima and returns a runner for it.
func integrationRunner(t *testing.T) (ExecRunner, string) {
	t.Helper()
	version := os.Getenv(integrationVersionEnv)
	if version == "" {
		t.Skipf("%s is not set; run make test-integration", integrationVersionEnv)
	}

	// Lima limits the length of LIMA_HOME because of its socket paths, and the
	// directories of t.TempDir can be too long.
	home, err := os.MkdirTemp(shortTempBase(), "lima-it")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(home); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("LIMA_HOME", home)

	path, err := Locate()
	if err != nil {
		t.Fatalf("Locate() error = %v", err)
	}
	return ExecRunner{Path: path}, version
}

func run(t *testing.T, runner ExecRunner, args ...string) (Result, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return runner.Run(ctx, Command{Args: args})
}

func mustRun(t *testing.T, runner ExecRunner, args ...string) Result {
	t.Helper()
	result, err := run(t, runner, args...)
	if err != nil {
		t.Fatalf("limactl %v: %v\n%s", args, err, result.Stderr)
	}
	return result
}

// createInstance creates a stopped instance from an empty local image, so that
// nothing is downloaded. It cannot be started.
func createInstance(t *testing.T, runner ExecRunner, name string) {
	t.Helper()
	dir := t.TempDir()
	image := filepath.Join(dir, "image.raw")
	if err := os.WriteFile(image, make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	template := filepath.Join(dir, "template.yaml")
	// No vmType: the instance uses the default driver of the computer, which is
	// vz on a Mac and QEMU on Linux, so that nothing but Lima is needed to make it.
	content := fmt.Sprintf(`minimumLimaVersion: %q
cpus: 1
memory: 512MiB
disk: 1GiB
images:
- location: %q
mounts: []
containerd:
  system: false
  user: false
`, MinimumVersion, image)
	if err := os.WriteFile(template, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, runner, "create", "--name="+name, template)
}

// listInstances decodes the output of "list --json", one object per line.
func listInstances(t *testing.T, runner ExecRunner) []map[string]any {
	t.Helper()
	var instances []map[string]any
	for line := range strings.Lines(string(mustRun(t, runner, "list", "--json").Stdout)) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var instance map[string]any
		if err := json.Unmarshal([]byte(line), &instance); err != nil {
			t.Fatalf("invalid line in list output: %v", err)
		}
		instances = append(instances, instance)
	}
	return instances
}

func TestIntegrationInfo(t *testing.T) {
	runner, version := integrationRunner(t)

	var info map[string]any
	if err := json.Unmarshal(mustRun(t, runner, "info").Stdout, &info); err != nil {
		t.Fatalf("invalid info output: %v", err)
	}

	if got := info["version"]; got != "v"+version {
		t.Errorf("version = %v, want v%s", got, version)
	}
	// /tmp and /var are links on macOS, and Lima reports the resolved path.
	want, err := filepath.EvalSymlinks(os.Getenv("LIMA_HOME"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := info["limaHome"].(string); got != want {
		t.Errorf("limaHome = %v, want the temporary directory %s", got, want)
	}
	for _, field := range []string{"vmTypes", "hostOS", "hostArch"} {
		if _, ok := info[field]; !ok {
			t.Errorf("info has no field %q", field)
		}
	}
}

func TestIntegrationListWithoutInstances(t *testing.T) {
	runner, _ := integrationRunner(t)

	if got := listInstances(t, runner); len(got) != 0 {
		t.Errorf("instances = %d, want none", len(got))
	}
}

// TestIntegrationClient checks the typed decoding against the real output.
func TestIntegrationClient(t *testing.T) {
	runner, version := integrationRunner(t)
	client := Client{Runner: runner}
	createInstance(t, runner, "typed")

	info, err := client.Info(context.Background())
	if err != nil || info.Version != "v"+version {
		t.Fatalf("Info() = (%+v, %v)", info, err)
	}
	instances, err := client.List(context.Background())
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	got := instances[0]
	if got.Name != "typed" || got.State != StateStopped || got.RequiresNewerLima(info.Version) {
		t.Errorf("instance = %+v", got)
	}
	if got.Resources.CPUs == nil || *got.Resources.CPUs != 1 {
		t.Errorf("resources = %+v", got.Resources)
	}
}

// manyInstances is the size of the large inventory of SC-002.
const manyInstances = 20

// TestIntegrationManyInstances checks that every instance of a large inventory is
// decoded as Lima reports it (SC-002).
func TestIntegrationManyInstances(t *testing.T) {
	runner, _ := integrationRunner(t)
	for i := range manyInstances {
		createInstance(t, runner, fmt.Sprintf("many-%02d", i))
	}

	start := time.Now()
	instances, err := Client{Runner: runner}.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	t.Logf("%d instances listed in %v", len(instances), time.Since(start).Round(time.Millisecond))

	reported := map[string]map[string]any{}
	for _, raw := range listInstances(t, runner) {
		name, _ := raw["name"].(string)
		reported[name] = raw
	}
	if len(instances) != manyInstances || len(reported) != manyInstances {
		t.Fatalf("instances = %d, reported = %d, want %d", len(instances), len(reported), manyInstances)
	}
	for _, instance := range instances {
		assertMatches(t, instance, reported[instance.Name])
	}
}

// assertMatches compares the name, state and allocated resources of an instance
// with the output of Lima.
func assertMatches(t *testing.T, instance Instance, raw map[string]any) {
	t.Helper()
	resources := instance.Resources
	if resources.CPUs == nil || resources.Memory == nil || resources.Disk == nil {
		t.Errorf("%s: missing resources", instance.Name)
		return
	}
	got := []any{instance.Name, string(instance.State), float64(*resources.CPUs),
		float64(*resources.Memory), float64(*resources.Disk)}
	want := []any{raw["name"], raw["status"], raw["cpus"], raw["memory"], raw["disk"]}
	if !slices.Equal(got, want) {
		t.Errorf("instance = %v, Lima reports %v", got, want)
	}
}

// assertGuestQueryDoesNotStart checks that asking a stopped instance for its
// system fails and leaves it stopped.
func assertGuestQueryDoesNotStart(t *testing.T, runner ExecRunner, name string) {
	t.Helper()
	if system, err := (Client{Runner: runner}).GuestOS(context.Background(), name); err == nil {
		t.Errorf("GuestOS() of a stopped instance = %q, want a failure", system)
	}
	after := listInstances(t, runner)[0]
	if after["status"] != "Stopped" {
		t.Errorf("status = %v after asking for the guest system", after["status"])
	}
	if config, _ := after["config"].(map[string]any); config["os"] != "Linux" {
		t.Errorf("config.os = %v", config["os"])
	}
}

// TestIntegrationInstance checks the fields and the rules the application
// relies on, as documented in contracts/limactl.md.
func TestIntegrationInstance(t *testing.T) {
	runner, _ := integrationRunner(t)
	const name = "contract"
	createInstance(t, runner, name)

	instances := listInstances(t, runner)
	if len(instances) != 1 {
		t.Fatalf("instances = %d, want 1", len(instances))
	}
	instance := instances[0]
	for field, want := range map[string]any{
		"name":      name,
		"status":    "Stopped",
		"vmType":    defaultVMType(),
		"cpus":      float64(1),
		"memory":    float64(512 << 20),
		"disk":      float64(1 << 30),
		"protected": false,
	} {
		if got := instance[field]; got != want {
			t.Errorf("%s = %v, want %v", field, got, want)
		}
	}
	for _, field := range []string{"dir", "arch"} {
		if value, _ := instance[field].(string); value == "" {
			t.Errorf("list has no field %q", field)
		}
	}
	config, _ := instance["config"].(map[string]any)
	if got := config["minimumLimaVersion"]; got != MinimumVersion {
		t.Errorf("config.minimumLimaVersion = %v, want %s", got, MinimumVersion)
	}

	var exitErr *ExitError
	diagnostic, err := Client{Runner: runner}.Do(context.Background(), ActionStop, name, nil)
	if !errors.As(err, &exitErr) || diagnostic.ExitCode == 0 || len(diagnostic.Messages) == 0 {
		t.Errorf("stop of a stopped instance: error = %v, diagnostic = %+v, want a failure", err, diagnostic)
	}

	assertGuestQueryDoesNotStart(t, runner, name)

	mustRun(t, runner, "protect", "--", name)
	if got := listInstances(t, runner)[0]["protected"]; got != true {
		t.Errorf("protected = %v after protect", got)
	}
	result, err := run(t, runner, "delete", "--", name)
	if !errors.As(err, &exitErr) {
		t.Fatalf("delete of a protected instance: error = %v, want a failure", err)
	}
	// Releases quote names differently, so only the stable part is compared.
	messages := strings.Join(StderrMessages(result.Stderr), "\n")
	if !strings.Contains(messages, "instance is protected to prohibit accidental removal") {
		t.Errorf("messages = %q, want the protection refusal", messages)
	}

	client := Client{Runner: runner}
	if _, err := client.Do(context.Background(), ActionDelete, name, nil); !errors.As(err, &exitErr) {
		t.Errorf("Do(Delete) of a protected instance: error = %v", err)
	}

	mustRun(t, runner, "unprotect", "--", name)
	if _, err := client.Do(context.Background(), ActionDelete, name, nil); err != nil {
		t.Errorf("Do(Delete) error = %v", err)
	}
	if got := listInstances(t, runner); len(got) != 0 {
		t.Errorf("instances = %d after delete, want none", len(got))
	}
}
