package lima

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestConsoleRequest(t *testing.T) {
	exe, err := filepath.Abs("path with spaces/lima-desktop")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs("lima home/web")
	if err != nil {
		t.Fatal(err)
	}

	req := ConsoleRequest{Name: "web", Dir: dir, Executable: exe}
	args, err := req.Args()
	if err != nil || !slices.Equal(args, []string{exe, SerialConsoleFlag, "web", dir}) {
		t.Fatalf("Args() = %q, %v", args, err)
	}

	for name, bad := range map[string]ConsoleRequest{
		"bad name":        {Name: "--flag", Dir: dir, Executable: exe},
		"relative exe":    {Name: "web", Dir: dir, Executable: "lima-desktop"},
		"relative dir":    {Name: "web", Dir: "web", Executable: exe},
		"mismatched base": {Name: "web", Dir: filepath.Dir(dir), Executable: exe},
	} {
		if args, err := bad.Args(); err == nil || args != nil {
			t.Errorf("%s: accepted (%q, %v)", name, args, err)
		}
	}

	if _, err := (Client{}).Do(context.Background(), ActionConsole, "web", nil); err == nil {
		t.Error("Do accepted ActionConsole")
	}
}

func TestConsoleCommand(t *testing.T) {
	dir, err := filepath.Abs("user/.lima/web")
	if err != nil {
		t.Fatal(err)
	}
	inst := Instance{Name: "web", VMType: "qemu", Dir: dir}
	got, ok := ConsoleCommand(inst)
	if !ok || got != "socat -,echo=0,icanon=0 unix-connect:"+filepath.Join(dir, "serial.sock") {
		t.Errorf("ConsoleCommand() = (%q, %t)", got, ok)
	}

	spaced, err := filepath.Abs("o'neil dir/web")
	if err != nil {
		t.Fatal(err)
	}
	got, ok = ConsoleCommand(Instance{Name: "web", VMType: "qemu", Dir: spaced})
	if !ok || !strings.Contains(got, "unix-connect:'") {
		t.Errorf("quoted ConsoleCommand() = (%q, %t)", got, ok)
	}

	for name, bad := range map[string]Instance{
		"vz driver":    {Name: "web", VMType: "vz", Dir: dir},
		"bad name":     {Name: "bad name", VMType: "qemu", Dir: dir},
		"relative dir": {Name: "web", VMType: "qemu", Dir: "web"},
		"wrong base":   {Name: "web", VMType: "qemu", Dir: filepath.Dir(dir)},
		"newline dir":  {Name: "web", VMType: "qemu", Dir: "/tmp/a\nb/web"},
	} {
		if cmd, ok := ConsoleCommand(bad); ok || cmd != "" {
			t.Errorf("%s: got (%q, %t)", name, cmd, ok)
		}
	}
}
