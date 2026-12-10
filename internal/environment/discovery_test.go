package environment

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"lima-desktop/internal/lima"
)

type fakeRunner struct {
	stdout string
	err    error
}

func (f fakeRunner) Run(context.Context, lima.Command) (lima.Result, error) {
	return lima.Result{Stdout: []byte(f.stdout)}, f.err
}

func infoJSON(version string) string {
	return `{"version":"` + version + `","limaHome":"/home/user/.lima","vmTypes":["qemu"],` +
		`"hostOS":"linux","hostArch":"x86_64"}`
}

// healthy returns a Discoverer for a Linux host where everything is installed.
func healthy() Discoverer {
	return Discoverer{
		GOOS:   "linux",
		GOARCH: "amd64",
		Locate: func() (string, error) { return "/usr/bin/limactl", nil },
		NewRunner: func(string) lima.Runner {
			return fakeRunner{stdout: infoJSON("v2.3.0")}
		},
		Getenv:   func(string) string { return "" },
		LookPath: func(name string) (string, error) { return "/usr/bin/" + name, nil },
		QEMUVersion: func(context.Context, string) ([]byte, error) {
			return []byte("QEMU emulator version 8.2.2 (Debian 1:8.2.2)\n"), nil
		},
		OSRelease: func() ([]byte, error) { return []byte("ID=ubuntu\n"), nil },
	}
}

func TestDiscoverReadiness(t *testing.T) {
	locateFails := func(err error) func(*Discoverer) {
		return func(d *Discoverer) { d.Locate = func() (string, error) { return "", err } }
	}
	infoReturns := func(runner fakeRunner) func(*Discoverer) {
		return func(d *Discoverer) { d.NewRunner = func(string) lima.Runner { return runner } }
	}
	noQEMU := func(d *Discoverer) {
		d.LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	}

	tests := []struct {
		name    string
		setup   []func(*Discoverer)
		want    Readiness
		status  Status
		problem string
	}{
		{name: "ready", want: Ready, status: Present},
		{
			name:  "oldest supported release",
			setup: []func(*Discoverer){infoReturns(fakeRunner{stdout: infoJSON("v2.0.0")})},
			want:  Ready, status: Present,
		},
		{
			name:  "not installed",
			setup: []func(*Discoverer){locateFails(lima.ErrNotInstalled)},
			want:  LimaMissing, status: Missing, problem: "Lima is not installed",
		},
		{
			name:  "not executable",
			setup: []func(*Discoverer){locateFails(lima.ErrNotExecutable)},
			want:  LimaInaccessible, status: Inaccessible, problem: "execute permission",
		},
		{
			name:  "invalid LIMACTL",
			setup: []func(*Discoverer){locateFails(lima.ErrInvalidLimactl)},
			want:  LimaInaccessible, status: Inaccessible, problem: "LIMACTL points to an invalid path",
		},
		{
			name:  "info fails",
			setup: []func(*Discoverer){infoReturns(fakeRunner{err: &lima.ExitError{Code: 1}})},
			want:  LimaInaccessible, status: Inaccessible, problem: "limactl exited with code 1",
		},
		{
			name:  "too old",
			setup: []func(*Discoverer){infoReturns(fakeRunner{stdout: infoJSON("v1.2.3")})},
			want:  LimaIncompatible, status: Incompatible, problem: "Lima v1.2.3 is installed, but 2.0.0 or later is required",
		},
		{
			name:  "pre-release of the minimum",
			setup: []func(*Discoverer){infoReturns(fakeRunner{stdout: infoJSON("v2.0.0-rc.1")})},
			want:  LimaIncompatible, status: Incompatible, problem: "2.0.0 or later is required",
		},
		{
			name:  "unrecognized version",
			setup: []func(*Discoverer){infoReturns(fakeRunner{stdout: infoJSON("HEAD")})},
			want:  LimaIncompatible, status: Incompatible, problem: "Unrecognized Lima version",
		},
		{
			name:  "driver missing",
			setup: []func(*Discoverer){noQEMU},
			want:  PrerequisiteMissing, status: Present,
		},
		{
			name:  "everything missing keeps the Lima state",
			setup: []func(*Discoverer){locateFails(lima.ErrNotInstalled), noQEMU},
			want:  LimaMissing, status: Missing, problem: "Lima is not installed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			discoverer := healthy()
			for _, setup := range tt.setup {
				setup(&discoverer)
			}

			env := discoverer.Discover(context.Background())

			if env.Readiness != tt.want {
				t.Fatalf("Readiness = %q, want %q (%+v)", env.Readiness, tt.want, env.Prerequisites)
			}
			assertLimaPrerequisite(t, env.Prerequisites[0], tt.status, tt.problem)
		})
	}
}

