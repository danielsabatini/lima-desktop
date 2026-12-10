//go:build unix

package platform

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// requestFixture is a private directory and the dependencies of a request.
type requestFixture struct {
	dir        string
	executable string
	environ    map[string]string
	launched   []string
	launchErr  error
	now        time.Time
}

func newRequestFixture(t *testing.T) *requestFixture {
	t.Helper()
	// t.TempDir is private to the user (0700).
	return &requestFixture{
		dir:        filepath.Join(t.TempDir(), "terminal"),
		executable: "/Applications/Lima Desktop.app/Contents/MacOS/lima-desktop",
		environ:    map[string]string{},
		now:        time.Now(),
	}
}

func (f *requestFixture) open(command []string) error {
	return openTerminalRequest(context.Background(), terminalRequestDeps{
		dir:        f.dir,
		executable: f.executable,
		getenv:     func(name string) string { return f.environ[name] },
		now:        f.now,
		launch: func(_ context.Context, commandFile string) error {
			f.launched = append(f.launched, commandFile)
			return f.launchErr
		},
	}, command)
}

func (f *requestFixture) entries(t *testing.T) []string {
	t.Helper()
	items, err := os.ReadDir(f.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		t.Fatal(err)
	}
	var names []string
	for _, item := range items {
		names = append(names, item.Name())
	}
	return names
}

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{
		"plain":          `'plain'`,
		"with space":     `'with space'`,
		"it's":           `'it'\''s'`,
		"$(touch x); y":  `'$(touch x); y'`,
		"a\nb":           "'a\nb'",
		"":               `''`,
		`back\slash "q"`: `'back\slash "q"'`,
	} {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %s, want %s", in, got, want)
		}
		// The shell must give back exactly the text that was quoted.
		//nolint:gosec // G204: the point of the test is to run the quoted text in a shell.
		out, err := exec.Command("/bin/sh", "-c", "printf %s "+shellQuote(in)).Output()
		if err != nil || string(out) != in {
			t.Errorf("sh printed %q (%v), want %q", out, err, in)
		}
	}
}

func TestRequestFilesArePrivateAndKeepTheCommandOutOfTheScript(t *testing.T) {
	f := newRequestFixture(t)
	// Arguments that would be dangerous in a shell line travel as data only.
	command := []string{"/opt/homebrew/bin/limactl", "shell", "--", "web; rm -rf ~ $(id) `id` \"x\" 'y'"}

	if err := f.open(command); err != nil {
		t.Fatalf("open() error = %v", err)
	}
	if len(f.launched) != 1 {
		t.Fatalf("launched = %v, want one launch", f.launched)
	}
	script := f.launched[0]

	dirInfo, err := os.Stat(f.dir)
	if err != nil || dirInfo.Mode().Perm() != 0o700 {
		t.Errorf("directory = %v, %v, want mode 0700", dirInfo, err)
	}
	scriptInfo, err := os.Lstat(script)
	if err != nil || scriptInfo.Mode().Perm() != 0o700 || !scriptInfo.Mode().IsRegular() {
		t.Fatalf("script = %v, %v, want a regular file with mode 0700", scriptInfo, err)
	}
	requestPath := strings.TrimSuffix(script, ".command") + ".json"
	requestInfo, err := os.Lstat(requestPath)
	if err != nil || requestInfo.Mode().Perm() != 0o600 || !requestInfo.Mode().IsRegular() {
		t.Fatalf("request = %v, %v, want a regular file with mode 0600", requestInfo, err)
	}

	//nolint:gosec // G304: the script is in the temporary directory of the test.
	body, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	want := "#!/bin/sh\nexec " + shellQuote(f.executable) + " " + TerminalRequestFlag + " " + shellQuote(requestPath) + "\n"
	if string(body) != want {
		t.Errorf("script =\n%s\nwant\n%s", body, want)
	}
	for _, text := range []string{"web", "rm -rf", "limactl", "shell"} {
		if strings.Contains(string(body), text) {
			t.Errorf("the script holds the command text %q: %s", text, body)
		}
	}

	var request terminalRequest
	//nolint:gosec // G304: the request is in the temporary directory of the test.
	data, err := os.ReadFile(requestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &request); err != nil || !slices.Equal(request.Argv, command) {
		t.Errorf("request = %+v (%v), want argv %v", request, err, command)
	}
	if !strings.HasPrefix(filepath.Base(script), "request-") || !strings.HasPrefix(filepath.Base(requestPath), "request-") {
		t.Errorf("names = %q, %q", script, requestPath)
	}
}

