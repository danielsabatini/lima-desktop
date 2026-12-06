package lima

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// copyCloneDisks validates every source before creating anything, then imports
// each image so the clone never attaches the disks of the original.
func (c Client) copyCloneDisks(
	ctx context.Context, what string, request CloneRequest, progress ProgressFunc,
) ([]string, Diagnostic, error) {
	for _, disk := range request.Disks {
		if err := checkDiskSource(request.DisksDir, disk.Source); err != nil {
			return nil, Diagnostic{}, &Error{Context: what, Cause: disk.Source + ": " + err.Error(), Err: err}
		}
	}
	var copied []string
	for i, args := range request.diskImports() {
		if ctx.Err() != nil {
			break
		}
		disk := request.Disks[i]
		if progress != nil {
			progress(Step{Key: "copy-disk-" + disk.Target, Text: "Copying disk " + disk.Source + " to " + disk.Target})
		}
		result, err := c.Runner.Run(ctx, Command{Args: args, Detached: true})
		if err != nil && (result.ExitCode != 0 || !errors.Is(err, ErrOutputTooLarge)) {
			return nil, NewDiagnostic(result, c.Redactor), &Error{
				Context: what, Cause: c.cause(result, err), Retryable: true,
				SuggestedAction: copiedDisksAction(copied), Err: err,
			}
		}
		copied = append(copied, disk.Target)
	}
	if err := ctx.Err(); err != nil && len(request.Disks) > 0 {
		return nil, Diagnostic{}, &Error{
			Context: what, Cause: "the clone was interrupted", SuggestedAction: copiedDisksAction(copied), Err: err,
		}
	}
	return copied, Diagnostic{}, nil
}

// diskFile is the file of a disk in its directory. It is internal to Lima,
// which offers no command to copy a disk: see research R1 of
// specs/021-clone-with-disks.
const diskFile = "datadisk"

// checkDiskSource refuses paths outside the disk store and QCOW2 images
// referencing other files: disk import copies the image without flattening it.
func checkDiskSource(disksDir, name string) (checkErr error) {
	root, err := os.OpenRoot(disksDir)
	if err != nil {
		return errors.New("the Lima disk directory cannot be opened")
	}
	defer func() {
		if err := root.Close(); err != nil && checkErr == nil {
			checkErr = errors.New("the Lima disk directory could not be closed")
		}
	}()
	dir, err := root.Lstat(name)
	if err != nil || !dir.IsDir() {
		return errors.New("the disk directory is missing or is not a regular directory")
	}
	path := filepath.Join(name, diskFile)
	info, err := root.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("the disk image is missing or is not a regular file")
	}
	file, err := root.Open(path)
	if err != nil {
		return errors.New("the disk image cannot be opened")
	}
	checkErr = checkIndependentImage(file)
	if err := file.Close(); err != nil && checkErr == nil {
		return errors.New("the disk image could not be closed")
	}
	return checkErr
}

func checkIndependentImage(file io.Reader) error {
	// The QCOW2 header stores the backing filename offset at byte 8 and,
	// for version 3, incompatible feature bits at byte 72.
	var header [80]byte
	n, err := io.ReadFull(file, header[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return errors.New("the disk image header could not be read")
	}
	if n < 4 || string(header[:4]) != "QFI\xfb" {
		return nil
	}
	if n < 72 || (binary.BigEndian.Uint32(header[4:8]) >= 3 && n < len(header)) {
		return errors.New("the QCOW2 header is incomplete")
	}
	if binary.BigEndian.Uint64(header[8:16]) != 0 ||
		binary.BigEndian.Uint32(header[4:8]) >= 3 && binary.BigEndian.Uint64(header[72:80])&4 != 0 {
		return errors.New("the disk image depends on another file")
	}
	return nil
}

// DiskCopy is an additional disk of the source and the disk that replaces it in
// the copy.
type DiskCopy struct {
	Source, Target string
	// MountPoint is where the guest mounts the disk, kept for the copy.
	MountPoint string
}

func (d DiskCopy) validate() error {
	switch {
	case ValidateName(d.Source) != nil || ValidateName(d.Target) != nil || d.Source == d.Target:
		return errors.New("the name of a disk to copy is not valid")
	default:
		return nil
	}
}

// expressions point the copy to the new disk at the same place in the guest. The
// first turns the short form ("- data") into an object.
func (d DiskCopy) expressions() []string {
	return []string{
		`(.additionalDisks[] | select(. == "` + d.Source + `")) |= {"name": "` + d.Source + `"}`,
		`(.additionalDisks[] | select(.name == "` + d.Source + `")) |= (.name = "` + d.Target +
			`" | .mountPoint = (.mountPoint // "` + defaultDiskMountPoint(d.Source) + `"))`,
	}
}

// validateDisks checks the disks of a clone: each copied once, into a new name.
func (r CloneRequest) validateDisks() error {
	if len(r.Disks) == 0 {
		return nil
	}
	if !filepath.IsAbs(r.DisksDir) {
		return errors.New("the directory of the disks is not known")
	}
	names := map[string]bool{}
	for _, disk := range r.Disks {
		if err := disk.validate(); err != nil {
			return err
		}
		if names[disk.Source] || names[disk.Target] {
			return errors.New("a disk is copied twice or into the name of another")
		}
		names[disk.Source], names[disk.Target] = true, true
	}
	return nil
}

func (r CloneRequest) diskImports() [][]string {
	imports := make([][]string, 0, len(r.Disks))
	for _, disk := range r.Disks {
		// "--" ends the flags, so neither the name nor the path is read as one.
		imports = append(imports, []string{"disk", "import", "--", disk.Target,
			filepath.Join(r.DisksDir, disk.Source, diskFile)})
	}
	return imports
}

func (r CloneRequest) diskExpressions() []string {
	var expressions []string
	for _, disk := range r.Disks {
		expressions = append(expressions, disk.expressions()...)
	}
	return expressions
}

// copiedDisksAction tells what to remove after a failure.
func copiedDisksAction(copied []string) string {
	switch len(copied) {
	case 0:
		return "Check the diagnostic details and try again"
	case 1:
		return "Delete the copied disk " + copied[0] + " in Disks before trying again"
	default:
		return "Delete the copied disks " + strings.Join(copied, ", ") + " in Disks before trying again"
	}
}
