//go:build integration

package lima

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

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
