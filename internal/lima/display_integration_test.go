//go:build integration

package lima

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestIntegrationDisplay checks, on both Lima releases, that the display can be
// turned on and off with edit and with rename, and that the listing reports it
// (015 SC-001). The VNC session of a running instance is checked by hand on a
// real guest: see validation.md.
func TestIntegrationDisplay(t *testing.T) {
	runner, _ := integrationRunner(t)
	t.Chdir(t.TempDir())
	client := Client{Runner: runner}
	template := sharingTemplate(t, qcowImage(t))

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
