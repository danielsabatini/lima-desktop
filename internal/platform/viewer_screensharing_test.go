package platform

import (
	"context"
	"encoding/xml"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// screenSharingFixture holds the parts of the system the viewer of macOS uses.
type screenSharingFixture struct {
	parent    string
	launched  []string
	launchErr error
	delayed   []func()
	now       time.Time
}

func newScreenSharingFixture(t *testing.T) *screenSharingFixture {
	t.Helper()
	return &screenSharingFixture{parent: t.TempDir(), now: time.Now()}
}

func (f *screenSharingFixture) open(name, host string, port int, password string) error {
	return openScreenSharing(context.Background(), screenSharingDeps{
		parent: f.parent,
		now:    f.now,
		launch: func(_ context.Context, file string) error {
			f.launched = append(f.launched, file)
			return f.launchErr
		},
		later: func(_ time.Duration, remove func()) { f.delayed = append(f.delayed, remove) },
	}, name, host, port, password)
}

func (f *screenSharingFixture) dirs(t *testing.T) []string {
	t.Helper()
	items, err := os.ReadDir(f.parent)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, item := range items {
		names = append(names, item.Name())
	}
	return names
}

// parseVNCLoc reads the URL out of a .vncloc property list, which also proves
// that the file is well formed XML.
func parseVNCLoc(t *testing.T, content []byte) string {
	t.Helper()
	var plist struct {
		Dict struct {
			Items []string `xml:",any"`
		} `xml:"dict"`
	}
	if err := xml.Unmarshal(content, &plist); err != nil {
		t.Fatalf("the .vncloc is not valid XML: %v\n%s", err, content)
	}
	// The dictionary holds <key>URL</key><string>...</string>.
	if len(plist.Dict.Items) != 2 || plist.Dict.Items[0] != "URL" {
		t.Fatalf("dictionary = %v, want the key URL and its value", plist.Dict.Items)
	}
	return plist.Dict.Items[1]
}

func TestScreenSharingFileIsPrivateAndHoldsTheConnection(t *testing.T) {
	f := newScreenSharingFixture(t)

	if err := f.open("web", "127.0.0.1", 5901, "s3cretPw"); err != nil {
		t.Fatalf("open() error = %v", err)
	}
	if len(f.launched) != 1 {
		t.Fatalf("launched = %v, want one launch", f.launched)
	}
	file := f.launched[0]
	if filepath.Base(file) != "display.vncloc" {
		t.Errorf("file = %q", file)
	}
	dirInfo, err := os.Stat(filepath.Dir(file))
	if err != nil || dirInfo.Mode().Perm() != 0o700 {
		t.Errorf("directory = %v, %v, want mode 0700", dirInfo, err)
	}
	fileInfo, err := os.Lstat(file)
	if err != nil || fileInfo.Mode().Perm() != 0o600 || !fileInfo.Mode().IsRegular() {
		t.Fatalf("file = %v, %v, want a regular file with mode 0600", fileInfo, err)
	}
	//nolint:gosec // G304: the file is in the temporary directory of the test.
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := parseVNCLoc(t, content); got != "vnc://:s3cretPw@127.0.0.1:5901" {
		t.Errorf("URL = %q", got)
	}
}

// The password is part of a URL inside an XML document: both need escaping, or a
// character of the password would change the address or the structure.
func TestScreenSharingEscapesThePassword(t *testing.T) {
	for _, password := range []string{"p@ss:w/rd", "100%", "a&b<c>d", `q"u'o`, "x#y?z", "sp ace"} {
		t.Run(password, func(t *testing.T) {
			f := newScreenSharingFixture(t)
			if err := f.open("web", "127.0.0.1", 5901, password); err != nil {
				t.Fatalf("open() error = %v", err)
			}
			content, err := os.ReadFile(f.launched[0])
			if err != nil {
				t.Fatal(err)
			}

			parsed, err := url.Parse(parseVNCLoc(t, content))
			if err != nil {
				t.Fatalf("the URL does not parse: %v", err)
			}
			got, _ := parsed.User.Password()
			if parsed.Scheme != "vnc" || parsed.Hostname() != "127.0.0.1" || parsed.Port() != "5901" ||
				parsed.User.Username() != "" || got != password {
				t.Errorf("URL = %v, password = %q, want the address kept and the password %q", parsed, got, password)
			}
		})
	}
}

func TestScreenSharingRefusesInvalidConnections(t *testing.T) {
	for name, test := range map[string]struct {
		host     string
		port     int
		password string
		title    string
	}{
		"remote host":        {"10.0.0.5", 5901, "secret", "web"},
		"localhost name":     {"localhost", 5901, "secret", "web"},
		"port too low":       {"127.0.0.1", 5899, "secret", "web"},
		"port too high":      {"127.0.0.1", 6000, "secret", "web"},
		"empty password":     {"127.0.0.1", 5901, "", "web"},
		"password with LF":   {"127.0.0.1", 5901, "se\ncret", "web"},
		"password with edge": {"127.0.0.1", 5901, " secret", "web"},
		"control character":  {"127.0.0.1", 5901, "se\x01cret", "web"},
		"odd name":           {"127.0.0.1", 5901, "secret", "we\nb"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newScreenSharingFixture(t)

			if err := f.open(test.title, test.host, test.port, test.password); err == nil {
				t.Fatal("open() accepted the connection")
			}
			if len(f.launched) != 0 || len(f.dirs(t)) != 0 {
				t.Errorf("launched = %v, files = %v", f.launched, f.dirs(t))
			}
		})
	}
}

