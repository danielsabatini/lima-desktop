package platform

import (
	"os/exec"
	"syscall"
)

// DetachProcess makes cmd start in a new process group. Console signals sent to
// the application then do not reach the child, so closing the application does
// not interrupt a virtual machine operation (FR-047).
//
// It must be called before cmd is started.
func DetachProcess(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= syscall.CREATE_NEW_PROCESS_GROUP
}
