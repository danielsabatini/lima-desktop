package platform

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const desktopScript = "../../scripts/desktop-integration.sh"

// desktop runs the integration script for a temporary data directory.
type desktop struct {
	data, entry, icon string
}

func newDesktop(t *testing.T) desktop {
	t.Helper()
	data := t.TempDir()
	return desktop{
		data:  data,
		entry: filepath.Join(data, "applications", "lima-desktop.desktop"),
		icon:  filepath.Join(data, "icons", "hicolor", "scalable", "apps", "lima-desktop.svg"),
	}
}

// runScript runs the script with only the given variables.
func runScript(env []string, args ...string) (string, error) {
	//nolint:gosec // G204: the script is a constant and the test chooses the arguments.
	command := exec.Command("sh", append([]string{desktopScript}, args...)...)
	command.Env = append([]string{"PATH=" + os.Getenv("PATH")}, env...)
	output, err := command.CombinedOutput()
	return string(output), err
}

func (d desktop) run(t *testing.T, action string) string {
	t.Helper()
	output, err := runScript([]string{"XDG_DATA_HOME=" + d.data}, action)
	if err != nil {
		t.Fatalf("%s: %v\n%s", action, err, output)
	}
	return output
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	//nolint:gosec // G304: the test reads files of its own temporary directories.
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertMissing(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("%s exists (%v)", path, err)
		}
	}
}

func TestDesktopIntegrationInstallsTwoFiles(t *testing.T) {
	d := newDesktop(t)

	output := d.run(t, "install")
	// Installing again replaces the files of the application.
	d.run(t, "install")

	want := `[Desktop Entry]
Type=Application
Name=Lima Desktop
Exec=lima-desktop
Icon=lima-desktop
NoDisplay=true
X-Lima-Desktop-Managed=true
`
	if got := string(read(t, d.entry)); got != want {
		t.Errorf("entry =\n%s", got)
	}
	if !bytes.Equal(read(t, d.icon), read(t, "../ui/assets/icon.svg")) {
		t.Error("the icon differs from the one of the application")
	}
	for _, path := range []string{d.entry, d.icon} {
		if !strings.Contains(output, path) {
			t.Errorf("output does not name %s:\n%s", path, output)
		}
	}
	var files []string
	err := filepath.WalkDir(d.data, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, path)
		}
		return err
	})
	if err != nil || len(files) != 2 {
		t.Errorf("files = %v (%v), want only the two of the application", files, err)
	}
}

func TestDesktopIntegrationRemovesItsFiles(t *testing.T) {
	d := newDesktop(t)
	d.run(t, "install")
	other := filepath.Join(d.data, "applications", "other.desktop")
	write(t, other, "keep")

	output := d.run(t, "uninstall")
	// Removing again has nothing to do.
	d.run(t, "uninstall")

	assertMissing(t, d.entry, d.icon)
	if !strings.Contains(output, d.entry) || !strings.Contains(output, d.icon) {
		t.Errorf("output = %s", output)
	}
	read(t, other)
}

// foreignFiles create, at a path, something that the script did not write.
var foreignFiles = map[string]func(t *testing.T, path string){
	"file": func(t *testing.T, path string) { write(t, path, "someone else") },
	"symbolic link to a file of the application": linkToInstalled,
	"broken symbolic link":                       func(t *testing.T, path string) { link(t, "/nonexistent", path) },
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

// linkToInstalled links to a real file of another installation, which carries the
// mark of the application.
func linkToInstalled(t *testing.T, path string) {
	t.Helper()
	other := newDesktop(t)
	other.run(t, "install")
	target := other.entry
	if strings.HasSuffix(path, ".svg") {
		target = other.icon
	}
	link(t, target, path)
}

// A file that the application did not write is never replaced nor removed.
func TestDesktopIntegrationKeepsForeignFiles(t *testing.T) {
	for name, create := range foreignFiles {
		t.Run(name+" as entry", func(t *testing.T) {
			d := newDesktop(t)
			d.assertKept(t, create, d.entry, d.icon)
		})
		t.Run(name+" as icon", func(t *testing.T) {
			d := newDesktop(t)
			d.assertKept(t, create, d.icon, d.entry)
		})
	}
}

// assertKept puts something foreign at path and checks that installing writes
// nothing and that uninstalling preserves it.
func (d desktop) assertKept(t *testing.T, create func(*testing.T, string), path, other string) {
	t.Helper()
	create(t, path)
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}

	output, err := runScript([]string{"XDG_DATA_HOME=" + d.data}, "install")
	if err == nil || !strings.Contains(output, path) {
		t.Errorf("install: error = %v, output = %s", err, output)
	}
	// Nothing is written when one of the files cannot be.
	assertMissing(t, other)

	d.run(t, "uninstall")
	after, err := os.Lstat(path)
	if err != nil || after.Mode() != before.Mode() || after.Size() != before.Size() {
		t.Errorf("%s changed: %v", path, err)
	}
}

func TestDesktopIntegrationDirectories(t *testing.T) {
	home := t.TempDir()

	// A relative XDG_DATA_HOME is invalid and ignored.
	output, err := runScript([]string{"HOME=" + home, "XDG_DATA_HOME=relative"}, "install")
	if err != nil {
		t.Fatalf("install: %v\n%s", err, output)
	}
	read(t, filepath.Join(home, ".local", "share", "applications", "lima-desktop.desktop"))

	for name, env := range map[string][]string{
		"no variables":  nil,
		"relative home": {"HOME=relative"},
	} {
		if output, err := runScript(env, "install"); err == nil {
			t.Errorf("%s: install succeeded: %s", name, output)
		}
	}
}

func TestDesktopIntegrationUsage(t *testing.T) {
	env := []string{"XDG_DATA_HOME=" + t.TempDir()}
	for _, args := range [][]string{nil, {"remove"}, {"install", "extra"}} {
		output, err := runScript(env, args...)
		if err == nil || !strings.Contains(output, "usage") {
			t.Errorf("%v: error = %v, output = %s", args, err, output)
		}
	}
}

// A running desktop does not see an icon directory created after it started.
func TestDesktopIntegrationWarnsAboutANewIconDirectory(t *testing.T) {
	const hint = "log out and back in"
	d := newDesktop(t)

	if output := d.run(t, "install"); !strings.Contains(output, hint) {
		t.Errorf("first install: output = %s", output)
	}
	if output := d.run(t, "install"); strings.Contains(output, hint) {
		t.Errorf("second install: output = %s", output)
	}
}
