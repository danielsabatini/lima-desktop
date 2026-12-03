//go:build integration

package lima

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestIntegrationDisks checks, on both Lima releases, the whole life of a disk
// and its attachment to a stopped instance (017 SC-001).
func TestIntegrationDisks(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}

	disks, err := client.Disks(t.Context())
	if err != nil || len(disks) != 0 {
		t.Fatalf("Disks() without disks = (%v, %v)", disks, err)
	}

	do := func(action Action, name string, size int) error {
		_, err := client.Disk(t.Context(), DiskRequest{Name: name, Action: action, SizeGiB: size}, nil)
		return err
	}
	for _, name := range []string{"data", "logs"} {
		if err := do(ActionCreate, name, 1); err != nil {
			t.Fatalf("create %s = %v", name, err)
		}
	}
	var structured *Error
	if err := do(ActionCreate, "data", 1); !errors.As(err, &structured) {
		t.Errorf("creating an existing disk succeeded: %v", err)
	}
	assertDisk(t, client, "data", func(d Disk) bool { return d.Size == 1<<30 && !d.Locked() && d.Format != "" })

	if err := do(ActionDiskResize, "data", 3); err != nil {
		t.Fatalf("resize = %v", err)
	}
	assertDisk(t, client, "data", func(d Disk) bool { return d.Size == 3<<30 })
	// Lima refuses to shrink a disk.
	if err := do(ActionDiskResize, "data", 2); !errors.As(err, &structured) {
		t.Errorf("shrinking succeeded: %v", err)
	}

	createInstance(t, runner, "vm")
	attachAndDetach(t, client, runner)

	if err := do(ActionDelete, "logs", 0); err != nil {
		t.Fatalf("delete = %v", err)
	}
	if disks, err := client.Disks(t.Context()); err != nil || len(disks) != 1 || disks[0].Name != "data" {
		t.Errorf("Disks() after the deletion = (%v, %v)", disks, err)
	}
}

// attachAndDetach changes additionalDisks of a stopped instance and checks that
// the entries written outside the application keep their options.
func attachAndDetach(t *testing.T, client Client, runner ExecRunner) {
	t.Helper()
	edit := func(request EditRequest) {
		t.Helper()
		request.Name = "vm"
		if _, err := client.Edit(t.Context(), request, nil); err != nil {
			t.Fatalf("Edit(%+v) = %v", request, err)
		}
	}
	attached := func() []AdditionalDisk {
		t.Helper()
		return listSingle(t, client).AdditionalDisks
	}

	// An entry with options, as written by hand. Lima 2.0.0 does not report the
	// mount point in the listing, so the options are checked in the file.
	mustRun(t, runner, "edit", "--tty=false", "--set",
		`.additionalDisks = [{"name": "logs", "format": false, "fsType": "xfs", "mountPoint": "/srv/logs"}]`, "--", "vm")

	edit(EditRequest{AttachDisks: []string{"data"}})
	if got := attached(); len(got) != 2 || got[0].Name != "logs" || got[1].Name != "data" {
		t.Fatalf("after attach = %+v", got)
	}
	assertOptionsKept(t, "vm")

	edit(EditRequest{NewName: "", DetachDisks: []string{"data"}})
	if got := attached(); len(got) != 1 || got[0].Name != "logs" {
		t.Fatalf("after detach = %+v", got)
	}
	assertOptionsKept(t, "vm")

	// Renaming and attaching in one command.
	edit(EditRequest{NewName: "vm2", AttachDisks: []string{"data"}})
	if instance := listSingle(t, client); instance.Name != "vm2" || len(instance.AdditionalDisks) != 2 {
		t.Fatalf("after rename = %+v", instance)
	}
	if _, err := client.Edit(t.Context(), EditRequest{Name: "vm2", DetachDisks: []string{"data", "logs"}}, nil); err != nil {
		t.Fatalf("detach all = %v", err)
	}
	if got := listSingle(t, client).AdditionalDisks; len(got) != 0 {
		t.Errorf("after detaching all = %+v", got)
	}
}

// assertOptionsKept reads the configuration of the instance and checks that the
// options of the disk that nobody touched are still there.
func assertOptionsKept(t *testing.T, instance string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(os.Getenv("LIMA_HOME"), instance, "lima.yaml")) //nolint:gosec // path built from the isolated LIMA_HOME
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"fsType: xfs", "mountPoint: /srv/logs"} {
		if !strings.Contains(strings.ReplaceAll(string(data), `"`, ""), want) {
			t.Errorf("lima.yaml lost %q:\n%s", want, data)
		}
	}
}

func assertDisk(t *testing.T, client Client, name string, ok func(Disk) bool) {
	t.Helper()
	disks, err := client.Disks(t.Context())
	if err != nil {
		t.Fatalf("Disks() = %v", err)
	}
	index := slices.IndexFunc(disks, func(d Disk) bool { return d.Name == name })
	if index < 0 || !ok(disks[index]) {
		t.Fatalf("disk %s in %+v", name, disks)
	}
}
