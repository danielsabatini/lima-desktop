package platform

import "strings"

// qemuArchitectures maps a Go architecture name to the name used by QEMU.
// It is read only.
var qemuArchitectures = map[string]string{
	"amd64":   "x86_64",
	"arm":     "arm",
	"arm64":   "aarch64",
	"ppc64le": "ppc64",
	"riscv64": "riscv64",
	"s390x":   "s390x",
}

// QEMUBinary returns the QEMU system emulator that Lima runs for the given Go
// architecture. The result is a name to search in PATH or a path; ok is false
// if the architecture is not supported.
//
// Lima lets the QEMU_SYSTEM_<ARCH> environment variable replace the binary, and
// the value may carry extra arguments, so only its first token is returned.
// getenv is normally os.Getenv.
func QEMUBinary(goarch string, getenv func(string) string) (binary string, ok bool) {
	arch, ok := qemuArchitectures[goarch]
	if !ok {
		return "", false
	}

	if fields := strings.Fields(getenv("QEMU_SYSTEM_" + strings.ToUpper(arch))); len(fields) > 0 {
		return fields[0], true
	}
	return "qemu-system-" + arch, true
}