func TestRequestCarriesOnlyAllowedEnvironment(t *testing.T) {
	for name, test := range map[string]struct {
		environ map[string]string
		want    map[string]string
	}{
		"absolute LIMA_HOME":    {map[string]string{"LIMA_HOME": "/data/lima"}, map[string]string{"LIMA_HOME": "/data/lima"}},
		"relative LIMA_HOME":    {map[string]string{"LIMA_HOME": "lima"}, nil},
		"empty LIMA_HOME":       {map[string]string{"LIMA_HOME": ""}, nil},
		"other variables never": {map[string]string{"PATH": "/x", "HOME": "/h", "LD_PRELOAD": "/evil", "DYLD_INSERT_LIBRARIES": "/evil"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := newRequestFixture(t)
			f.environ = test.environ

			if err := f.open([]string{"/opt/homebrew/bin/limactl", "shell", "dev"}); err != nil {
				t.Fatal(err)
			}

			data, err := os.ReadFile(strings.TrimSuffix(f.launched[0], ".command") + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var request terminalRequest
			if err := json.Unmarshal(data, &request); err != nil {
				t.Fatal(err)
			}
			if len(request.Env) != len(test.want) {
				t.Fatalf("env = %v, want %v", request.Env, test.want)
			}
			for key, value := range test.want {
				if request.Env[key] != value {
					t.Errorf("env[%s] = %q, want %q", key, request.Env[key], value)
				}
			}
		})
	}
}

func TestOpenRefusesInvalidCommandsWithoutCreatingFiles(t *testing.T) {
	for name, command := range map[string][]string{
		"empty":             nil,
		"relative program":  {"limactl", "shell", "dev"},
		"NUL in a argument": {"/opt/homebrew/bin/limactl", "shell", "de\x00v"},
		"NUL in program":    {"/opt/homebrew/bin/lima\x00ctl"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newRequestFixture(t)

			if err := f.open(command); err == nil {
				t.Fatal("open() accepted the command")
			}
			if len(f.launched) != 0 || len(f.entries(t)) != 0 {
				t.Errorf("launched = %v, files = %v", f.launched, f.entries(t))
			}
		})
	}
}

func TestOpenRemovesTheFilesWhenTheLaunchFails(t *testing.T) {
	f := newRequestFixture(t)
	f.launchErr = errors.New("Terminal is not available")

	err := f.open([]string{"/opt/homebrew/bin/limactl", "shell", "dev"})

	if err == nil || !strings.Contains(err.Error(), "Terminal is not available") {
		t.Fatalf("open() error = %v", err)
	}
	if left := f.entries(t); len(left) != 0 {
		t.Errorf("files left after a failed launch: %v", left)
	}
}

func TestOpenRemovesOnlyStaleRequests(t *testing.T) {
	f := newRequestFixture(t)
	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	touch := func(name string, age time.Duration) {
		path := filepath.Join(f.dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		when := f.now.Add(-age)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
	}
	touch("request-old.json", 2*time.Hour)
	touch("request-old.command", 2*time.Hour)
	touch("request-recent.json", 5*time.Minute)
	touch("notes.txt", 5*time.Hour) // not ours: never touched

	if err := f.open([]string{"/opt/homebrew/bin/limactl", "shell", "dev"}); err != nil {
		t.Fatal(err)
	}

	left := f.entries(t)
	for _, name := range []string{"request-old.json", "request-old.command"} {
		if slices.Contains(left, name) {
			t.Errorf("%s was not removed: %v", name, left)
		}
	}
	for _, name := range []string{"request-recent.json", "notes.txt"} {
		if !slices.Contains(left, name) {
			t.Errorf("%s was removed: %v", name, left)
		}
	}
}

func TestOpenRefusesAnUnsafeDirectory(t *testing.T) {
	f := newRequestFixture(t)
	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f.dir, 0o777); err != nil { //nolint:gosec // G302: the test needs an unsafe directory.
		t.Fatal(err)
	}

	err := f.open([]string{"/opt/homebrew/bin/limactl", "shell", "dev"})

	if !errors.Is(err, ErrUnsafeDir) || len(f.launched) != 0 {
		t.Errorf("open() = %v, launched = %v, want ErrUnsafeDir and no launch", err, f.launched)
	}
}

// writeRequest saves a request file the way the application does, for the tests
// of the reading side.
func writeRequest(t *testing.T, dir, name, content string, mode os.FileMode) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func allowLimactl(program string) bool { return filepath.Base(program) == "limactl" }

func TestRunRequestExecutesTheValidatedCommandAndRemovesTheFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "terminal")
	path := writeRequest(t, dir, "request-0123abcd.json",
		`{"argv":["/opt/homebrew/bin/limactl","shell","dev"],"env":{"LIMA_HOME":"/data/lima"}}`, 0o600)
	script := writeRequest(t, dir, "request-0123abcd.command", "#!/bin/sh\n", 0o700)
	var gotPath string
	var gotArgv, gotEnv []string

	err := runTerminalRequest(path, dir, allowLimactl, []string{"HOME=/Users/ana", "LIMA_HOME=/old"},
		func(program string, argv, env []string) error {
			gotPath, gotArgv, gotEnv = program, argv, env
			return nil
		})

	if err != nil {
		t.Fatalf("runTerminalRequest() error = %v", err)
	}
	if gotPath != "/opt/homebrew/bin/limactl" || !slices.Equal(gotArgv, []string{"/opt/homebrew/bin/limactl", "shell", "dev"}) {
		t.Errorf("exec(%q, %v)", gotPath, gotArgv)
	}
	if !slices.Equal(gotEnv, []string{"HOME=/Users/ana", "LIMA_HOME=/data/lima"}) {
		t.Errorf("environment = %v, want the request to replace LIMA_HOME only", gotEnv)
	}
	for _, removed := range []string{path, script} {
		if _, err := os.Stat(removed); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was not removed (%v)", removed, err)
		}
	}
}

