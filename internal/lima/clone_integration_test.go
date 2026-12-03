//go:build integration

package lima

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIntegrationCloneAdditionalDisks(t *testing.T) {
	runner, version := integrationRunner(t)
	if supported, err := AtLeast(version, "2.3.0"); err != nil || !supported {
		t.Skip("clone with additional disks requires Lima 2.3.0")
	}
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	createInstance(t, runner, "original")
	mustRun(t, runner, "disk", "create", "--size=1GiB", "--", "data")
	raw := filepath.Join(t.TempDir(), "payload.raw")
	payload := make([]byte, 1<<20)
	copy(payload[4096:], "data from the original instance")
	if err := os.WriteFile(raw, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, runner, "disk", "import", "--", "opts", raw)
	mustRun(t, runner, "edit", "--set",
		`.additionalDisks = ["data", {"name":"opts","format":false,"mount":false,"mountPoint":"/srv/with space"}]`, "--", "original")
	before := listSingle(t, client)
	disksDir := filepath.Join(filepath.Dir(before.Dir), "_disks")
	digest := func(name string) [32]byte {
		t.Helper()
		//nolint:gosec // G304: disks are created in the isolated integration home.
		content, err := os.ReadFile(filepath.Join(disksDir, name, diskFile))
		if err != nil {
			t.Fatal(err)
		}
		return sha256.Sum256(content)
	}
	originalData, originalOpts := digest("data"), digest("opts")
	request := CloneRequest{Name: "original", NewName: "replica", DisksDir: disksDir, Disks: []DiskCopy{
		{Source: "data", Target: "data-replica", MountPoint: "/mnt/lima-data"},
		{Source: "opts", Target: "opts-replica", MountPoint: "/srv/with space"},
	}}
	if diagnostic, err := client.Clone(t.Context(), request, nil); err != nil {
		t.Fatalf("Clone() = %v %+v", err, diagnostic)
	}
	instances, err := client.List(t.Context())
	if err != nil || len(instances) != 2 {
		t.Fatalf("List() = (%v, %v)", instances, err)
	}
	if !slices.Equal(instances[0].AdditionalDisks, before.AdditionalDisks) {
		t.Errorf("the original's disks changed: %v", instances[0].AdditionalDisks)
	}
	want := []AdditionalDisk{
		{Name: "data-replica", MountPoint: "/mnt/lima-data"},
		{Name: "opts-replica", MountPoint: "/srv/with space", NotMounted: true},
	}
	if !slices.Equal(instances[1].AdditionalDisks, want) {
		t.Errorf("copy disks = %v, want %v", instances[1].AdditionalDisks, want)
	}
	if digest("data") != originalData || digest("data-replica") != originalData ||
		originalOpts != sha256.Sum256(payload) || digest("opts") != originalOpts || digest("opts-replica") != originalOpts {
		t.Error("a disk was modified or not copied byte for byte")
	}
	copy(payload[4096:], "changed only in the replica")
	if err := os.WriteFile(filepath.Join(disksDir, "opts-replica", diskFile), payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if digest("opts") != originalOpts {
		t.Error("changing the copy changed the original disk")
	}
}

// TestIntegrationClone checks, on both Lima releases, that a protected source is
// copied without changing it and that the copy is stopped, unprotected and has
// the same resources (012 SC-001).
func TestIntegrationClone(t *testing.T) {
	runner, _ := integrationRunner(t)
	// Lima can write a rejected configuration to its working directory.
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	template := sharingTemplate(t, emptyImage(t))

	const source, copied = "original", "original-copy"
	mustRun(t, runner, "create", "--name="+source, "--cpus=1", "--memory=1", "--disk=5", "--", template)
	mustRun(t, runner, "protect", "--", source)
	before := listSingle(t, client)

	request := CloneRequest{Name: source, NewName: copied}
	if diagnostic, err := client.Clone(t.Context(), request, nil); err != nil {
		t.Fatalf("Clone() = %v %+v", err, diagnostic)
	}
	assertIntegrationCopy(t, client, before, copied)

	var structured *Error
	if _, err := client.Clone(t.Context(), request, nil); !errors.As(err, &structured) {
		t.Errorf("cloning onto an existing name succeeded: %v", err)
	}
}

func assertIntegrationCopy(t *testing.T, client Client, before Instance, copied string) {
	t.Helper()
	instances, err := client.List(t.Context())
	if err != nil || len(instances) != 2 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	found := map[string]Instance{}
	for _, instance := range instances {
		found[instance.Name] = instance
	}
	source, replica := found[before.Name], found[copied]
	if !source.Protected || source.State != StateStopped {
		t.Errorf("source changed: %+v", source)
	}
	if replica.Protected || replica.State != StateStopped {
		t.Errorf("copy = %+v", replica)
	}
	for name, pair := range map[string][2]any{
		"cpus":   {*before.Resources.CPUs, *replica.Resources.CPUs},
		"memory": {*before.Resources.Memory, *replica.Resources.Memory},
		"disk":   {*before.Resources.Disk, *replica.Resources.Disk},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s: source %v, copy %v", name, pair[0], pair[1])
		}
	}
}

// TestIntegrationCloneReset checks, on both Lima releases, that the copy gets
// the reset script unchanged and loses only its own pinned host key
// (012 FR-014, FR-015).
func TestIntegrationCloneReset(t *testing.T) {
	runner, _ := integrationRunner(t)
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	template := sharingTemplate(t, emptyImage(t))

	const source, copied = "original", "original-copy"
	mustRun(t, runner, "create", "--name="+source, "--cpus=1", "--memory=1", "--disk=5", "--", template)
	dir := listSingle(t, client).Dir
	pinned := filepath.Join(dir, pinnedHostKeyFile)
	if err := os.WriteFile(pinned, []byte("pinned"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := readInstanceFile(t, dir, "lima.yaml")

	copyDir := filepath.Join(filepath.Dir(dir), copied)
	request := CloneRequest{Name: source, NewName: copied, ResetToken: "0123456789abcdef", CopyDir: copyDir}
	if diagnostic, err := client.Clone(t.Context(), request, nil); err != nil {
		t.Fatalf("Clone() = %v %+v", err, diagnostic)
	}

	if _, err := os.Lstat(filepath.Join(copyDir, pinnedHostKeyFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the copy kept the pinned key: %v", err)
	}
	if readInstanceFile(t, dir, pinnedHostKeyFile) != "pinned" || readInstanceFile(t, dir, "lima.yaml") != before {
		t.Error("the source changed")
	}
	want := strings.Replace(resetScript, "@TOKEN@", request.ResetToken, 1)
	if got := bootScripts(t, runner, copied); !slices.Equal(got, []string{want}) {
		t.Errorf("boot scripts of the copy = %q", got)
	}
}

func readInstanceFile(t *testing.T, dir, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // a file of the temporary LIMA_HOME of the test
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// bootScripts returns the boot provisioning scripts that Lima reports.
func bootScripts(t *testing.T, runner ExecRunner, name string) []string {
	t.Helper()
	var scripts []string
	for _, instance := range listInstances(t, runner) {
		if instance["name"] != name {
			continue
		}
		config, _ := instance["config"].(map[string]any)
		provision, _ := config["provision"].([]any)
		for _, item := range provision {
			entry, _ := item.(map[string]any)
			if script, ok := entry["script"].(string); ok && entry["mode"] == "boot" {
				scripts = append(scripts, script)
			}
		}
	}
	return scripts
}
