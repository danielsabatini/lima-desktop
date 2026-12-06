package lima

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestClientDisksContract(t *testing.T) {
	for _, version := range contractVersions {
		t.Run(version, func(t *testing.T) {
			runner := &fakeRunner{result: Result{Stdout: fixture(t, version, "disk-list.jsonl")}}
			client := Client{Runner: runner, Redactor: NewRedactor("/home/user", "")}

			disks, err := client.Disks(context.Background())
			if err != nil {
				t.Fatalf("Disks() error = %v", err)
			}
			want := []Disk{
				{Name: "data1", Size: 2 << 30, Format: "qcow2", Dir: "~/.lima/_disks/data1", MountPoint: "/mnt/lima-data1"},
				{
					Name: "imp_raw", Size: 64 << 20, Format: "raw", Dir: "~/.lima/_disks/imp_raw",
					Instance: "default", InstanceDir: "~/.lima/default", MountPoint: "/mnt/lima-imp_raw",
				},
			}
			if !reflect.DeepEqual(disks, want) {
				t.Errorf("Disks() = %+v, want %+v", disks, want)
			}
			command := runner.commands[0]
			if !slices.Equal(command.Args, []string{"disk", "list", "--json"}) || command.StdoutLimit != 16<<20 ||
				command.Detached {
				t.Errorf("command = %+v", command)
			}
		})
	}
}

func TestClientDisksEmptyAndInvalid(t *testing.T) {
	client := Client{Runner: &fakeRunner{}}
	if disks, err := client.Disks(context.Background()); err != nil || len(disks) != 0 {
		t.Errorf("empty output = (%v, %v)", disks, err)
	}
	// A partial list could make an existing disk look deleted.
	for name, output := range map[string]string{
		"not json":     "nope\n",
		"missing name": `{"size":1}` + "\n",
		"second bad":   `{"name":"a","size":1}` + "\n" + `{"name":` + "\n",
	} {
		client := Client{Runner: &fakeRunner{result: Result{Stdout: []byte(output)}}}
		disks, err := client.Disks(context.Background())
		var structured *Error
		if disks != nil || !errors.As(err, &structured) || !structured.Retryable {
			t.Errorf("%s: Disks() = (%v, %v)", name, disks, err)
		}
	}
	failing := Client{Runner: &fakeRunner{err: errors.New("boom")}}
	if _, err := failing.Disks(context.Background()); err == nil {
		t.Error("a failed command returned no error")
	}
}

func TestDiskCommandsAndArguments(t *testing.T) {
	cases := []struct {
		request DiskRequest
		args    []string
		command string
	}{
		{DiskRequest{Name: "data", Action: ActionCreate, SizeGiB: 10},
			[]string{"disk", "create", "--size=10GiB", "--", "data"}, "limactl disk create data --size 10GiB"},
		{DiskRequest{Name: "data", Action: ActionDiskResize, SizeGiB: 20},
			[]string{"disk", "resize", "--size=20GiB", "--", "data"}, "limactl disk resize data --size 20GiB"},
		{DiskRequest{Name: "data", Action: ActionDelete},
			[]string{"disk", "delete", "--", "data"}, "limactl disk delete data"},
		{DiskRequest{Name: "data", Action: ActionDiskUnlock},
			[]string{"disk", "unlock", "--", "data"}, "limactl disk unlock data"},
	}
	for _, tc := range cases {
		runner := &fakeRunner{}
		if _, err := (Client{Runner: runner}).Disk(context.Background(), tc.request, nil); err != nil {
			t.Fatalf("%s: %v", tc.request.Action, err)
		}
		command := runner.commands[0]
		if !slices.Equal(command.Args, tc.args) || !command.Detached || runner.deadline != 0 {
			t.Errorf("%s: command = %+v", tc.request.Action, command)
		}
		if slices.Contains(command.Args, "--force") || slices.Contains(command.Args, "-f") {
			t.Errorf("%s: forced", tc.request.Action)
		}
		if got, ok := DiskCommand(tc.request); !ok || got != tc.command {
			t.Errorf("%s: DiskCommand() = (%q, %t)", tc.request.Action, got, ok)
		}
	}
}

func TestDiskRefusesUnsafeInput(t *testing.T) {
	for name, request := range map[string]DiskRequest{
		"flag name":      {Name: "--force", Action: ActionDelete},
		"bad name":       {Name: "a/b", Action: ActionDiskUnlock},
		"empty name":     {Action: ActionDelete},
		"other action":   {Name: "d", Action: ActionStart},
		"create no size": {Name: "d", Action: ActionCreate},
		"create zero":    {Name: "d", Action: ActionCreate, SizeGiB: 0},
		"resize small":   {Name: "d", Action: ActionDiskResize, SizeGiB: -1},
		"too big":        {Name: "d", Action: ActionCreate, SizeGiB: MaximumDiskGiB + 1},
		"delete sized":   {Name: "d", Action: ActionDelete, SizeGiB: 5},
	} {
		runner := &fakeRunner{}
		var structured *Error
		if _, err := (Client{Runner: runner}).Disk(context.Background(), request, nil); !errors.As(err, &structured) {
			t.Errorf("%s: error = %v", name, err)
		}
		if len(runner.commands) != 0 {
			t.Errorf("%s: limactl was run", name)
		}
		if _, ok := DiskCommand(request); ok {
			t.Errorf("%s: command offered", name)
		}
	}
}

func TestDiskFailureIsStructured(t *testing.T) {
	runner := &fakeRunner{
		err:    &ExitError{Code: 1},
		result: Result{ExitCode: 1, Stderr: []byte(`time="x" level=fatal msg="disk data already exists"` + "\n")},
	}
	_, err := Client{Runner: runner}.Disk(context.Background(),
		DiskRequest{Name: "data", Action: ActionCreate, SizeGiB: 1}, nil)
	var structured *Error
	if !errors.As(err, &structured) || !strings.Contains(structured.Cause, "already exists") ||
		structured.Context != "create disk data" {
		t.Errorf("error = %+v", err)
	}
}