func TestScreenSharingFileIsRemovedAfterAShortDelay(t *testing.T) {
	f := newScreenSharingFixture(t)
	if err := f.open("web", "127.0.0.1", 5901, "secret"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(f.launched[0])
	// Screen Sharing reads the file after "open" returns, so it stays for a while.
	if _, err := os.Stat(dir); err != nil || len(f.delayed) != 1 {
		t.Fatalf("directory = %v, scheduled removals = %d, want it kept with one removal scheduled", err, len(f.delayed))
	}

	f.delayed[0]()

	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the directory was not removed (%v)", err)
	}
}

func TestScreenSharingFileIsRemovedWhenTheLaunchFails(t *testing.T) {
	f := newScreenSharingFixture(t)
	f.launchErr = errors.New("Screen Sharing did not start")

	err := f.open("web", "127.0.0.1", 5901, "secret")

	if err == nil || !strings.Contains(err.Error(), "Screen Sharing did not start") {
		t.Fatalf("open() error = %v", err)
	}
	if left := f.dirs(t); len(left) != 0 {
		t.Errorf("files left after a failed launch: %v", left)
	}
}

func TestScreenSharingRemovesOnlyStaleDirectories(t *testing.T) {
	f := newScreenSharingFixture(t)
	mk := func(name string, age time.Duration) {
		path := filepath.Join(f.parent, name)
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "display.vncloc"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		when := f.now.Add(-age)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
	}
	mk("lima-desktop-display-old", 3*time.Hour)
	mk("lima-desktop-display-recent", 5*time.Minute)
	mk("someone-else", 3*time.Hour) // not ours: never touched

	if err := f.open("web", "127.0.0.1", 5901, "secret"); err != nil {
		t.Fatal(err)
	}

	left := f.dirs(t)
	if slices.Contains(left, "lima-desktop-display-old") {
		t.Errorf("the stale directory was kept: %v", left)
	}
	for _, name := range []string{"lima-desktop-display-recent", "someone-else"} {
		if !slices.Contains(left, name) {
			t.Errorf("%s was removed: %v", name, left)
		}
	}
}

func TestScreenSharingOpenCommand(t *testing.T) {
	// The file is one argument, and the password is not in the command at all.
	const file = "/var/folders/x/T/lima-desktop-display-1/display.vncloc"

	program, args := screenSharingOpenCommand(file)

	want := []string{"-a", screenSharingApp, file}
	if program != "/usr/bin/open" || !slices.Equal(args, want) {
		t.Errorf("screenSharingOpenCommand() = %q %q, want %q", program, args, want)
	}
}

func TestFindScreenSharing(t *testing.T) {
	present := func(string) (fs.FileInfo, error) { return dirInfo{}, nil }
	absent := func(string) (fs.FileInfo, error) { return nil, fs.ErrNotExist }
	notADirectory := func(string) (fs.FileInfo, error) { return fileOnly{}, nil }

	if path, ok := findScreenSharing(present); !ok || path != screenSharingApp {
		t.Errorf("findScreenSharing(present) = (%q, %t)", path, ok)
	}
	if path, ok := findScreenSharing(absent); ok || path != "" {
		t.Errorf("findScreenSharing(absent) = (%q, %t)", path, ok)
	}
	if _, ok := findScreenSharing(notADirectory); ok {
		t.Error("a file was accepted as the application")
	}
}

type dirInfo struct{ fs.FileInfo }

func (dirInfo) IsDir() bool { return true }

type fileOnly struct{ fs.FileInfo }

func (fileOnly) IsDir() bool { return false }

// The command shown to the user opens the display with the viewer of the system.
// The password is never part of it: Screen Sharing asks for it, and the user
// reads it from the file Lima keeps.
func TestViewerCommandLine(t *testing.T) {
	const address = "vnc://127.0.0.1:5902"
	for host, want := range map[string]string{
		"linux":   "remote-viewer " + address,
		"darwin":  "open " + address,
		"windows": "remote-viewer " + address,
	} {
		if got := viewerCommandLine(host, address); got != want {
			t.Errorf("viewerCommandLine(%q) = %q, want %q", host, got, want)
		}
	}
}
