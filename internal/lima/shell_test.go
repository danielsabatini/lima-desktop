package lima

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
)

func TestShellRequest(t *testing.T) {
	path, err := filepath.Abs("path with spaces/limactl")
	if err != nil {
		t.Fatal(err)
	}
	request := ShellRequest{Name: "web", LimaPath: path}
	args, err := request.Args()
	if err != nil || !slices.Equal(args, []string{path, "shell", "--start=false", "--", "web"}) {
		t.Fatalf("Args() = %q, %v", args, err)
	}
	if command, ok := CLICommand(ActionShell, request.Name); !ok ||
		command != "limactl shell --start=false -- web" {
		t.Errorf("CLICommand() = %q, %t", command, ok)
	}
	for _, name := range []string{"--start", "bad name", "a;echo", ""} {
		if args, err := (ShellRequest{Name: name, LimaPath: path}).Args(); err == nil || args != nil {
			t.Errorf("accepted name %q", name)
		}
		if command, ok := CLICommand(ActionShell, name); ok || command != "" {
			t.Errorf("formatted invalid name %q", name)
		}
	}
	if _, err := (ShellRequest{Name: "web", LimaPath: "limactl"}).Args(); err == nil {
		t.Error("accepted relative executable")
	}
	if _, err := (Client{}).Do(context.Background(), ActionShell, "web", nil); err == nil {
		t.Error("Do accepted an interactive action")
	}
}
