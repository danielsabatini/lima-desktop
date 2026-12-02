package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func validRequest() CreateRequest {
	return CreateRequest{Name: "dev", Template: "default", CPUs: 2, MemoryGiB: 3, DiskGiB: 20}
}

func TestClientCreateArguments(t *testing.T) {
	for name, test := range map[string]struct {
		home  string
		mount string
	}{
		"no folder":   {"", "--mount-none"},
		"home folder": {"/home/ana", "--mount-only=/home/ana"},
	} {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}
			request := validRequest()
			request.ShareHome = test.home

			if _, err := (Client{Runner: runner}).Create(context.Background(), request, nil); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			command := runner.commands[0]
			// Always one sharing flag, never writable, never forced, and no start.
			want := []string{"create", "--name=dev", "--cpus=2", "--memory=3", "--disk=20", test.mount,
				"--", "template:default"}
			if !slices.Equal(command.Args, want) {
				t.Errorf("args = %q, want %q", command.Args, want)
			}
			if !command.Detached || runner.deadline != 0 {
				t.Errorf("detached = %t, deadline = %v", command.Detached, runner.deadline)
			}
		})
	}
}

func TestClientCreateRefusesUnsafeInput(t *testing.T) {
	changes := map[string]func(*CreateRequest){
		"flag as a name":       func(r *CreateRequest) { r.Name = "--force" },
		"empty name":           func(r *CreateRequest) { r.Name = "" },
		"empty template":       func(r *CreateRequest) { r.Template = "" },
		"internal template":    func(r *CreateRequest) { r.Template = "_images/ubuntu" },
		"template as a flag":   func(r *CreateRequest) { r.Template = "-x" },
		"template as a path":   func(r *CreateRequest) { r.Template = "../x" },
		"template as address":  func(r *CreateRequest) { r.Template = "https://example.com/x.yaml" },
		"template with spaces": func(r *CreateRequest) { r.Template = "a b" },
		"no CPU":               func(r *CreateRequest) { r.CPUs = 0 },
		"no memory":            func(r *CreateRequest) { r.MemoryGiB = 0 },
		"small disk":           func(r *CreateRequest) { r.DiskGiB = MinimumDiskGiB - 1 },
		"huge disk":            func(r *CreateRequest) { r.DiskGiB = MaximumDiskGiB + 1 },
		"relative home":        func(r *CreateRequest) { r.ShareHome = "ana" },
		"writable suffix":      func(r *CreateRequest) { r.ShareHome = "/home/ana:w" },
		"list of folders":      func(r *CreateRequest) { r.ShareHome = "/home/ana,/etc" },
		"quoted folder":        func(r *CreateRequest) { r.ShareHome = `/home/"ana` },
		"line break":           func(r *CreateRequest) { r.ShareHome = "/home/a\nb" },
		"image with invalid architecture": func(r *CreateRequest) {
			r.Image, r.ImageArch = "/images/win.iso", `x") | .cpus`
		},
		"image as address": func(r *CreateRequest) {
			r.Image, r.ImageArch = "https://example.com/win.iso", "x86_64"
		},
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}
			request := validRequest()
			change(&request)

			_, err := Client{Runner: runner}.Create(context.Background(), request, nil)

			var structured *Error
			if !errors.As(err, &structured) || structured.Retryable || len(runner.commands) != 0 {
				t.Errorf("Create() error = %v, commands = %v", err, runner.commands)
			}
			if command, ok := CreateCommand(request, ""); ok {
				t.Errorf("CreateCommand() = %q, want none", command)
			}
		})
	}
}

func TestClientCreateFailure(t *testing.T) {
	for name, test := range map[string]struct {
		message string
		suggest string
	}{
		"download":          {"failed to download /home/ana/x", "diagnostic"},
		"incomplete Lima":   {`template \"_images/ubuntu.yaml\" not found`, "2.0.1"},
		"existing instance": {`instance \"dev\" already exists`, "diagnostic"},
	} {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{
				result: Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"` + test.message + `"}`)},
				err:    &ExitError{Code: 1},
			}
			client := Client{Runner: runner, Redactor: NewRedactor("/home/ana", "")}

			diagnostic, err := client.Create(context.Background(), validRequest(), nil)

			var structured *Error
			if !errors.As(err, &structured) || structured.Context != "create instance dev" {
				t.Fatalf("Create() error = %v", err)
			}
			if !strings.Contains(structured.SuggestedAction, test.suggest) || !structured.Retryable {
				t.Errorf("error = %+v", structured)
			}
			if diagnostic.ExitCode != 1 || strings.Contains(structured.Cause, "/home/ana") {
				t.Errorf("diagnostic = %+v, cause = %q", diagnostic, structured.Cause)
			}
		})
	}
}

func TestCreateCommand(t *testing.T) {
	request := validRequest()
	got, ok := CreateCommand(request, "")
	want := "limactl create --name=dev --cpus=2 --memory=3 --disk=20 --mount-none template:default"
	if !ok || got != want {
		t.Errorf("CreateCommand() = (%q, %t), want %q", got, ok, want)
	}

	request.ShareHome = "/home/o'neil dir"
	got, _ = CreateCommand(request, "")
	if !strings.Contains(got, `--mount-only='/home/o'\''neil dir'`) {
		t.Errorf("CreateCommand() = %q, the folder is not quoted", got)
	}
}

func TestForceDeleteCommand(t *testing.T) {
	if got, ok := ForceDeleteCommand("dev"); !ok || got != "limactl delete --force dev" {
		t.Errorf("ForceDeleteCommand() = (%q, %t)", got, ok)
	}
	if got, ok := ForceDeleteCommand("a;b"); ok {
		t.Errorf("ForceDeleteCommand() = %q, want none", got)
	}
}

func TestCreateIsNotAnActionOnAnInstance(t *testing.T) {
	runner := &fakeRunner{}
	if _, err := (Client{Runner: runner}).Do(context.Background(), ActionCreate, "dev", nil); err == nil {
		t.Error("Do() accepted a creation")
	}
	if len(runner.commands) != 0 {
		t.Errorf("commands = %v", runner.commands)
	}
}
