package lima

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/mod/semver"
)

// MinimumVersion is the oldest Lima release supported by the application.
const MinimumVersion = "2.0.0"

// ErrUnrecognizedVersion reports a version that is not a semantic version.
var ErrUnrecognizedVersion = errors.New("unrecognized Lima version")

// AtLeast reports whether version is equal to or newer than minimum, following
// Semantic Versioning: a pre-release, including a development build such as
// "v2.0.0-3-gabc", is older than its release. The "v" prefix is optional.
func AtLeast(version, minimum string) (bool, error) {
	got, err := canonicalVersion(version)
	if err != nil {
		return false, err
	}
	want, err := canonicalVersion(minimum)
	if err != nil {
		return false, err
	}
	return semver.Compare(got, want) >= 0, nil
}

// canonicalVersion adds the "v" prefix required by the semver package.
func canonicalVersion(version string) (string, error) {
	prefixed := "v" + strings.TrimPrefix(version, "v")
	if !semver.IsValid(prefixed) {
		return "", fmt.Errorf("%w: %q", ErrUnrecognizedVersion, version)
	}
	return prefixed, nil
}
