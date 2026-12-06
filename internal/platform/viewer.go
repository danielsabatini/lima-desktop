package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

const (
	viewerProgram = "remote-viewer"
	// vncPortFirst and vncPortLast are the TCP ports of the displays 0 to 99.
	vncPortFirst = 5900
	vncPortLast  = 5999
	localAddress = "127.0.0.1"
)

// FindViewer returns the path of the program that shows a VNC display, and
// whether it is installed.
func FindViewer() (string, bool) {
	return findViewer(exec.LookPath)
}

func findViewer(lookup func(string) (string, error)) (string, bool) {
	path, err := lookup(viewerProgram)
	if err != nil || !filepath.IsAbs(path) {
		return "", false
	}
	return path, true
}

// OpenViewer shows the VNC display of an instance in the viewer, already
// authenticated: the password travels in a private file, never in the arguments
// of the process. A successful return only means that the viewer started.
func OpenViewer(ctx context.Context, name, host string, port int, password string) error {
	return openViewer(ctx, exec.LookPath, runtimeDir(), name, host, port, password)
}

// runtimeDir is the directory of the user for short-lived files, or "" to use
// the temporary directory.
func runtimeDir() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(dir) {
		return dir
	}
	return ""
}

func openViewer(
	ctx context.Context, lookup func(string) (string, error), parent, name, host string, port int, password string,
) error {
	path, ok := findViewer(lookup)
	if !ok {
		return errors.New("remote-viewer is not installed")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	dir, file, err := writeConnectionFile(parent, name, host, port, password)
	if err != nil {
		return err
	}

	// Do not bind the lifetime of the viewer to the window's context.
	cmd := exec.Command(path, file) //nolint:gosec // G204: the program was looked up and the only argument is our file.
	DetachProcess(cmd)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(dir)
		return err
	}
	go func() {
		// The viewer removes the file when it reads it; the directory goes when it ends.
		_ = cmd.Wait()
		_ = os.RemoveAll(dir)
	}()
	return nil
}

// writeConnectionFile writes the connection file of the viewer in a new private
// directory and returns both. Only the local address is accepted.
func writeConnectionFile(parent, name, host string, port int, password string) (dir, file string, err error) {
	switch {
	case host != localAddress:
		return "", "", errors.New("only the local display can be opened")
	case port < vncPortFirst || port > vncPortLast:
		return "", "", errors.New("the display port is not valid")
	case !printable(name) || !printable(password) || password == "":
		return "", "", errors.New("the connection data is not valid")
	}
	dir, err = os.MkdirTemp(parent, "lima-desktop-display-") // Mode 0700.
	if err != nil {
		return "", "", fmt.Errorf("create the connection directory: %w", err)
	}
	file = filepath.Join(dir, "display.vv")
	content := "[virt-viewer]\ntype=vnc\nhost=" + host + "\nport=" + strconv.Itoa(port) +
		"\npassword=" + password + "\ntitle=" + name + "\ndelete-this-file=1\n"
	if err := writePrivate(file, content); err != nil {
		_ = os.RemoveAll(dir)
		return "", "", err
	}
	return dir, file, nil
}

// writePrivate creates a file that only the user can read, and never replaces one.
func writePrivate(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // a new file in our directory
	if err != nil {
		return fmt.Errorf("create the connection file: %w", err)
	}
	_, writeErr := f.WriteString(content)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return fmt.Errorf("write the connection file: %w", err)
	}
	return nil
}

// printable reports a text without spaces at the ends, line breaks or control
// characters, which could add lines to the connection file.
func printable(text string) bool {
	return text == strings.TrimSpace(text) &&
		!strings.ContainsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' || !unicode.IsPrint(r) })
}
