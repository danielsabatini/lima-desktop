//go:build integration

package lima

import (
	"errors"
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
