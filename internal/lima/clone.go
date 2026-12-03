package lima

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// pinnedHostKeyFile is where Lima 2.3.0 keeps the SSH host key that the guest
// presented on its first boot. A clone inherits it, so a copy with new keys can
// only start without it. The file has no public contract: see research R9 of
// specs/012-instance-clone.
const pinnedHostKeyFile = "ssh.known_hosts"

// resetScript gives the guest a new identity once; @TOKEN@ tells the clones apart.
//
//go:embed reset-identity.sh
var resetScript string

var resetTokenPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// CloneRequest describes a copy of a stopped instance under a new name.
type CloneRequest struct {
	Name    string
	NewName string
	// ResetToken, when not empty, asks for a new machine and SSH identity on the
	// first start of the copy. It is 16 hexadecimal digits, new for each clone.
	ResetToken string
	// CopyDir is the directory Lima creates for the copy. It is required to
	// reset the identity.
	CopyDir string
	// Disks are the additional disks copied for the copy, which uses the copies.
	// DisksDir is the absolute directory of the disks of Lima.
	Disks    []DiskCopy
	DisksDir string
}

func (r CloneRequest) validate() error {
	if err := r.validateDisks(); err != nil {
		return err
	}
	switch {
	case ValidateName(r.Name) != nil:
		return errors.New("the instance name is not valid")
	case ValidateName(r.NewName) != nil:
		return errors.New("the name of the copy is not valid")
	case r.NewName == r.Name:
		return errors.New("the name of the copy must be different")
	case r.ResetToken == "":
		return nil
	case !resetTokenPattern.MatchString(r.ResetToken):
		return errors.New("the identity reset token is not valid")
	case !filepath.IsAbs(r.CopyDir) || filepath.Base(r.CopyDir) != r.NewName:
		return errors.New("the directory of the copy is not known")
	default:
		return nil
	}
}

// resetExpression is the yq expression that adds the reset script to the copy.
func (r CloneRequest) resetExpression() (string, error) {
	provision := []map[string]string{{
		"mode": "boot", "script": strings.Replace(resetScript, "@TOKEN@", r.ResetToken, 1),
	}}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	// The characters of the script stay readable in the command shown.
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(provision); err != nil {
		return "", err
	}
	return ".provision += " + strings.TrimSuffix(encoded.String(), "\n"), nil
}

// CloneCommand returns the CLI command that does what Clone does, or false if
// the request is incomplete or unsafe.
func CloneCommand(request CloneRequest) (string, bool) {
	if request.validate() != nil {
		return "", false
	}
	var steps []string
	for _, args := range request.diskImports() {
		steps = append(steps, "limactl disk import "+args[3]+" "+shellQuote(args[4]))
	}
	words := []string{"limactl", "clone"}
	for _, expression := range request.diskExpressions() {
		words = append(words, "--set", shellQuote(expression))
	}
	if request.ResetToken != "" {
		expression, err := request.resetExpression()
		if err != nil {
			return "", false
		}
		words = append(words, "--set", shellQuote(expression))
	}
	steps = append(steps, strings.Join(append(words, request.Name, request.NewName), " "))
	if request.ResetToken != "" {
		steps = append(steps, "rm -f "+shellQuote(filepath.Join(request.CopyDir, pinnedHostKeyFile)))
	}
	return strings.Join(steps, " && "), true
}

// Clone copies a stopped instance and waits for limactl to finish. The copy is
// never started, nor is the source changed. To reset the identity, the copy also
// gets a boot script and loses the host key pinned for the source.
func (c Client) Clone(ctx context.Context, request CloneRequest, progress ProgressFunc) (Diagnostic, error) {
	what := "clone instance " + request.Name
	if err := request.validate(); err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}
	args := []string{"clone"}
	for _, expression := range request.diskExpressions() {
		args = append(args, "--set", expression)
	}
	if request.ResetToken != "" {
		expression, err := request.resetExpression()
		if err != nil {
			return Diagnostic{}, &Error{Context: what, Cause: "the identity reset could not be prepared", Err: err}
		}
		args = append(args, "--set", expression)
	}
	copied, diagnostic, err := c.copyCloneDisks(ctx, what, request, progress)
	if err != nil {
		return diagnostic, err
	}
	if len(copied) > 0 && progress != nil {
		progress(Step{Key: "clone-instance", Text: "Cloning instance " + request.Name})
	}
	// "--" ends the flags so the instance names can never be read as flags.
	args = append(args, "--", request.Name, request.NewName)
	result, err := c.Runner.Run(ctx, c.lifecycle(args, progress))
	diagnostic = NewDiagnostic(result, c.Redactor)
	if err != nil && (result.ExitCode != 0 || !errors.Is(err, ErrOutputTooLarge)) {
		return diagnostic, &Error{
			Context: what, Cause: c.cause(result, err), Retryable: true,
			SuggestedAction: copiedDisksAction(copied), Err: err,
		}
	}
	if request.ResetToken == "" {
		return diagnostic, nil
	}
	err = removePinnedHostKey(request.CopyDir)
	if err == nil {
		return diagnostic, nil
	}
	suggestion := "Delete the copy " + request.NewName + " before trying again"
	if len(copied) > 0 {
		suggestion += ". " + copiedDisksAction(copied)
	}
	return diagnostic, &Error{
		Context: what, Cause: "the copy was made, but the host key inherited from the source was not removed",
		SuggestedAction: suggestion, Err: err,
	}
}

// removePinnedHostKey removes the pinned key of the instance in dir, and nothing
// else. An instance without one needs nothing.
func removePinnedHostKey(dir string) error {
	root, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !root.IsDir() {
		return errors.New("the directory of the copy is not a directory")
	}
	if err := os.Remove(filepath.Join(dir, pinnedHostKeyFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
