package lima

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// EditRequest describes changes to the configuration of a stopped instance.
// Nil fields are left untouched by Lima. When NewName is non-empty, "limactl
// rename" is used so renaming and resource changes happen in one command.
type EditRequest struct {
	Name      string
	NewName   string
	CPUs      *int
	MemoryGiB *int
	DiskGiB   *int
	// ShareHome, when non-nil, sets the mounts to Home read-only (true) or
	// removes all mounts (false).
	ShareHome *bool
	Home      string
	// Display, when not empty, sets video.display: "vnc" (QEMU), "vz" (vz) or "none".
	Display string
	// AttachDisks and DetachDisks name the Lima disks to add to and remove from
	// additionalDisks. Only those entries change: the others, and their options,
	// stay as they are.
	AttachDisks []string
	DetachDisks []string
	// AttachNetworks and DetachNetworks name the networks of Lima to add to and
	// remove from networks, in the same way.
	AttachNetworks []string
	DetachNetworks []string
}

// validNames checks what is attached and detached. The names are written into a
// yq expression, so only valid identifiers may enter, each at most once.
func validNames(attach, detach []string) bool {
	seen := map[string]bool{}
	for _, name := range slices.Concat(attach, detach) {
		if ValidateName(name) != nil || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

func (r EditRequest) validate() error {
	switch {
	case ValidateName(r.Name) != nil:
		return errors.New("the instance name is not valid")
	case r.NewName != "" && ValidateName(r.NewName) != nil:
		return errors.New("the new instance name is not valid")
	case r.NewName != "" && r.NewName == r.Name:
		return errors.New("the new instance name must be different")
	case r.Display != "" && r.Display != displayVNC && r.Display != displayVZ && r.Display != displayNone:
		return errors.New("the display is not valid")
	case !validNames(r.AttachDisks, r.DetachDisks):
		return errors.New("the disks to attach or detach are not valid")
	case !validNames(r.AttachNetworks, r.DetachNetworks):
		return errors.New("the networks to connect or disconnect are not valid")
	case r.empty():
		return errors.New("no changes were requested")
	case r.CPUs != nil && *r.CPUs < 1:
		return errors.New("an instance needs at least 1 CPU")
	case r.MemoryGiB != nil && *r.MemoryGiB < 1:
		return errors.New("an instance needs at least 1 GiB of memory")
	case r.DiskGiB != nil && (*r.DiskGiB < MinimumDiskGiB || *r.DiskGiB > MaximumDiskGiB):
		return errors.New("the disk size is not valid")
	case r.ShareHome != nil && *r.ShareHome && !Shareable(r.Home):
		return errors.New("the home folder cannot be shared")
	default:
		return nil
	}
}

// empty reports a request that changes nothing.
func (r EditRequest) empty() bool {
	return r.NewName == "" && r.CPUs == nil && r.MemoryGiB == nil && r.DiskGiB == nil && r.ShareHome == nil &&
		r.Display == "" && len(r.AttachDisks)+len(r.DetachDisks) == 0 &&
		len(r.AttachNetworks)+len(r.DetachNetworks) == 0
}

func (r EditRequest) flags(quoteHome bool) []string {
	return append(r.resourceFlags(quoteHome), r.setFlags(quoteHome)...)
}

// resourceFlags are the flags of limactl for resources and shared folders.
func (r EditRequest) resourceFlags(quoteHome bool) []string {
	var flags []string
	if r.CPUs != nil {
		flags = append(flags, "--cpus="+strconv.Itoa(*r.CPUs))
	}
	if r.MemoryGiB != nil {
		flags = append(flags, "--memory="+strconv.Itoa(*r.MemoryGiB))
	}
	if r.DiskGiB != nil {
		flags = append(flags, "--disk="+strconv.Itoa(*r.DiskGiB))
	}
	switch {
	case r.ShareHome == nil:
	case *r.ShareHome:
		flags = append(flags, "--mount-only="+quoteIf(quoteHome, r.Home))
	default:
		flags = append(flags, "--mount-none")
	}
	return flags
}

// setFlags are the yq expressions, each after its "--set": the display, then
// the disks and the networks attached and detached.
func (r EditRequest) setFlags(quote bool) []string {
	var expressions []string
	if r.Display != "" {
		// The value is one of three fixed words, so it needs no escaping.
		expressions = append(expressions, `.video.display="`+r.Display+`"`)
	}
	for _, name := range r.AttachDisks {
		expressions = append(expressions, `.additionalDisks = (.additionalDisks // []) + [{"name": "`+name+`"}]`)
	}
	for _, name := range r.DetachDisks {
		expressions = append(expressions, `del(.additionalDisks[] | select(. == "`+name+`" or .name == "`+name+`"))`)
	}
	for _, name := range r.AttachNetworks {
		expressions = append(expressions, `.networks = (.networks // []) + [{"lima": "`+name+`"}]`)
	}
	for _, name := range r.DetachNetworks {
		expressions = append(expressions, `del(.networks[] | select(.lima == "`+name+`"))`)
	}
	flags := make([]string, 0, 2*len(expressions))
	for _, expression := range expressions {
		flags = append(flags, "--set", quoteIf(quote, expression))
	}
	return flags
}

// quoteIf quotes text for a shell when asked to.
func quoteIf(quote bool, text string) string {
	if quote {
		return shellQuote(text)
	}
	return text
}

// EditCommand returns the CLI command for the requested changes ("limactl edit"
// or "limactl rename"), or false if the request is empty or unsafe.
func EditCommand(request EditRequest) (string, bool) {
	if request.validate() != nil {
		return "", false
	}
	verb := "edit"
	targets := []string{request.Name}
	if request.NewName != "" {
		verb = "rename"
		targets = append(targets, request.NewName)
	}
	words := append([]string{"limactl", verb}, request.flags(true)...)
	return strings.Join(append(words, targets...), " "), true
}

// Edit changes the settings (and optionally the name) of a stopped instance and
// waits for limactl to finish.
func (c Client) Edit(ctx context.Context, request EditRequest, progress ProgressFunc) (Diagnostic, error) {
	verb := "edit"
	targets := []string{request.Name}
	if request.NewName != "" {
		verb = "rename"
		targets = append(targets, request.NewName)
	}
	what := verb + " instance " + request.Name
	if err := request.validate(); err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}

	// "--" ends the flags so the instance names can never be read as flags.
	args := append([]string{verb}, request.flags(false)...)
	args = append(args, "--")
	args = append(args, targets...)
	result, err := c.Runner.Run(ctx, c.lifecycle(args, progress))
	diagnostic := NewDiagnostic(result, c.Redactor)
	if err == nil || (result.ExitCode == 0 && errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, nil
	}
	return diagnostic, &Error{
		Context: what, Cause: c.cause(result, err), Retryable: true,
		SuggestedAction: "Check the diagnostic details and try again", Err: err,
	}
}