func TestRunRequestAddsAMissingVariable(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "terminal")
	path := writeRequest(t, dir, "request-aa11.json",
		`{"argv":["/opt/homebrew/bin/limactl","list"],"env":{"LIMA_HOME":"/data/lima"}}`, 0o600)
	var gotEnv []string

	err := runTerminalRequest(path, dir, allowLimactl, []string{"HOME=/Users/ana"},
		func(_ string, _, env []string) error { gotEnv = env; return nil })

	if err != nil || !slices.Equal(gotEnv, []string{"HOME=/Users/ana", "LIMA_HOME=/data/lima"}) {
		t.Errorf("error = %v, environment = %v", err, gotEnv)
	}
}

func TestRunRequestRefusesUnsafeRequests(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "terminal")
	good := `{"argv":["/opt/homebrew/bin/limactl","shell","dev"]}`
	outside := writeRequest(t, filepath.Join(base, "elsewhere"), "request-bb22.json", good, 0o600)
	loose := writeRequest(t, dir, "request-cc33.json", good, 0o644)
	badName := writeRequest(t, dir, "evil.json", good, 0o600)
	target := writeRequest(t, filepath.Join(base, "target"), "real.json", good, 0o600)
	link := filepath.Join(dir, "request-dd44.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	bad := map[string]string{
		"not JSON":                     "oops",
		"unknown field":                `{"argv":["/opt/homebrew/bin/limactl"],"cmd":"sh"}`,
		"empty argv":                   `{"argv":[]}`,
		"relative program":             `{"argv":["limactl","shell"]}`,
		"program that is not allowed":  `{"argv":["/bin/sh","-c","id"]}`,
		"NUL in an argument":           `{"argv":["/opt/homebrew/bin/limactl","a\u0000b"]}`,
		"variable that is not allowed": `{"argv":["/opt/homebrew/bin/limactl"],"env":{"PATH":"/evil"}}`,
		"relative LIMA_HOME":           `{"argv":["/opt/homebrew/bin/limactl"],"env":{"LIMA_HOME":"lima"}}`,
		"too large":                    `{"argv":["/opt/homebrew/bin/limactl","` + strings.Repeat("a", maxRequestBytes) + `"]}`,
	}
	cases := map[string]string{
		"outside the private directory": outside,
		"loose permissions":             loose,
		"name that is not a request":    badName,
		"symbolic link":                 link,
		"missing file":                  filepath.Join(dir, "request-ee55.json"),
		"relative path":                 "request-ff66.json",
	}
	i := 0
	for name, content := range bad {
		i++
		cases[name] = writeRequest(t, dir, "request-"+strings.Repeat("a", i)+".json", content, 0o600)
	}

	for name, path := range cases {
		t.Run(name, func(t *testing.T) {
			executed := false

			err := runTerminalRequest(path, dir, allowLimactl, nil,
				func(string, []string, []string) error { executed = true; return nil })

			if err == nil || executed {
				t.Errorf("runTerminalRequest() = %v, executed = %t, want a refusal", err, executed)
			}
		})
	}
}

func TestCheckRequestFile(t *testing.T) {
	for name, test := range map[string]struct {
		mode    os.FileMode
		owner   int
		user    int
		wantErr bool
	}{
		"private file":       {0o600, 501, 501, false},
		"read only":          {0o400, 501, 501, false},
		"group readable":     {0o640, 501, 501, true},
		"others readable":    {0o604, 501, 501, true},
		"another owner":      {0o600, 0, 501, true},
		"directory":          {os.ModeDir | 0o700, 501, 501, true},
		"symbolic link mode": {os.ModeSymlink | 0o600, 501, 501, true},
	} {
		err := checkRequestFile(test.mode, test.owner, test.user)
		if (err != nil) != test.wantErr {
			t.Errorf("%s: error = %v, want error %t", name, err, test.wantErr)
		}
	}
}

func TestTerminalOpenCommand(t *testing.T) {
	// A script path with spaces and shell characters stays a single argument.
	const script = "/var/folders/x/T/lima-desktop/terminal/request-1a.command; rm -rf ~"

	program, args := terminalOpenCommand(script)

	if program != "/usr/bin/open" || !slices.Equal(args, []string{"-a", "Terminal", script}) {
		t.Errorf("terminalOpenCommand() = %q %q", program, args)
	}
}
