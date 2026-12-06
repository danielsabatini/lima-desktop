package lima

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"unicode"
)

const (
	// maxOSReleaseBytes limits the answer of the guest.
	maxOSReleaseBytes = 64 << 10
	maxGuestNameRunes = 80
)

// GuestOS returns the distribution and version of a running Linux instance, as
// the guest system itself reports them (FR-060).
//
// It runs a fixed command that only reads a file, and never starts the instance.
// The answer comes from the guest, so it is treated as untrusted text.
func (c Client) GuestOS(ctx context.Context, name string) (string, error) {
	what := "identify the system of instance " + name
	if err := ValidateName(name); err != nil {
		return "", &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}

	// --start=false forbids starting a stopped instance, and --workdir=/ avoids
	// depending on a directory of the host. The name was validated, so it cannot
	// be read as a flag.
	output, err := c.query(ctx, what, maxOSReleaseBytes,
		"shell", "--start=false", "--workdir=/", name, "cat", "/etc/os-release")
	if err != nil {
		return "", err
	}
	if guest := guestName(output); guest != "" {
		return guest, nil
	}
	return "", unreadableOutput(what, errors.New("no system name in os-release"))
}

// guestName reads PRETTY_NAME, or NAME and VERSION_ID, from an os-release file.
func guestName(osRelease []byte) string {
	values := map[string]string{}
	for line := range bytes.Lines(osRelease) {
		key, value, found := strings.Cut(strings.TrimSpace(string(line)), "=")
		if found {
			values[key] = sanitize(strings.Trim(value, `"'`))
		}
	}
	if pretty := values["PRETTY_NAME"]; pretty != "" {
		return pretty
	}
	return strings.TrimSpace(values["NAME"] + " " + values["VERSION_ID"])
}

// sanitize removes control characters and limits the length of a text.
func sanitize(text string) string {
	var clean []rune
	for _, r := range text {
		if unicode.IsPrint(r) && len(clean) < maxGuestNameRunes {
			clean = append(clean, r)
		}
	}
	return strings.TrimSpace(string(clean))
}
