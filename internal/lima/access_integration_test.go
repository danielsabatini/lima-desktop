//go:build integration

package lima

import (
	"context"
	"path/filepath"
	"testing"
)

// TestIntegrationAccess verifies that Lima 2.0.0 and 2.3.0 report guest user
// and SSH configuration metadata decoded into Instance.Access (SC-001).
func TestIntegrationAccess(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	ctx := context.Background()

	const name = "access"
	createInstance(t, runner, name)

	instances, err := client.List(ctx)
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	got := instances[0]
	if !got.Access.Known || got.Access.User == "" || got.Access.Hostname != "lima-"+name ||
		got.Access.SSHAddress == "" || got.Access.SSHConfigFile != filepath.Join(got.Dir, "ssh.config") {
		t.Errorf("Access = %+v, dir = %q", got.Access, got.Dir)
	}
	if cmd, ok := SSHCommand(got); !ok || cmd == "" {
		t.Errorf("SSHCommand() = (%q, %t)", cmd, ok)
	}
}
