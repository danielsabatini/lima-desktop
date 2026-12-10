package lima

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// displayInstance writes the directory of a running instance with the files that
// Lima creates for its VNC display.
func displayInstance(t *testing.T, address, password string) Instance {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "dev")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"vncdisplay": address, "vncpassword": password} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return Instance{Name: "dev", State: StateRunning, Dir: dir, Display: "vnc"}
}

func TestListReadsTheDisplay(t *testing.T) {
	instance := displayInstance(t, "127.0.0.1:0", "s3cret")
	output := `{"name":"dev","status":"Running","dir":` + quoteJSON(instance.Dir) + `,"vmType":"qemu",` +
		`"config":{"os":"Linux","video":{"display":"vnc"}}}`
	got, err := listWith(t, []byte(output+"\n"))
	if err != nil || len(got) != 1 || got[0].Display != "vnc" || !got[0].DisplayActive {
		t.Fatalf("List() = (%+v, %v)", got, err)
	}

	for name, config := range map[string]string{
		"none":        `"video":{"display":"none"}`,
		"unreported":  `"os":"Linux"`,
		"other mode":  `"video":{"display":"default"}`,
		"empty video": `"video":{}`,
	} {
		line := `{"name":"dev","status":"Running","dir":` + quoteJSON(instance.Dir) + `,"vmType":"qemu","config":{` +
			strings.TrimSuffix(`"os":"Linux",`+config, ",") + `}}`
		got, err := listWith(t, []byte(line+"\n"))
		if err != nil || len(got) != 1 || got[0].DisplayActive {
			t.Errorf("%s: List() = (%+v, %v)", name, got, err)
		}
	}

	// A configured display is active only while Lima offers it.
	stopped := strings.Replace(output, `"Running"`, `"Stopped"`, 1)
	for _, name := range []string{"vncdisplay", "vncpassword"} {
		hidden := filepath.Join(instance.Dir, name)
		if err := os.Rename(hidden, hidden+".off"); err != nil {
			t.Fatal(err)
		}
		got, _ := listWith(t, []byte(stopped+"\n"))
		if len(got) != 1 || got[0].Display != "vnc" || got[0].DisplayActive {
			t.Errorf("without %s: %+v", name, got)
		}
		if err := os.Rename(hidden+".off", hidden); err != nil {
			t.Fatal(err)
		}
	}
}

func quoteJSON(text string) string {
	return `"` + strings.ReplaceAll(text, `\`, `\\`) + `"`
}

func TestListIgnoresLinksInsteadOfDisplayFiles(t *testing.T) {
	instance := displayInstance(t, "127.0.0.1:0", "s3cret")
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	password := filepath.Join(instance.Dir, "vncpassword")
	if err := os.Remove(password); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, password); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	output := `{"name":"dev","status":"Running","dir":` + quoteJSON(instance.Dir) + `,"vmType":"qemu",` +
		`"config":{"os":"Linux","video":{"display":"vnc"}}}`
	if got, _ := listWith(t, []byte(output+"\n")); len(got) != 1 || got[0].DisplayActive {
		t.Errorf("a link counted as the password: %+v", got)
	}
	if _, err := ReadDisplaySession(instance.Dir); err == nil {
		t.Error("ReadDisplaySession() followed a link")
	}
}

