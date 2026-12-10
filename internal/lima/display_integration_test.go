//go:build integration

package lima

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestIntegrationDisplay checks, on both Lima releases, that the display can be
// turned on and off with edit and with rename, and that the listing reports it
// (015 SC-001). The VNC session of a running instance is checked by hand on a
// real guest: see validation.md.
func TestIntegrationDisplay(t *testing.T) {
	// VNC is a feature of QEMU.
	requireQEMU(t)
	runner, _ := integrationRunner(t)
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	template := sharingTemplateFor(t, qcowImage(t), "qemu")

	const name = "screen"
	mustRun(t, runner, "create", "--name="+name, "--cpus=1", "--memory=1", "--disk=5", "--", template)
	if got := listSingle(t, client); got.Display != "none" || got.DisplayActive {
		t.Fatalf("a new instance reports display %q, active %t", got.Display, got.DisplayActive)
	}

	edit := func(request EditRequest) {
		t.Helper()
		if diagnostic, err := client.Edit(t.Context(), request, nil); err != nil {
			t.Fatalf("Edit(%+v) = %v %+v", request, err, diagnostic)
		}
	}
	edit(EditRequest{Name: name, Display: "vnc"})
	got := listSingle(t, client)
	if got.Display != "vnc" || got.DisplayActive {
		t.Errorf("after turning it on: display %q, active %t", got.Display, got.DisplayActive)
	}
	edit(EditRequest{Name: name, Display: "none"})
	if got := listSingle(t, client); got.Display != "none" {
		t.Errorf("after turning it off: display %q", got.Display)
	}

	// Together with a new name, in the same command.
	edit(EditRequest{Name: name, NewName: "screen-gui", Display: "vnc"})
	if got := listSingle(t, client); got.Name != "screen-gui" || got.Display != "vnc" {
		t.Errorf("after rename: %+v", got)
	}
	// The files of a running instance are not there.
	if _, err := ReadDisplaySession(listSingle(t, client).Dir); err == nil {
		t.Error("a stopped instance offers a display session")
	}

	var structured *Error
	if _, err := client.Edit(t.Context(), EditRequest{Name: "screen-gui", Display: "gtk"}, nil); !errors.As(err, &structured) {
		t.Errorf("an unsupported display was accepted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(listSingle(t, client).Dir, "vncpassword")); err == nil {
		t.Error("a password file exists for a stopped instance")
	}
}

// TestIntegrationDisplayVZ checks, on both Lima releases, that the window of the
// vz driver can be turned on and off with edit, and that the listing reports it.
// Lima opens that window itself when the instance starts, which is checked by
// hand on a real guest: see validation.md of 036-macos-support.
func TestIntegrationDisplayVZ(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the vz driver exists on macOS only")
	}
	runner, _ := integrationRunner(t)
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	// No driver in the template: the default one of a Mac is vz.
	template := sharingTemplate(t, rawImage(t))

	const name = "window"
	mustRun(t, runner, "create", "--name="+name, "--cpus=1", "--memory=1", "--disk=5", "--", template)
	if got := listSingle(t, client); got.VMType != "vz" || got.Display != "none" || got.DisplayActive {
		t.Fatalf("a new instance reports driver %q, display %q, active %t", got.VMType, got.Display, got.DisplayActive)
	}

	edit := func(request EditRequest) {
		t.Helper()
		if diagnostic, err := client.Edit(t.Context(), request, nil); err != nil {
			t.Fatalf("Edit(%+v) = %v %+v", request, err, diagnostic)
		}
	}
	edit(EditRequest{Name: name, Display: "vz"})
	if got := listSingle(t, client); got.Display != "vz" || got.DisplayActive {
		t.Errorf("after turning it on: display %q, active %t (a stopped instance has no session)", got.Display, got.DisplayActive)
	}
	edit(EditRequest{Name: name, Display: "none"})
	if got := listSingle(t, client); got.Display != "none" {
		t.Errorf("after turning it off: display %q", got.Display)
	}
	// Together with a new name, in the same command.
	edit(EditRequest{Name: name, NewName: "window-gui", Display: "vz"})
	if got := listSingle(t, client); got.Name != "window-gui" || got.Display != "vz" {
		t.Errorf("after rename: %+v", got)
	}
}

// rawImage writes an empty raw image of 1 MiB, the only format that vz boots.
func rawImage(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image.raw")
	if err := os.WriteFile(path, make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