// assertLimaPrerequisite checks the description of Lima in a discovery.
func assertLimaPrerequisite(t *testing.T, item Prerequisite, status Status, problem string) {
	t.Helper()
	if item.Name != LimaName || !item.Required || item.Status != status {
		t.Errorf("Lima prerequisite = %+v, want status %q", item, status)
	}
	if !strings.Contains(item.Problem, problem) {
		t.Errorf("Problem = %q, want %q", item.Problem, problem)
	}
	if (item.Guidance == nil) != (item.Status == Present) {
		t.Errorf("Guidance = %+v for status %q", item.Guidance, item.Status)
	}
}

func TestDiscoverReportsTheEnvironment(t *testing.T) {
	env := healthy().Discover(context.Background())

	if env.LimaVersion != "v2.3.0" || env.LimaHome != "/home/user/.lima" || env.LimactlPath != "/usr/bin/limactl" {
		t.Errorf("environment = %+v", env)
	}
	if env.HostOS != "linux" || env.HostArch != "x86_64" || len(env.VMTypes) != 1 {
		t.Errorf("environment = %+v", env)
	}
	if len(env.Prerequisites) != 2 || env.Prerequisites[1].Name != QEMUName {
		t.Errorf("prerequisites = %+v", env.Prerequisites)
	}
}

func TestDiscoverWithoutLimaDescribesTheHost(t *testing.T) {
	discoverer := healthy()
	discoverer.Locate = func() (string, error) { return "", errors.Join(lima.ErrNotInstalled, fs.ErrNotExist) }

	env := discoverer.Discover(context.Background())

	// The architecture is named as Lima names it, whether Lima is present or not.
	if env.HostOS != "linux" || env.HostArch != "x86_64" || env.LimactlPath != "" {
		t.Errorf("environment = %+v", env)
	}
}

// Lima is the only prerequisite outside Linux: its default driver on macOS (vz)
// is part of the operating system, and Windows is not validated yet.
func TestDiscoverChecksNoQEMUOutsideLinux(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		t.Run(goos, func(t *testing.T) {
			discoverer := healthy()
			discoverer.GOOS = goos

			env := discoverer.Discover(context.Background())

			if len(env.Prerequisites) != 1 || env.Readiness != Ready {
				t.Errorf("environment = %+v", env)
			}
		})
	}
}

// QEMU is optional on macOS: instances with the vz driver do not use it, and an
// instance that does shows the problem reported by Lima.
func TestDiscoverOnMacOS(t *testing.T) {
	discoverer := healthy()
	discoverer.GOOS, discoverer.GOARCH = "darwin", "arm64"
	discoverer.Locate = func() (string, error) { return "/opt/homebrew/bin/limactl", nil }
	discoverer.NewRunner = func(string) lima.Runner {
		return fakeRunner{stdout: `{"version":"2.3.1","limaHome":"/Users/ana/.lima",` +
			`"vmTypes":["qemu","vz","krunkit"],"hostOS":"darwin","hostArch":"aarch64"}`}
	}
	discoverer.LookPath = func(name string) (string, error) {
		t.Errorf("LookPath(%q) was called: no driver program is a prerequisite on macOS", name)
		return "", fs.ErrNotExist
	}
	discoverer.QEMUVersion = func(context.Context, string) ([]byte, error) {
		t.Error("QEMU was queried on macOS")
		return nil, fs.ErrNotExist
	}

	env := discoverer.Discover(context.Background())

	if env.Readiness != Ready || len(env.Prerequisites) != 1 || env.Prerequisites[0].Name != LimaName {
		t.Fatalf("environment = %+v", env)
	}
	if env.HostOS != "darwin" || env.HostArch != "aarch64" || env.LimactlPath != "/opt/homebrew/bin/limactl" {
		t.Errorf("host = %s/%s at %q", env.HostOS, env.HostArch, env.LimactlPath)
	}
	if want := []string{"qemu", "vz", "krunkit"}; !slices.Equal(env.VMTypes, want) {
		t.Errorf("VMTypes = %v, want %v", env.VMTypes, want)
	}
}

func TestDiscoverWithoutLimaOnMacOSGivesMacOSGuidance(t *testing.T) {
	discoverer := healthy()
	discoverer.GOOS = "darwin"
	discoverer.Locate = func() (string, error) { return "", errors.Join(lima.ErrNotInstalled, fs.ErrNotExist) }

	env := discoverer.Discover(context.Background())

	if env.Readiness == Ready || len(env.Prerequisites) != 1 || env.Prerequisites[0].Guidance == nil {
		t.Fatalf("environment = %+v", env)
	}
	if got := env.Prerequisites[0].Guidance.Commands; !slices.Contains(got, "brew install lima") {
		t.Errorf("commands = %v, want Homebrew among them", got)
	}
}

func TestNewDiscoverer(t *testing.T) {
	discoverer := NewDiscoverer(lima.Redactor{})

	if discoverer.GOOS == "" || discoverer.Locate == nil || discoverer.NewRunner("/x") == nil ||
		discoverer.QEMUVersion == nil || discoverer.OSRelease == nil || discoverer.LookPath == nil {
		t.Errorf("NewDiscoverer() = %+v", discoverer)
	}
}