func TestReadDisplaySession(t *testing.T) {
	for address, want := range map[string]int{"127.0.0.1:0": 5900, "127.0.0.1:3\n": 5903, "127.0.0.1:99": 5999} {
		instance := displayInstance(t, address, "s3cret-Pass9")
		got, err := ReadDisplaySession(instance.Dir)
		if err != nil || got.Host != "127.0.0.1" || got.Port != want || got.Password != "s3cret-Pass9" {
			t.Errorf("%q: ReadDisplaySession() = (%+v, %v)", address, got, err)
		}
	}
	for name, test := range map[string]struct{ address, password string }{
		"remote host":   {"192.168.1.5:0", "x"},
		"localhost":     {"localhost:0", "x"},
		"no port":       {"127.0.0.1", "x"},
		"big display":   {"127.0.0.1:100", "x"},
		"negative":      {"127.0.0.1:-1", "x"},
		"unix socket":   {"unix:/tmp/vnc", "x"},
		"empty":         {"", "x"},
		"no password":   {"127.0.0.1:0", ""},
		"space inside":  {"127.0.0.1:0", "two words"},
		"newline in":    {"127.0.0.1:0", "a\nb"},
		"control":       {"127.0.0.1:0", "a\x00b"},
		"long password": {"127.0.0.1:0", strings.Repeat("a", 65)},
	} {
		instance := displayInstance(t, test.address, test.password)
		if got, err := ReadDisplaySession(instance.Dir); err == nil {
			t.Errorf("%s: accepted %+v", name, got)
		}
	}
	if _, err := ReadDisplaySession("relative"); err == nil {
		t.Error("a relative directory was accepted")
	}
	if _, err := ReadDisplaySession(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("a missing directory was accepted")
	}
	big := displayInstance(t, strings.Repeat("1", 4096), "x")
	if _, err := ReadDisplaySession(big.Dir); err == nil {
		t.Error("a huge file was accepted")
	}
}

func TestDisplaySessionNeverPrintsThePassword(t *testing.T) {
	session := DisplaySession{Host: "127.0.0.1", Port: 5900, Password: "s3cret-Pass9"}
	for _, text := range []string{session.String(), session.URL()} {
		if strings.Contains(text, "s3cret") {
			t.Errorf("%q shows the password", text)
		}
	}
	if session.URL() != "vnc://127.0.0.1:5900" {
		t.Errorf("URL() = %q", session.URL())
	}
}

func TestDisplayCommand(t *testing.T) {
	instance := displayInstance(t, "127.0.0.1:2", "s3cret-Pass9")
	instance.DisplayActive = true
	command, file, ok := DisplayCommand(instance)
	// Each system opens the display with its own viewer.
	wantCommand := "remote-viewer vnc://127.0.0.1:5902"
	if runtime.GOOS == "darwin" {
		wantCommand = "open vnc://127.0.0.1:5902"
	}
	if !ok || command != wantCommand ||
		file != filepath.Join(instance.Dir, "vncpassword") || strings.Contains(command, "s3cret") {
		t.Errorf("DisplayCommand() = (%q, %q, %t)", command, file, ok)
	}
	for name, change := range map[string]func(*Instance){
		"not vnc":      func(i *Instance) { i.Display = "none" },
		"inactive":     func(i *Instance) { i.DisplayActive = false },
		"bad name":     func(i *Instance) { i.Name = "--x" },
		"wrong folder": func(i *Instance) { i.Dir = filepath.Join(filepath.Dir(i.Dir), "other") },
	} {
		changed := instance
		change(&changed)
		if command, _, ok := DisplayCommand(changed); ok {
			t.Errorf("%s: %q", name, command)
		}
	}
}

func TestClientGuestGraphics(t *testing.T) {
	for output, want := range map[string]bool{"yes\n": true, "no\n": false} {
		runner := &fakeRunner{result: Result{Stdout: []byte(output)}}
		got, err := (Client{Runner: runner}).GuestGraphics(context.Background(), "dev")
		if err != nil || got != want {
			t.Errorf("%q: GuestGraphics() = (%t, %v)", output, got, err)
		}
		args := runner.commands[0].Args
		if !slices.Equal(args[:5], []string{"shell", "--start=false", "--workdir=/", "dev", "sh"}) ||
			runner.commands[0].Detached || runner.deadline == 0 {
			t.Errorf("command = %+v, deadline = %v", runner.commands[0], runner.deadline)
		}
	}
	for name, runner := range map[string]*fakeRunner{
		"garbage": {result: Result{Stdout: []byte("maybe")}},
		"failure": {result: Result{ExitCode: 1}, err: &ExitError{Code: 1}},
		"empty":   {},
	} {
		if got, err := (Client{Runner: runner}).GuestGraphics(context.Background(), "dev"); err == nil {
			t.Errorf("%s: GuestGraphics() = (%t, nil)", name, got)
		}
	}
	runner := &fakeRunner{}
	var structured *Error
	if _, err := (Client{Runner: runner}).GuestGraphics(context.Background(), "--force"); !errors.As(err, &structured) ||
		len(runner.commands) != 0 {
		t.Errorf("an invalid name was asked: %v", err)
	}
}
