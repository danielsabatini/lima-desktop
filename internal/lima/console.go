package lima

import (
	"errors"
	"path/filepath"
	"strings"
)

// SerialConsoleFlag selects the embedded serial console mode in the binary.
const SerialConsoleFlag = "--serial-console"

// ConsoleRequest identifies an instance and the binary that connects to its
// QEMU serial.sock in an external terminal.
type ConsoleRequest struct {
	Name       string
	Dir        string
	Executable string
}

// Args returns the executable followed by the separate arguments for the
// embedded serial console connector.
func (r ConsoleRequest) Args() ([]string, error) {
	if err := ValidateName(r.Name); err != nil {
		return nil, errors.New("the instance name is not valid")
	}
	if !filepath.IsAbs(r.Executable) {
		return nil, errors.New("the application executable path is not absolute")
	}
	if !filepath.IsAbs(r.Dir) || filepath.Base(r.Dir) != r.Name {
		return nil, errors.New("the instance directory is not valid")
	}
	return []string{r.Executable, SerialConsoleFlag, r.Name, r.Dir}, nil
}

// ConsoleCommand returns the socat command documented by Lima Internals to
// connect to a QEMU instance's serial.sock, or false if unavailable or unsafe.
func ConsoleCommand(instance Instance) (string, bool) {
	if instance.VMType != "qemu" || ValidateName(instance.Name) != nil {
		return "", false
	}
	if !filepath.IsAbs(instance.Dir) || filepath.Base(instance.Dir) != instance.Name {
		return "", false
	}
	if strings.ContainsAny(instance.Dir, "\r\n\x00") {
		return "", false
	}
	socket := filepath.Join(instance.Dir, "serial.sock")
	return "socat -,echo=0,icanon=0 unix-connect:" + shellQuote(socket), true
}
