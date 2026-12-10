//go:build darwin

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	packageMacOSAppScript  = "../../scripts/package-macos-app.sh"
	validateMacOSAppScript = "../../scripts/validate-macos-app.sh"
	packageMacOSDMGScript  = "../../scripts/package-macos-dmg.sh"
	validateMacOSDMGScript = "../../scripts/validate-macos-dmg.sh"
	appName                = "lima-desktop_0.1.0_darwin_arm64.app"
)

func macRun(t *testing.T, script string, extraEnv []string, args ...string) (string, error) {
	t.Helper()
	//nolint:gosec // G204: the test runs versioned repository scripts with arguments it controls.
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}, extraEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// builtApp packages a real, tiny Mach-O program as Lima Desktop 0.1.0, because
// codesign and the architecture check need a real executable.
func builtApp(t *testing.T) (dist, app string) {
	t.Helper()
	return builtAppVersion(t, "0.1.0", "0.1.0")
}

func builtAppVersion(t *testing.T, version, binaryVersion string) (dist, app string) {
	t.Helper()
	if runtime.GOARCH != "arm64" {
		t.Skip("the application bundle is built on Apple Silicon only")
	}
	work := t.TempDir()
	binary := filepath.Join(work, "lima-desktop")
	//nolint:gosec // G204: fixed program and a path inside the repository.
	build := exec.Command("go", "build", "-ldflags", "-X main.version="+binaryVersion, "-o", binary, "./testdata/fakeapp")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	dist = filepath.Join(work, "dist")
	if out, err := macRun(t, packageMacOSAppScript, []string{"VERSION=" + version}, binary, dist); err != nil {
		t.Fatalf("package: %v\n%s", err, out)
	}
	return dist, filepath.Join(dist, "lima-desktop_"+version+"_darwin_arm64.app")
}

func plistValue(t *testing.T, app, key string) string {
	t.Helper()
	//nolint:gosec // G204: fixed program, and a path and key the test controls.
	out, err := exec.Command("plutil", "-extract", key, "raw", "-o", "-", filepath.Join(app, "Contents", "Info.plist")).Output()
	if err != nil {
		t.Fatalf("plutil %s: %v", key, err)
	}
	return strings.TrimSpace(string(out))
}

