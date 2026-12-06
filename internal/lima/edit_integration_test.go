//go:build integration

package lima

import (
	"errors"
	"os"
	"slices"
	"testing"
)

// TestIntegrationEdit checks editing resources, home sharing and renaming on
// both Lima releases, including preserving custom mounts when sharing is
// untouched (006 SC-001/SC-002; 011 SC-001).
func TestIntegrationEdit(t *testing.T) {
	runner, _ := integrationRunner(t)
	// Lima can write a rejected configuration to its working directory.
	t.Chdir(t.TempDir())
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	client := Client{Runner: runner, Redactor: NewRedactor(home, "")}
	customDir := t.TempDir()
	template := sharingTemplate(t, emptyImage(t))

	const name = "editable"
	mustRun(t, runner, "create", "--name="+name, "--cpus=1", "--memory=1", "--disk=5",
		"--mount="+customDir+":w", "--", template)

	before := listSingle(t, client)
	if len(before.Mounts) == 0 {
		t.Fatalf("expected initial custom mounts, got %+v", before)
	}

	cpus, mem, disk := 2, 2, 7
	if diag, err := client.Edit(t.Context(), EditRequest{
		Name: name, CPUs: &cpus, MemoryGiB: &mem, DiskGiB: &disk,
	}, nil); err != nil {
		t.Fatalf("Edit(resources) = %v %+v", err, diag)
	}
	got := listSingle(t, client)
	if got.Resources.CPUs == nil || *got.Resources.CPUs != 2 ||
		got.Resources.Memory == nil || *got.Resources.Memory != 2<<30 ||
		got.Resources.Disk == nil || *got.Resources.Disk != 7<<30 {
		t.Errorf("resources = %+v", got.Resources)
	}
	if !got.MountsKnown || !slices.Equal(got.Mounts, before.Mounts) {
		t.Errorf("custom mounts were not preserved: got %t %+v, want %+v", got.MountsKnown, got.Mounts, before.Mounts)
	}

	assertIntegrationMounts(t, client, name, home)

	smaller := 6
	var structured *Error
	if _, err := client.Edit(t.Context(), EditRequest{Name: name, DiskGiB: &smaller}, nil); !errors.As(err, &structured) {
		t.Errorf("shrinking disk succeeded: %v", err)
	}

	assertIntegrationRename(t, client, name)
}

func listSingle(t *testing.T, client Client) Instance {
	t.Helper()
	instances, err := client.List(t.Context())
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	return instances[0]
}

func assertIntegrationMounts(t *testing.T, client Client, name, home string) {
	t.Helper()
	share := true
	if _, err := client.Edit(t.Context(), EditRequest{Name: name, ShareHome: &share, Home: home}, nil); err != nil {
		t.Fatalf("Edit(share) = %v", err)
	}
	got := listSingle(t, client)
	if !got.MountsKnown || len(got.Mounts) != 1 || got.Mounts[0] != (Mount{Location: "~"}) {
		t.Fatalf("shared mounts = %+v", got)
	}

	share = false
	if _, err := client.Edit(t.Context(), EditRequest{Name: name, ShareHome: &share}, nil); err != nil {
		t.Fatalf("Edit(unshare) = %v", err)
	}
	got = listSingle(t, client)
	if !got.MountsKnown || len(got.Mounts) != 0 {
		t.Fatalf("cleared mounts = %+v", got)
	}
}

func assertIntegrationRename(t *testing.T, client Client, name string) {
	t.Helper()
	const renamed = "renamed-vm"
	moreCPUs := 3
	if diag, err := client.Edit(t.Context(), EditRequest{Name: name, NewName: renamed, CPUs: &moreCPUs}, nil); err != nil {
		t.Fatalf("Edit(rename+cpus) = %v %+v", err, diag)
	}
	got := listSingle(t, client)
	if got.Name != renamed || got.Resources.CPUs == nil || *got.Resources.CPUs != 3 {
		t.Fatalf("after rename+cpus: %+v", got)
	}

	const finalName = "final-vm"
	if diag, err := client.Edit(t.Context(), EditRequest{Name: renamed, NewName: finalName}, nil); err != nil {
		t.Fatalf("Edit(rename only) = %v %+v", err, diag)
	}
	got = listSingle(t, client)
	if got.Name != finalName || got.Resources.CPUs == nil || *got.Resources.CPUs != 3 {
		t.Fatalf("after rename only: %+v", got)
	}
}
