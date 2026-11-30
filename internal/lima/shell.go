package lima

import (
	"errors"
	"path/filepath"
	"strings"
)

// ShellRequest identifies the same Lima installation and instance as the UI.
type ShellRequest struct {
	Name     string
	LimaPath string
}

// Args returns the executable followed by the interactive command's arguments.
func (r ShellRequest) Args() ([]string, error) {
	if !filepath.IsAbs(r.LimaPath) {
		return nil, errors.New("the Lima executable path is not absolute")
	}
	args, err := shellArgs(r.Name)
	if err != nil {
		return nil, err
	}
	return append([]string{r.LimaPath}, args...), nil
}

func shellArgs(name string) ([]string, error) {
	if err := ValidateName(name); err != nil {
		return nil, errors.New("the instance name is not valid")
	}
	// Omitting --start can prompt to start a VM that stopped after revalidation.
	return []string{"shell", "--start=false", "--", name}, nil
}

func shellCommand(name string) (string, bool) {
	args, err := shellArgs(name)
	if err != nil {
		return "", false
	}
	return "limactl " + strings.Join(args, " "), true
}
