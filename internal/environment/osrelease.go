package environment

import (
	"bytes"
	"errors"
	"os"
	"strings"
)

// readOSRelease reads the os-release file from the locations defined by the
// freedesktop.org specification.
func readOSRelease() ([]byte, error) {
	data, err := os.ReadFile("/etc/os-release")
	if err == nil {
		return data, nil
	}
	data, fallbackErr := os.ReadFile("/usr/lib/os-release")
	if fallbackErr != nil {
		return nil, errors.Join(err, fallbackErr)
	}
	return data, nil
}

// distributionIDs returns the ID of the distribution followed by the IDs of the
// families it derives from (ID_LIKE). They are only compared with a fixed list
// and never become part of a command.
func distributionIDs(osRelease []byte) []string {
	var id string
	var like []string
	for line := range bytes.Lines(osRelease) {
		key, value, found := strings.Cut(strings.TrimSpace(string(line)), "=")
		if !found {
			continue
		}
		value = strings.Trim(value, `"'`)
		switch key {
		case "ID":
			id = value
		case "ID_LIKE":
			like = strings.Fields(value)
		}
	}
	if id == "" {
		return like
	}
	return append([]string{id}, like...)
}
