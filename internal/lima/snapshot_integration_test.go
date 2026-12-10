//go:build integration

package lima

import (
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// TestIntegrationSnapshot checks, on both Lima releases, the snapshots of a
// stopped instance: creating, listing, applying and deleting them, and that a
// missing one is reported as a failure (013 SC-001, SC-003).
func TestIntegrationSnapshot(t *testing.T) {
	// Snapshots are a feature of QEMU and of its QCOW2 disks.
	requireQEMU(t)
	runner, _ := integrationRunner(t)
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	// An empty QCOW2 image: Lima 2.3.0 refuses snapshots of raw disks.
	template := sharingTemplateFor(t, qcowImage(t), "qemu")

	const name = "snapshotted"
	mustRun(t, runner, "create", "--name="+name, "--cpus=1", "--memory=1", "--disk=5", "--", template)
	assertSnapshots(t, client, name, nil)

	change := func(action Action, tag string) error {
		_, err := client.Snapshot(t.Context(), SnapshotRequest{Name: name, Action: action, Tag: tag}, nil)
		return err
	}
	for _, tag := range []string{"first", "second.v2"} {
		if err := change(ActionSnapshotCreate, tag); err != nil {
			t.Fatalf("create %s = %v", tag, err)
		}
	}
	assertSnapshots(t, client, name, []string{"first", "second.v2"})

	if err := change(ActionSnapshotApply, "first"); err != nil {
		t.Errorf("apply = %v", err)
	}
	var structured *Error
	for _, action := range []Action{ActionSnapshotApply, ActionSnapshotDelete} {
		if err := change(action, "missing"); !errors.As(err, &structured) {
			t.Errorf("%s of a missing snapshot succeeded: %v", action, err)
		}
	}
	if err := change(ActionSnapshotDelete, "first"); err != nil {
		t.Errorf("delete = %v", err)
	}
	assertSnapshots(t, client, name, []string{"second.v2"})

	if got := listSingle(t, client); got.State != StateStopped {
		t.Errorf("state = %s", got.State)
	}
}

func assertSnapshots(t *testing.T, client Client, name string, want []string) {
	t.Helper()
	got, err := client.Snapshots(t.Context(), name)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Snapshots() = (%q, %v), want %q", got, err, want)
	}
}

// qcowImage writes an empty QCOW2 image of 1 MiB.
func qcowImage(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image.qcow2")
	command := exec.CommandContext(t.Context(), "qemu-img", "create", "-q", "-f", "qcow2", path, "1M") //nolint:gosec // fixed program, path from t.TempDir
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("qemu-img: %v: %s", err, output)
	}
	return path
}
