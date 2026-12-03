package lima

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func withDiskImages(t *testing.T, request CloneRequest) CloneRequest {
	t.Helper()
	request.DisksDir = t.TempDir()
	for _, disk := range request.Disks {
		dir := filepath.Join(request.DisksDir, disk.Source)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, diskFile), []byte("raw image"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return request
}

func diskCloneRequest() CloneRequest {
	return CloneRequest{
		Name: "vm", NewName: "lab-3", DisksDir: "/home/ana/.lima/_disks",
		Disks: []DiskCopy{
			{Source: "data", Target: "data-lab-3", MountPoint: "/mnt/lima-data"},
			{Source: "opts", Target: "opts-lab-3", MountPoint: "/srv/opts"},
		},
	}
}

func TestCloneCopiesTheDisksFirst(t *testing.T) {
	runner := &fakeRunner{}
	var steps []string
	progress := func(step Step) { steps = append(steps, step.Text) }

	request := withDiskImages(t, diskCloneRequest())
	if _, err := (Client{Runner: runner}).Clone(context.Background(), request, progress); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"disk", "import", "--", "data-lab-3", filepath.Join(request.DisksDir, "data", diskFile)},
		{"disk", "import", "--", "opts-lab-3", filepath.Join(request.DisksDir, "opts", diskFile)},
		{
			"clone",
			"--set", `(.additionalDisks[] | select(. == "data")) |= {"name": "data"}`,
			"--set", `(.additionalDisks[] | select(.name == "data")) |= (.name = "data-lab-3" | .mountPoint = (.mountPoint // "/mnt/lima-data"))`,
			"--set", `(.additionalDisks[] | select(. == "opts")) |= {"name": "opts"}`,
			"--set", `(.additionalDisks[] | select(.name == "opts")) |= (.name = "opts-lab-3" | .mountPoint = (.mountPoint // "/mnt/lima-opts"))`,
			"--", "vm", "lab-3",
		},
	}
	if len(runner.commands) != len(want) {
		t.Fatalf("commands = %v", runner.commands)
	}
	for i, command := range runner.commands {
		if !slices.Equal(command.Args, want[i]) || !command.Detached {
			t.Errorf("command %d = %+v", i, command)
		}
	}
	if !slices.Equal(steps, []string{"Copying disk data to data-lab-3", "Copying disk opts to opts-lab-3", "Cloning instance vm"}) {
		t.Errorf("steps = %v", steps)
	}
}

func TestCloneCommandWithDisks(t *testing.T) {
	got, ok := CloneCommand(diskCloneRequest())
	want := "limactl disk import data-lab-3 /home/ana/.lima/_disks/data/datadisk" +
		" && limactl disk import opts-lab-3 /home/ana/.lima/_disks/opts/datadisk" +
		` && limactl clone --set '(.additionalDisks[] | select(. == "data")) |= {"name": "data"}'` +
		` --set '(.additionalDisks[] | select(.name == "data")) |= (.name = "data-lab-3" | .mountPoint = (.mountPoint // "/mnt/lima-data"))'` +
		` --set '(.additionalDisks[] | select(. == "opts")) |= {"name": "opts"}'` +
		` --set '(.additionalDisks[] | select(.name == "opts")) |= (.name = "opts-lab-3" | .mountPoint = (.mountPoint // "/mnt/lima-opts"))'` +
		" vm lab-3"
	if !ok || got != want {
		t.Errorf("CloneCommand() =\n%s\nwant\n%s", got, want)
	}
}

// The values are written into yq expressions: only safe ones may enter.
func TestCloneRefusesUnsafeDiskCopies(t *testing.T) {
	for name, change := range map[string]func(*CloneRequest){
		"relative dir":     func(r *CloneRequest) { r.DisksDir = "_disks" },
		"bad source":       func(r *CloneRequest) { r.Disks[0].Source = `a" | .x = "y` },
		"bad target":       func(r *CloneRequest) { r.Disks[0].Target = "-f" },
		"repeated target":  func(r *CloneRequest) { r.Disks[1].Target = "data-lab-3" },
		"repeated source":  func(r *CloneRequest) { r.Disks[1].Source = "data" },
		"target is source": func(r *CloneRequest) { r.Disks[1].Target = "data" },
	} {
		request := diskCloneRequest()
		change(&request)
		runner := &fakeRunner{}
		if _, err := (Client{Runner: runner}).Clone(context.Background(), request, nil); err == nil {
			t.Errorf("%s: accepted", name)
		}
		if len(runner.commands) != 0 {
			t.Errorf("%s: limactl was run", name)
		}
		if _, ok := CloneCommand(request); ok {
			t.Errorf("%s: command offered", name)
		}
	}
}

// sequenceRunner fails at one command.
type sequenceRunner struct {
	failAt   int
	commands []Command
}

func (r *sequenceRunner) Run(_ context.Context, command Command) (Result, error) {
	r.commands = append(r.commands, command)
	if len(r.commands)-1 == r.failAt {
		return Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"no space left on device"}`)}, &ExitError{Code: 1}
	}
	return Result{}, nil
}

func TestCloneFailureListsTheCopiedDisks(t *testing.T) {
	for failAt, want := range map[int]string{
		0: "Check the diagnostic details and try again",
		1: "Delete the copied disk data-lab-3 in Disks before trying again",
		2: "Delete the copied disks data-lab-3, opts-lab-3 in Disks before trying again",
	} {
		runner := &sequenceRunner{failAt: failAt}
		_, err := Client{Runner: runner}.Clone(context.Background(), withDiskImages(t, diskCloneRequest()), nil)
		var structured *Error
		if !errors.As(err, &structured) || structured.SuggestedAction != want ||
			!strings.Contains(structured.Cause, "no space left") {
			t.Errorf("fail at %d: %+v", failAt, err)
		}
		if len(runner.commands) != failAt+1 {
			t.Errorf("fail at %d: ran %d commands", failAt, len(runner.commands))
		}
	}
}

func TestCloneRefusesAnImageThatDependsOnAnotherFile(t *testing.T) {
	for name, setDependency := range map[string]func([]byte){
		"backing file": func(header []byte) { header[15] = 80 },
		"data file":    func(header []byte) { header[79] = 4 },
	} {
		t.Run(name, func(t *testing.T) {
			request := withDiskImages(t, diskCloneRequest())
			header := make([]byte, 80)
			copy(header, "QFI\xfb")
			header[7] = 3
			setDependency(header)
			if err := os.WriteFile(filepath.Join(request.DisksDir, "opts", diskFile), header, 0o600); err != nil {
				t.Fatal(err)
			}
			runner := &fakeRunner{}
			_, err := (Client{Runner: runner}).Clone(t.Context(), request, nil)
			if err == nil || !strings.Contains(err.Error(), "depends on another file") || len(runner.commands) != 0 {
				t.Fatalf("Clone() = %v; ran %v", err, runner.commands)
			}
		})
	}
}
