package environment

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"regexp"
	"time"

	"lima-desktop/internal/lima"
	"lima-desktop/internal/platform"
)

const (
	// recommendedQEMUVersion is the version recommended by Lima for Linux hosts.
	recommendedQEMUVersion = "6.2.0"
	versionTimeout         = 15 * time.Second
)

var qemuVersionPattern = regexp.MustCompile(`version (\d+\.\d+(?:\.\d+)?)`)

// checkQEMU inspects the QEMU system emulator that Lima would run.
func (d Discoverer) checkQEMU(ctx context.Context) Prerequisite {
	item := Prerequisite{Name: QEMUName, Required: true}
	fail := func(status Status, problem string) Prerequisite {
		// Without os-release the guidance is only the documentation link.
		release, err := d.OSRelease()
		if err != nil {
			release = nil
		}
		guidance := qemuGuidance(release)
		item.Status, item.Problem, item.Guidance = status, problem, &guidance
		return item
	}

	binary, ok := platform.QEMUBinary(d.GOARCH, d.Getenv)
	if !ok {
		return fail(Missing, "QEMU is not supported on the architecture "+d.GOARCH)
	}
	path, err := d.LookPath(binary)
	switch {
	case errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist):
		return fail(Missing, fmt.Sprintf("QEMU is not installed: %s was not found", d.Redactor.Redact(binary)))
	case err != nil:
		return fail(Inaccessible, fmt.Sprintf("%s cannot be executed", d.Redactor.Redact(binary)))
	}

	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	output, err := d.QEMUVersion(ctx, path)
	if err != nil {
		return fail(Inaccessible, "QEMU was found, but it could not report its version")
	}

	item.Status = Present
	match := qemuVersionPattern.FindSubmatch(output)
	if match == nil {
		return item
	}
	item.DetectedVersion = string(match[1])
	// A two part version such as "5.2" is completed by the semver package.
	if recent, err := lima.AtLeast(item.DetectedVersion, recommendedQEMUVersion); err == nil && !recent {
		return fail(BelowRecommended, fmt.Sprintf("QEMU %s is older than the recommended version %s",
			item.DetectedVersion, recommendedQEMUVersion))
	}
	return item
}

func runQEMUVersion(ctx context.Context, path string) ([]byte, error) {
	// The user's own QEMU runs with a fixed argument and without a shell.
	output, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		return nil, fmt.Errorf("run QEMU: %w", err)
	}
	return output, nil
}
