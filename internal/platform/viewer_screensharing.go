package platform

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// On macOS the VNC display of a QEMU instance opens in Screen Sharing, which
// comes with the system. It reads a .vncloc file, a property list with the
// address of the display, so the password travels in a private file and never
// in the arguments of a process (research R8 of specs/036-macos-support, checked
// against the VNC server of QEMU).
const (
	screenSharingApp = "/System/Applications/Utilities/Screen Sharing.app"
	openProgram      = "/usr/bin/open"
	// displayDirPrefix names the private directories of the connection files.
	displayDirPrefix = "lima-desktop-display-"
	// screenSharingReadDelay is how long the file stays after Screen Sharing is
	// asked to open it: "open" returns before the application reads the file.
	screenSharingReadDelay = 30 * time.Second
	// staleDisplayAge is how long a directory that was never removed is kept. It
	// is short because the file holds a password and is needed for seconds.
	staleDisplayAge = 10 * time.Minute
)

// findScreenSharing returns the path of Screen Sharing, and whether it is
// installed.
func findScreenSharing(stat func(string) (fs.FileInfo, error)) (string, bool) {
	info, err := stat(screenSharingApp)
	if err != nil || !info.IsDir() {
		return "", false
	}
	return screenSharingApp, true
}

// screenSharingOpenCommand is the command that opens a .vncloc in Screen
// Sharing. The file is the only variable part, as a single argument.
func screenSharingOpenCommand(file string) (program string, args []string) {
	return openProgram, []string{"-a", screenSharingApp, file}
}

// screenSharingDeps are the parts of the system the viewer depends on, so that
// tests neither open an application nor wait.
type screenSharingDeps struct {
	// parent is the directory where the private directory of the file is made.
	parent string
	now    time.Time
	// launch asks Screen Sharing to open the file.
	launch func(ctx context.Context, file string) error
	// later runs remove after the delay in which Screen Sharing reads the file.
	later func(delay time.Duration, remove func())
}

func openMacViewer(ctx context.Context, name, host string, port int, password string) error {
	return openScreenSharing(ctx, screenSharingDeps{
		parent: os.TempDir(),
		now:    time.Now(),
		launch: launchScreenSharing,
		later:  func(delay time.Duration, remove func()) { time.AfterFunc(delay, remove) },
	}, name, host, port, password)
}

func launchScreenSharing(ctx context.Context, file string) error {
	program, args := screenSharingOpenCommand(file)
	//nolint:gosec // G204: the program is fixed and the file was made by the application.
	output, err := exec.CommandContext(ctx, program, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func openScreenSharing(
	ctx context.Context, deps screenSharingDeps, name, host string, port int, password string,
) error {
	if err := checkConnection(name, host, port, password); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	removeStaleDisplayDirs(deps.parent, deps.now)

	content, err := vnclocContent(host, port, password)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(deps.parent, displayDirPrefix) // Mode 0700.
	if err != nil {
		return fmt.Errorf("create the connection directory: %w", err)
	}
	file := filepath.Join(dir, "display.vncloc")
	if err := writePrivate(file, content); err != nil {
		_ = os.RemoveAll(dir)
		return err
	}
	if err := deps.launch(ctx, file); err != nil {
		_ = os.RemoveAll(dir)
		return fmt.Errorf("open Screen Sharing: %w", err)
	}
	deps.later(screenSharingReadDelay, func() { _ = os.RemoveAll(dir) })
	return nil
}

// vnclocContent is the property list that Screen Sharing opens. The password is
// the password part of the URL, with an empty user name, as VNC has no users;
// the URL escapes its own special characters, and the XML escapes the rest.
func vnclocContent(host string, port int, password string) (string, error) {
	address := url.URL{
		Scheme: "vnc",
		User:   url.UserPassword("", password),
		Host:   net.JoinHostPort(host, strconv.Itoa(port)),
	}
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(address.String())); err != nil {
		return "", fmt.Errorf("write the connection file: %w", err)
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>URL</key><string>` + escaped.String() + `</string></dict></plist>
`, nil
}

// removeStaleDisplayDirs deletes the connection directories that were never
// removed, for example after the application was closed within the delay.
func removeStaleDisplayDirs(parent string, now time.Time) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), displayDirPrefix) {
			continue
		}
		if info, err := entry.Info(); err == nil && now.Sub(info.ModTime()) > staleDisplayAge {
			_ = os.RemoveAll(filepath.Join(parent, entry.Name()))
		}
	}
}

// checkConnection validates the data of a display before it is written to a
// file: only the local address, a port of a VNC display, and text that cannot
// add lines or control characters.
func checkConnection(name, host string, port int, password string) error {
	switch {
	case host != localAddress:
		return errors.New("only the local display can be opened")
	case port < vncPortFirst || port > vncPortLast:
		return errors.New("the display port is not valid")
	case !printable(name) || !printable(password) || password == "":
		return errors.New("the connection data is not valid")
	}
	return nil
}
