package environment

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"

	"lima-desktop/internal/lima"
)

// Discoverer inspects the host. Its fields give access to the system and are
// replaced in tests.
type Discoverer struct {
	GOOS      string
	GOARCH    string
	Redactor  lima.Redactor
	Locate    func() (string, error)
	NewRunner func(path string) lima.Runner
	Getenv    func(string) string
	LookPath  func(string) (string, error)
	// QEMUVersion returns the output of "<path> --version".
	QEMUVersion func(ctx context.Context, path string) ([]byte, error)
	// OSRelease returns the content of the os-release file.
	OSRelease func() ([]byte, error)
}

// NewDiscoverer returns a Discoverer for the running system.
func NewDiscoverer(redactor lima.Redactor) Discoverer {
	return Discoverer{
		GOOS:        runtime.GOOS,
		GOARCH:      runtime.GOARCH,
		Redactor:    redactor,
		Locate:      lima.Locate,
		NewRunner:   func(path string) lima.Runner { return lima.ExecRunner{Path: path} },
		Getenv:      os.Getenv,
		LookPath:    exec.LookPath,
		QEMUVersion: runQEMUVersion,
		OSRelease:   readOSRelease,
	}
}

// Discover inspects the environment. Problems are part of the result, so it
// never fails.
func (d Discoverer) Discover(ctx context.Context) Environment {
	env := Environment{HostOS: d.GOOS, HostArch: limaArch(d.GOARCH)}

	limaItem := d.checkLima(ctx, &env)
	env.Prerequisites = []Prerequisite{limaItem}
	// QEMU is the default driver on Linux. On macOS the default driver (vz) is
	// part of the operating system, and instances that use QEMU report their own
	// problems. Windows is checked once it is validated.
	if d.GOOS == "linux" {
		env.Prerequisites = append(env.Prerequisites, d.checkQEMU(ctx))
	}
	env.Readiness = readiness(env.Prerequisites)
	return env
}

// checkLima locates and queries Lima, filling env with what it reports.
func (d Discoverer) checkLima(ctx context.Context, env *Environment) Prerequisite {
	item := Prerequisite{Name: LimaName, Required: true}
	fail := func(status Status, problem string, guidance Guidance) Prerequisite {
		item.Status, item.Problem, item.Guidance = status, problem, &guidance
		return item
	}

	path, err := d.Locate()
	switch {
	case errors.Is(err, lima.ErrNotInstalled):
		return fail(Missing, "Lima is not installed: limactl was not found", limaInstallGuidance(d.GOOS))
	case errors.Is(err, lima.ErrNotExecutable):
		return fail(Inaccessible, "limactl was found, but it lacks execute permission", limaFixGuidance())
	case err != nil:
		return fail(Inaccessible, d.Redactor.Redact(err.Error()), limaFixGuidance())
	}
	env.LimactlPath = path

	client := lima.Client{Runner: d.NewRunner(path), Redactor: d.Redactor}
	info, err := client.Info(ctx)
	if err != nil {
		cause := err.Error()
		var structured *lima.Error
		if errors.As(err, &structured) {
			cause = structured.Cause
		}
		return fail(Inaccessible, "Lima could not be queried: "+cause, limaFixGuidance())
	}
	env.LimaVersion, env.LimaHome, env.VMTypes = info.Version, info.LimaHome, info.VMTypes
	if info.HostOS != "" && info.HostArch != "" {
		env.HostOS, env.HostArch = info.HostOS, info.HostArch
	}
	item.DetectedVersion = info.Version

	supported, err := lima.AtLeast(info.Version, lima.MinimumVersion)
	switch {
	case err != nil:
		return fail(Incompatible, "Unrecognized Lima version "+info.Version, limaUpgradeGuidance())
	case !supported:
		return fail(Incompatible, "Lima "+info.Version+" is installed, but "+lima.MinimumVersion+
			" or later is required", limaUpgradeGuidance())
	}
	item.Status = Present
	return item
}

// readiness derives the overall state; the state of Lima comes first.
func readiness(prerequisites []Prerequisite) Readiness {
	result := Ready
	for _, item := range prerequisites {
		if item.Name == LimaName {
			switch item.Status {
			case Missing:
				return LimaMissing
			case Inaccessible:
				return LimaInaccessible
			case Incompatible:
				return LimaIncompatible
			}
			continue
		}
		if item.Required && (item.Status == Missing || item.Status == Inaccessible) {
			result = PrerequisiteMissing
		}
	}
	return result
}

// limaArch names an architecture as Lima does, so the host is described the same
// way whether Lima can be queried or not.
func limaArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "aarch64"
	default:
		return goarch
	}
}
