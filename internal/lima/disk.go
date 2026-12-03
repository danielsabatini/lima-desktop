package lima

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MinimumDiskSizeGiB is the smallest disk that the application creates. Lima
// accepts a size of zero and then writes an unreadable disk.
const MinimumDiskSizeGiB = 1

// Disk is an additional disk managed by Lima ("limactl disk"). It is not the
// disk of an instance.
type Disk struct {
	// Name identifies the disk. It is external input: validate it with
	// ValidateName before passing it to a command.
	Name string
	// Size is the virtual size in bytes.
	Size int64
	// Format is the one Lima reports, which may differ from the one asked for.
	Format string
	// Dir and InstanceDir are redacted: the home folder is written as "~".
	Dir string
	// Instance is the instance that holds the disk locked, or "".
	Instance    string
	InstanceDir string
	MountPoint  string
}

// Locked reports a disk that an instance holds.
func (d Disk) Locked() bool {
	return d.Instance != ""
}

// diskEntry lists the fields of "limactl disk list --json" that are decoded.
type diskEntry struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	Format      string `json:"format"`
	Dir         string `json:"dir"`
	Instance    string `json:"instance"`
	InstanceDir string `json:"instanceDir"`
	MountPoint  string `json:"mountPoint"`
}

// Disks runs "limactl disk list --json". It returns every disk or an error,
// never a partial list, which could make an existing disk look deleted.
func (c Client) Disks(ctx context.Context) ([]Disk, error) {
	const what = "list disks"
	output, err := c.query(ctx, what, maxListBytes, "disk", "list", "--json")
	if err != nil {
		return nil, err
	}
	var disks []Disk
	// The output has one JSON object per line.
	for line := range bytes.Lines(output) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var entry diskEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, unreadableOutput(what, fmt.Errorf("disk %d: %w", len(disks)+1, err))
		}
		if entry.Name == "" {
			return nil, unreadableOutput(what, fmt.Errorf("disk %d: the name is missing", len(disks)+1))
		}
		disks = append(disks, Disk{
			Name: entry.Name, Size: entry.Size, Format: entry.Format,
			Dir:      c.Redactor.Redact(entry.Dir),
			Instance: entry.Instance, InstanceDir: c.Redactor.Redact(entry.InstanceDir),
			MountPoint: entry.MountPoint,
		})
	}
	return disks, nil
}

// DiskRequest creates, resizes, deletes or unlocks a disk.
type DiskRequest struct {
	Name   string
	Action Action
	// SizeGiB is required by ActionCreate and ActionDiskResize, and must be zero
	// for the others.
	SizeGiB int
}

func (r DiskRequest) validate() (verb string, err error) {
	switch r.Action {
	case ActionCreate:
		verb = "create"
	case ActionDiskResize:
		verb = "resize"
	case ActionDelete:
		verb = "delete"
	case ActionDiskUnlock:
		verb = "unlock"
	default:
		return "", errors.New("the action is not a disk action")
	}
	sized := r.Action == ActionCreate || r.Action == ActionDiskResize
	switch {
	case ValidateName(r.Name) != nil:
		return "", errors.New("the disk name is not valid")
	case sized && (r.SizeGiB < MinimumDiskSizeGiB || r.SizeGiB > MaximumDiskGiB):
		return "", errors.New("the disk size is not valid")
	case !sized && r.SizeGiB != 0:
		return "", errors.New("the action takes no size")
	}
	return verb, nil
}

// DiskCommand returns the CLI command of a disk action, or false if the request
// is incomplete or unsafe. Deletion is never forced.
func DiskCommand(request DiskRequest) (string, bool) {
	verb, err := request.validate()
	if err != nil {
		return "", false
	}
	command := "limactl disk " + verb + " " + request.Name
	if request.SizeGiB > 0 {
		command += " --size " + strconv.Itoa(request.SizeGiB) + "GiB"
	}
	return command, true
}

// Disk runs a disk action and waits for limactl to finish. The command is not
// cancelled by ctx and keeps running if the application is closed. The unit is
// always written: without one, Lima reads the size in bytes.
func (c Client) Disk(ctx context.Context, request DiskRequest, progress ProgressFunc) (Diagnostic, error) {
	what := strings.ToLower(string(request.Action)) + " disk " + request.Name
	verb, err := request.validate()
	if err != nil {
		return Diagnostic{}, &Error{Context: what, Cause: err.Error(), Err: err}
	}

	args := []string{"disk", verb}
	if request.SizeGiB > 0 {
		args = append(args, "--size="+strconv.Itoa(request.SizeGiB)+"GiB")
	}
	// "--" ends the flags, so the name can never be read as one.
	args = append(args, "--", request.Name)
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
