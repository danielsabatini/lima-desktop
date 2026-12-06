// Package buildinfo holds version metadata embedded at build time.
package buildinfo

import (
	"fmt"
	"runtime"
	"strings"
)

const (
	defaultVersion = "dev"
	defaultUnknown = "unknown"
)

// These variables are populated at link time via -ldflags -X for official builds.
var (
	Version   = defaultVersion
	Commit    = defaultUnknown
	BuildTime = defaultUnknown
)

// Info describes the running Lima Desktop build independently of the host Lima version.
type Info struct {
	Version   string
	Commit    string
	BuildTime string
	OS        string
	Arch      string
}

// Current returns the build metadata of the running executable.
func Current() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildTime: BuildTime,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}.Normalized()
}

// Normalized fills missing fields with explicit development defaults.
func (i Info) Normalized() Info {
	if strings.TrimSpace(i.Version) == "" {
		i.Version = defaultVersion
	}
	if strings.TrimSpace(i.Commit) == "" {
		i.Commit = defaultUnknown
	}
	if strings.TrimSpace(i.BuildTime) == "" {
		i.BuildTime = defaultUnknown
	}
	if strings.TrimSpace(i.OS) == "" {
		i.OS = runtime.GOOS
	}
	if strings.TrimSpace(i.Arch) == "" {
		i.Arch = runtime.GOARCH
	}
	return i
}

// IsRelease reports whether the binary carries an explicit non-development version.
func (i Info) IsRelease() bool {
	v := i.Normalized().Version
	return v != "" && v != defaultVersion
}

// Platform returns the target OS/architecture pair.
func (i Info) Platform() string {
	n := i.Normalized()
	return n.OS + "/" + n.Arch
}

// FormatCLI returns the human-readable metadata printed by --version.
func (i Info) FormatCLI() string {
	n := i.Normalized()
	return fmt.Sprintf("Lima Desktop %s\nCommit: %s\nBuilt: %s\nPlatform: %s\n",
		n.Version, n.Commit, n.BuildTime, n.Platform())
}
