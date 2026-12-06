//go:build unix

package platform

import (
	"os/exec"
	"syscall"
)

// DetachProcess makes cmd start in its own process group. Signals sent to the
// application's group, such as Ctrl+C in a terminal, then do not reach the
// child, so closing the application does not interrupt a virtual machine
// operation (FR-047).
//
// It must be called before cmd is started.
func DetachProcess(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}
