package lima

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Limits of the disk of a new instance, in GiB.
const (
	MinimumDiskGiB = 5
	MaximumDiskGiB = 100_000
)

// templatePattern accepts the names of the templates distributed with Lima. A
// valid name is never a flag, a relative path, an address or an internal
// template, which starts with "_".
var templatePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(?:/[A-Za-z0-9][A-Za-z0-9._-]*)*$`)

// plainShellWord matches text that a shell reads as written.
var plainShellWord = regexp.MustCompile(`^[A-Za-z0-9/._-]+$`)

// CreateRequest describes a new instance.
type CreateRequest struct {
	Name string
	// Template is the name of a template of Lima, without the "template:" prefix.
	Template  string
	CPUs      int
	MemoryGiB int
	DiskGiB   int
	// ShareHome is a folder of the host that the instance may read, or empty for
	// none.
	ShareHome string
	Image     string
	ImageArch string
}

// Shareable reports whether a folder can be given to limactl without being read
// as something else: its flag holds a comma separated list in which the suffix
// ":w" allows writing.
func Shareable(dir string) bool {
	return filepath.IsAbs(dir) && !strings.ContainsAny(dir, ",:\"\r\n")
}

// validate returns what makes a request unsafe or impossible.
func (r CreateRequest) validate() error {
	switch {
	case ValidateName(r.Name) != nil:
		return errors.New("the instance name is not valid")
	case !templatePattern.MatchString(r.Template):
		return errors.New("the template name is not valid")
	case r.CPUs < 1 || r.MemoryGiB < 1:
		return errors.New("an instance needs at least 1 CPU and 1 GiB of memory")
	case r.DiskGiB < MinimumDiskGiB || r.DiskGiB > MaximumDiskGiB:
		return errors.New("the disk size is not valid")
	case r.ShareHome != "" && !Shareable(r.ShareHome):
		return errors.New("the home folder cannot be shared")
	case r.Image != "" || r.ImageArch != "":
		if !imageArchPattern.MatchString(r.ImageArch) {
			return errors.New("the installation image architecture is not valid")
		}
		if _, problem := ImagePathProblem(r.Image, ""); problem != "" {
			return errors.New(problem)
		}
	}
	return nil
}

// flags returns the flags of "limactl create". One of the sharing flags is always
// present, because templates may share folders, some of them writable.
func (r CreateRequest) flags() []string {
	mount := "--mount-none"
	if r.ShareHome != "" {
		// Without the suffix ":w" the folder is read only.
		mount = "--mount-only=" + r.ShareHome
	}
	flags := []string{
		"--name=" + r.Name,
		"--cpus=" + strconv.Itoa(r.CPUs),
		"--memory=" + strconv.Itoa(r.MemoryGiB),
		"--disk=" + strconv.Itoa(r.DiskGiB),
		mount,
	}
	if r.Image != "" {
		flags = append(flags, "--set="+imageExpression(r.ImageArch, r.Image))
	}
	return flags
}

// CreateCommand returns the command a user can type to create the instance
// (FR-008). ok is false for a request that would be refused.
func CreateCommand(request CreateRequest, home string) (command string, ok bool) {
	if request.validate() != nil {
		return "", false
	}
	request.Image = relativeImagePath(request.Image, home)
	words := []string{"limactl", "create"}
	for _, flag := range request.flags() {
		key, value, found := strings.Cut(flag, "=")
		if found {
			flag = key + "=" + shellQuote(value)
		}
		words = append(words, flag)
	}
	return strings.Join(append(words, "template:"+request.Template), " "), true
}

// shellQuote writes text as a single word of a POSIX shell.
func shellQuote(text string) string {
	if plainShellWord.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// ForceDeleteCommand returns the command that removes an instance in any state.
// The application only shows it and never runs it. ok is false for a name that is
// not safe to paste into a shell.
func ForceDeleteCommand(name string) (command string, ok bool) {
	if ValidateName(name) != nil {
		return "", false
	}
	return "limactl delete --force " + name, true
}

// Create creates a stopped instance from a template of Lima and waits for limactl
// to finish. Like Do, it is not cancelled by ctx.
func (c Client) Create(
	ctx context.Context, request CreateRequest, progress ProgressFunc,
) (Diagnostic, error) {
	return c.create(ctx, request, "template:"+request.Template, progress)
}

// create runs the creation with the template found at location.
func (c Client) create(
	ctx context.Context, request CreateRequest, location string, progress ProgressFunc,
) (Diagnostic, error) {
	what := "create instance " + request.Name
	if err := request.validate(); err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}

	args := append([]string{"create"}, request.flags()...)
	// "--" ends the flags, so the template can never be read as one.
	args = append(args, "--", location)
	result, err := c.Runner.Run(ctx, c.lifecycle(args, progress))
	diagnostic := NewDiagnostic(result, c.Redactor)
	if err == nil || (result.ExitCode == 0 && errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, nil
	}

	cause := c.cause(result, err)
	return diagnostic, &Error{
		Context: what, Cause: cause, Retryable: true, Err: err,
		SuggestedAction: templateSuggestion(cause, "Check the diagnostic details and try again"),
	}
}

// templateSuggestion explains the failure of the Lima 2.0.0 archives, which do
// not include the files its templates refer to.
func templateSuggestion(cause, otherwise string) string {
	if strings.Contains(cause, `template "_images/`) {
		return "Update Lima to 2.0.1 or later"
	}
	return otherwise
}
