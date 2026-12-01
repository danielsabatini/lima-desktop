package lima

import (
	"path/filepath"
	"strings"
)

// Access holds the non-sensitive connection metadata reported by Lima.
// Private key paths (IdentityFile) are never decoded.
type Access struct {
	User              string
	Hostname          string
	SSHAddress        string
	SSHLocalPort      int
	SSHConfigFile     string
	LoadDotSSHPubKeys bool
	// Known distinguishes an instance whose configuration was reported by Lima
	// from one without configuration metadata.
	Known bool
}

// SSHCommand returns the external ssh command using the instance's ssh.config,
// or false when the target metadata is missing or unsafe to paste into a shell.
func SSHCommand(instance Instance) (string, bool) {
	if ValidateName(instance.Name) != nil || ValidateName(instance.Access.Hostname) != nil {
		return "", false
	}
	cfg := instance.Access.SSHConfigFile
	if !filepath.IsAbs(cfg) || strings.ContainsAny(cfg, "\r\n\x00") {
		return "", false
	}
	return "ssh -F " + shellQuote(cfg) + " " + instance.Access.Hostname, true
}
