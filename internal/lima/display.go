package lima

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"lima-desktop/internal/platform"
)

const (
	// displayVNC, displayVZ and displayNone are the values of video.display that
	// the application sets: VNC for QEMU, the window opened by Lima for vz, and
	// none to turn the display off.
	displayVNC  = "vnc"
	displayVZ   = "vz"
	displayNone = "none"
	// displayFile and passwordFile are where Lima keeps the VNC session of a
	// running instance. They have no public contract: see research R3 of
	// specs/015-instance-display.
	displayFile  = "vncdisplay"
	passwordFile = "vncpassword"
	// vncBasePort is the TCP port of display 0.
	vncBasePort = 5900
	// maxDisplayNumber is the highest display that Lima may use.
	maxDisplayNumber = 99
	// maxSessionFileBytes limits what is read from the files of Lima.
	maxSessionFileBytes = 64
	// localhost is the only address of a VNC display.
	localhost = "127.0.0.1"
)

// DisplaySession is how to connect to the VNC display of a running instance.
type DisplaySession struct {
	Host     string
	Port     int
	Password string
}

// URL is the address of the display, without the password.
func (s DisplaySession) URL() string {
	return "vnc://" + s.Host + ":" + strconv.Itoa(s.Port)
}

// String never includes the password, so a session can be logged by mistake.
func (s DisplaySession) String() string {
	return s.URL()
}

// regularFile reports whether path is a regular file, not a link to one.
func regularFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

// hasDisplaySession reports whether Lima offers the VNC display now.
func hasDisplaySession(dir string) bool {
	return filepath.IsAbs(dir) &&
		regularFile(filepath.Join(dir, displayFile)) && regularFile(filepath.Join(dir, passwordFile))
}

// readSessionFile reads a small regular file of Lima, without following links.
func readSessionFile(dir, name string) (string, error) {
	path := filepath.Join(dir, name)
	if !regularFile(path) {
		return "", fmt.Errorf("%s is not available", name)
	}
	file, err := os.Open(path) //nolint:gosec // a file of the instance, checked above
	if err != nil {
		return "", fmt.Errorf("%s is not available", name)
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maxSessionFileBytes+1))
	if err != nil || len(content) > maxSessionFileBytes {
		return "", fmt.Errorf("%s cannot be read", name)
	}
	return string(content), nil
}

// ReadDisplaySession reads and validates the VNC session that Lima offers in the
// directory of a running instance. The address must be the local one.
func ReadDisplaySession(dir string) (DisplaySession, error) {
	if !filepath.IsAbs(dir) {
		return DisplaySession{}, errors.New("the instance directory is not absolute")
	}
	address, err := readSessionFile(dir, displayFile)
	if err != nil {
		return DisplaySession{}, err
	}
	host, number, found := strings.Cut(strings.TrimSpace(address), ":")
	display, convErr := strconv.Atoi(number)
	if !found || host != localhost || convErr != nil || display < 0 || display > maxDisplayNumber ||
		strconv.Itoa(display) != number {
		return DisplaySession{}, errors.New("the display address is not the local one")
	}
	password, err := readSessionFile(dir, passwordFile)
	if err != nil {
		return DisplaySession{}, err
	}
	password = strings.TrimRight(password, "\r\n")
	if password == "" || strings.ContainsFunc(password, func(r rune) bool { return !unicode.IsGraphic(r) || r == ' ' }) {
		return DisplaySession{}, errors.New("the display password is not valid")
	}
	return DisplaySession{Host: host, Port: vncBasePort + display, Password: password}, nil
}

// DisplayCommand returns the command that opens the display of a running
// instance and the file where Lima keeps its password, which is never part of
// the command.
func DisplayCommand(instance Instance) (command, passwordPath string, ok bool) {
	if instance.Display != displayVNC || !instance.DisplayActive || ValidateName(instance.Name) != nil ||
		!filepath.IsAbs(instance.Dir) || filepath.Base(instance.Dir) != instance.Name {
		return "", "", false
	}
	session, err := ReadDisplaySession(instance.Dir)
	if err != nil {
		return "", "", false
	}
	return platform.ViewerCommandLine(session.URL()), filepath.Join(instance.Dir, passwordFile), true
}

// GuestGraphics asks a running Linux instance whether its kernel offers a
// graphics device, without which the display shows text only.
func (c Client) GuestGraphics(ctx context.Context, name string) (bool, error) {
	what := "check the graphics of instance " + name
	if err := ValidateName(name); err != nil {
		return false, &Error{Context: what, Cause: "the instance name is not valid", Err: err}
	}
	// --start=false forbids starting a stopped instance. The answer is printed,
	// so that a failure of the command is never taken for "no".
	output, err := c.query(ctx, what, maxOSReleaseBytes,
		"shell", "--start=false", "--workdir=/", name, "sh", "-c",
		"if [ -d /dev/dri ]; then echo yes; else echo no; fi")
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(string(output)) {
	case "yes":
		return true, nil
	case "no":
		return false, nil
	default:
		return false, unreadableOutput(what, errors.New("unexpected answer"))
	}
}