func TestPackageAndValidateMacOSAppContract(t *testing.T) {
	_, app := builtApp(t)

	if out, err := macRun(t, validateMacOSAppScript, nil, app, "0.1.0"); err != nil {
		t.Fatalf("validate: %v\n%s", err, out)
	}
	for key, want := range map[string]string{
		"CFBundleName":               "Lima Desktop",
		"CFBundleExecutable":         "lima-desktop",
		"CFBundleIdentifier":         "io.github.danielsabatini.lima-desktop",
		"CFBundleShortVersionString": "0.1.0",
		"CFBundleVersion":            "0.1.0",
		"LSMinimumSystemVersion":     "13.5",
	} {
		if got := plistValue(t, app, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	// The icon is rendered from the SVG of the application.
	//nolint:gosec // G204: fixed program, and a path inside the temporary directory.
	icon, err := exec.Command("file", "-b", filepath.Join(app, "Contents", "Resources", "lima-desktop.icns")).Output()
	if err != nil || !strings.Contains(string(icon), "Mac OS X icon") {
		t.Errorf("icon = %q (%v)", icon, err)
	}
	//nolint:gosec // G204: fixed program, and a path inside the temporary directory.
	signature, _ := exec.Command("codesign", "-dv", app).CombinedOutput()
	if !strings.Contains(string(signature), "Signature=adhoc") {
		t.Errorf("signature = %s", signature)
	}
}

func TestPackageMacOSAppRefusesInvalidInput(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("the application bundle is built on Apple Silicon only")
	}
	work := t.TempDir()
	binary := filepath.Join(work, "lima-desktop")
	if err := os.WriteFile(binary, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: the program must be executable for the script to accept it.
	if err := os.Chmod(binary, 0o700); err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(work, "dist")

	for _, bad := range []string{"v0.1.0", "0.1", "latest", "01.0.0", "0.1.0-alpha"} {
		if out, err := macRun(t, packageMacOSAppScript, []string{"VERSION=" + bad}, binary, dist); err == nil {
			t.Errorf("VERSION=%q unexpectedly succeeded:\n%s", bad, out)
		}
	}
	if out, err := macRun(t, packageMacOSAppScript, []string{"VERSION=0.1.0"}, filepath.Join(work, "missing"), dist); err == nil {
		t.Errorf("a missing binary unexpectedly succeeded:\n%s", out)
	}
	if out, err := macRun(t, packageMacOSAppScript, nil, binary); err == nil {
		t.Errorf("a missing output directory unexpectedly succeeded:\n%s", out)
	}
	if entries, _ := os.ReadDir(dist); len(entries) != 0 {
		t.Errorf("a refused package left %d entries in %s", len(entries), dist)
	}
}

func TestValidateMacOSAppRefusesBrokenBundles(t *testing.T) {
	dist, app := builtApp(t)

	// copyApp makes a copy that the case can break.
	copyApp := func(t *testing.T, name string) string {
		t.Helper()
		target := filepath.Join(t.TempDir(), name)
		//nolint:gosec // G204: fixed program and paths inside temporary directories.
		if out, err := exec.Command("cp", "-R", app, target).CombinedOutput(); err != nil {
			t.Fatalf("cp: %v\n%s", err, out)
		}
		return target
	}

	for name, test := range map[string]struct {
		args  func(t *testing.T) []string
		wants string
	}{
		"another version": {
			func(*testing.T) []string { return []string{app, "9.9.9"} }, "!= expected",
		},
		"invalid name": {
			func(t *testing.T) []string { return []string{copyApp(t, "wrongname.app")} }, "invalid bundle name",
		},
		"missing icon": {
			func(t *testing.T) []string {
				bundle := copyApp(t, appName)
				if err := os.Remove(filepath.Join(bundle, "Contents", "Resources", "lima-desktop.icns")); err != nil {
					t.Fatal(err)
				}
				return []string{bundle}
			}, "missing inside the bundle",
		},
		"changed executable": {
			// Any byte changed after signing breaks the signature.
			func(t *testing.T) []string {
				bundle := copyApp(t, appName)
				executable := filepath.Join(bundle, "Contents", "MacOS", "lima-desktop")
				//nolint:gosec // G302, G304: the test appends to its own copy of the executable.
				file, err := os.OpenFile(executable, os.O_APPEND|os.O_WRONLY, 0o700)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.WriteString("x"); err != nil {
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
				return []string{bundle}
			}, "signature does not verify",
		},
		"missing bundle": {
			func(*testing.T) []string { return []string{filepath.Join(dist, "nothing.app")} }, "missing bundle",
		},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := macRun(t, validateMacOSAppScript, nil, test.args(t)...)

			if err == nil || !strings.Contains(out, test.wants) {
				t.Errorf("validate = %v, output %q, want a refusal that says %q", err, out, test.wants)
			}
		})
	}
}

func TestValidateMacOSAppRejectsVersionPrefix(t *testing.T) {
	_, app := builtAppVersion(t, "0.1.0", "0.1.0-beta")
	out, err := macRun(t, validateMacOSAppScript, nil, app, "0.1.0")
	if err == nil || !strings.Contains(out, "--version") {
		t.Fatalf("validate = %v, output %q, want rejection of a different binary version", err, out)
	}
}

func TestPackageAndValidateMacOSDMG(t *testing.T) {
	for _, version := range []string{"0.1.0", "dev"} {
		t.Run(version, func(t *testing.T) {
			dist, app := builtAppVersion(t, version, version)
			dmg := filepath.Join(dist, "lima-desktop_"+version+"_darwin_arm64.dmg")
			// A successful rebuild replaces the old image.
			if err := os.WriteFile(dmg, []byte("old image"), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := macRun(t, packageMacOSDMGScript, []string{"VERSION=" + version}, app, dist)
			if err != nil {
				t.Fatalf("package: %v\n%s", err, out)
			}
			binary := filepath.Join(app, "Contents", "MacOS", "lima-desktop")
			out, err = validateTestDMG(t, dmg, version, binary)
			if err != nil {
				t.Fatalf("validate: %v\n%s", err, out)
			}

			otherBinary := filepath.Join(t.TempDir(), "different-binary")
			if err := os.WriteFile(otherBinary, []byte("different bytes"), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err = validateTestDMG(t, dmg, version, otherBinary)
			if err == nil || !strings.Contains(out, "does not match") {
				t.Fatalf("validate = %v, output %q, want a binary mismatch", err, out)
			}
		})
	}
}

func validateTestDMG(t *testing.T, args ...string) (string, error) {
	t.Helper()
	temp := t.TempDir()
	out, err := macRun(t, validateMacOSDMGScript, []string{"TMPDIR=" + temp}, args...)
	entries, readErr := os.ReadDir(temp)
	if readErr != nil || len(entries) != 0 {
		t.Fatalf("validation left a mount directory: %v, read error %v\n%s", entries, readErr, out)
	}
	return out, err
}

func TestPackageMacOSDMGRefusesInvalidInput(t *testing.T) {
	dist, app := builtApp(t)
	for _, tc := range []struct{ version, app, want string }{
		{"v0.1.0", app, "VERSION must be"},
		{"0.1.1", app, "expected"},
		{"0.1.0", filepath.Join(dist, "missing"), "missing"},
	} {
		out, err := macRun(t, packageMacOSDMGScript, []string{"VERSION=" + tc.version}, tc.app, dist)
		if err == nil || !strings.Contains(out, tc.want) {
			t.Errorf("package = %v, output %q, want refusal with %q", err, out, tc.want)
		}
	}
}

func TestValidateMacOSDMGRefusesInvalidImage(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("the disk image is built on Apple Silicon only")
	}
	dist := t.TempDir()
	dmg := filepath.Join(dist, "lima-desktop_0.1.0_darwin_arm64.dmg")
	wrongName := filepath.Join(dist, "wrong.dmg")
	empty := filepath.Join(dist, "lima-desktop_dev_darwin_arm64.dmg")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{wrongName, dmg} {
		if err := os.WriteFile(path, []byte("not an image"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"wrong name", []string{wrongName}, "invalid image name"},
		{"wrong version", []string{dmg, "0.1.1"}, "!= expected"},
		{"empty", []string{empty}, "missing or empty"},
		{"corrupt", []string{dmg}, "mount"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := validateTestDMG(t, tc.args...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("validate = %v, output %q, want refusal with %q", err, out, tc.want)
			}
		})
	}
}

func TestValidateMacOSDMGRefusesInvalidContents(t *testing.T) {
	_, app := builtApp(t)
	for _, tc := range []struct {
		name, link, want string
		includeApp       bool
		corrupt          bool
	}{
		{"missing app", "/Applications", "missing", false, false},
		{"missing link", "", "Applications symlink", true, false},
		{"wrong link", "/tmp", "must point to /Applications", true, false},
		{"broken signature", "/Applications", "signature does not verify", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stage := t.TempDir()
			stagedApp := filepath.Join(stage, "Lima Desktop.app")
			if tc.includeApp {
				//nolint:gosec // G204: both paths are controlled by the test.
				if out, err := exec.Command("ditto", app, stagedApp).CombinedOutput(); err != nil {
					t.Fatalf("ditto: %v\n%s", err, out)
				}
			}
			if tc.link != "" {
				if err := os.Symlink(tc.link, filepath.Join(stage, "Applications")); err != nil {
					t.Fatal(err)
				}
			}
			if tc.corrupt {
				resource := filepath.Join(stagedApp, "Contents", "Resources", "unsealed")
				if err := os.WriteFile(resource, []byte("tampered"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			dmg := filepath.Join(t.TempDir(), "lima-desktop_0.1.0_darwin_arm64.dmg")
			//nolint:gosec // G204: the image input and output are test-owned temporary paths.
			create := exec.Command("hdiutil", "create", "-volname", "Lima Desktop", "-srcfolder", stage, "-format", "UDZO", "-fs", "HFS+", dmg)
			if out, err := create.CombinedOutput(); err != nil {
				t.Fatalf("create: %v\n%s", err, out)
			}
			out, err := validateTestDMG(t, dmg)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("validate = %v, output %q, want refusal with %q", err, out, tc.want)
			}
		})
	}
}
