//go:build integration

package lima

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
)

// TestIntegrationEdit checks editing resources and home sharing on both Lima
// releases, including preserving custom mounts when sharing is untouched
// (SC-001, SC-002).
func TestIntegrationEdit(t *testing.T) {
	runner, _ := integrationRunner(t)
	// Lima can write a rejected configuration to its working directory.
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	ctx := context.Background()
	customDir := t.TempDir()
	image := emptyImage(t)
	template := sharingTemplate(t, image)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	client.Redactor = NewRedactor(home, "")

	const name = "editable"
	mustRun(t, runner, "create", "--name="+name, "--cpus=1", "--memory=1", "--disk=5",
		"--mount="+customDir+":w", "--", template)

	before, err := client.List(ctx)
	if err != nil || len(before) != 1 || len(before[0].Mounts) == 0 {
		t.Fatalf("before List() = (%+v, %v)", before, err)
	}

	cpus, mem, disk := 2, 2, 7
	// Editing resources without changing ShareHome preserves the custom mount.
	if diag, err := client.Edit(ctx, EditRequest{
		Name: name, CPUs: &cpus, MemoryGiB: &mem, DiskGiB: &disk,
	}, nil); err != nil {
		t.Fatalf("Edit(resources) = %v %+v", err, diag)
	}

	instances, err := client.List(ctx)
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	got := instances[0]
	if got.Resources.CPUs == nil || *got.Resources.CPUs != 2 ||
		got.Resources.Memory == nil || *got.Resources.Memory != 2<<30 ||
		got.Resources.Disk == nil || *got.Resources.Disk != 7<<30 {
		t.Errorf("resources = %+v", got.Resources)
	}
	if !got.MountsKnown || !slices.Equal(got.Mounts, before[0].Mounts) {
		t.Errorf("custom mounts were not preserved: got %t %+v, want %+v", got.MountsKnown, got.Mounts, before[0].Mounts)
	}

	// Changing ShareHome replaces mounts with read-only home, and then none.
	share := true
	if _, err := client.Edit(ctx, EditRequest{Name: name, ShareHome: &share, Home: home}, nil); err != nil {
		t.Fatalf("Edit(share) = %v", err)
	}
	instances, err = client.List(ctx)
	if err != nil || len(instances) != 1 || !instances[0].MountsKnown ||
		len(instances[0].Mounts) != 1 || instances[0].Mounts[0].Location != "~" ||
		instances[0].Mounts[0].Writable {
		t.Fatalf("shared mounts = %+v, err = %v", instances, err)
	}

	share = false
	if _, err := client.Edit(ctx, EditRequest{Name: name, ShareHome: &share}, nil); err != nil {
		t.Fatalf("Edit(unshare) = %v", err)
	}
	instances, err = client.List(ctx)
	if err != nil || len(instances) != 1 || !instances[0].MountsKnown || len(instances[0].Mounts) != 0 {
		t.Fatalf("cleared mounts = %+v, err = %v", instances, err)
	}

	// Shrinking the disk is rejected by Lima.
	smaller := 6
	var structured *Error
	if _, err := client.Edit(ctx, EditRequest{Name: name, DiskGiB: &smaller}, nil); !errors.As(err, &structured) {
		t.Errorf("shrinking disk succeeded: %v", err)
	}
}
