package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
)

// templateRunner answers "info" and the resolution of each template. It is safe
// for concurrent use.
type templateRunner struct {
	info string
	// drivers maps a template to the driver it resolves to; a missing one fails.
	drivers map[string]string
	failure string

	mu       sync.Mutex
	commands []Command
}

func (r *templateRunner) Run(_ context.Context, command Command) (Result, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands = append(r.commands, command)
	if command.Args[0] == "info" {
		return Result{Stdout: []byte(r.info)}, nil
	}
	name := strings.TrimPrefix(command.Args[3], "template:")
	driver, ok := r.drivers[name]
	if !ok {
		stderr := `{"level":"fatal","msg":"` + r.failure + `"}`
		return Result{ExitCode: 1, Stderr: []byte(stderr)}, &ExitError{Code: 1}
	}
	// Indented keys belong to the scripts of the template and must be ignored.
	output := "images:\n- location: x\nprovision:\n- script: |\n    vmType: vz\n"
	// Most templates leave the choice of the driver to Lima.
	if driver != "" {
		output += "vmType: " + driver + "\n"
	}
	if driver == "garbage" {
		output = "nonsense\n"
	}
	return Result{Stdout: []byte(output)}, nil
}

const templateInfo = `{"vmTypes":["qemu"],"templates":[{"name":"ubuntu"},{"name":"_default/mounts"},` +
	`{"name":"experimental/gentoo"},{"name":"macos"},{"name":"default"},{"name":"broken"},` +
	`{"name":"-flag"},{"name":"windows"},{"name":"alpine"},{"name":"odd"}]}`

func TestClientTemplates(t *testing.T) {
	runner := &templateRunner{info: templateInfo, failure: "broken template", drivers: map[string]string{
		"ubuntu": "qemu", "default": "", "alpine": `""`, "macos": "vz", "windows": `"qemu"`, "odd": "garbage",
	}}

	templates, err := Client{Runner: runner}.Templates(context.Background())

	if want := []string{"alpine", "default", "ubuntu", "windows"}; err != nil || !slices.Equal(templates, want) {
		t.Fatalf("Templates() = (%v, %v), want %v", templates, err, want)
	}
	// Internal, experimental and unsafe names are never resolved.
	if len(runner.commands) != 8 {
		t.Errorf("commands = %v", runner.commands)
	}
	for _, command := range runner.commands[1:] {
		want := []string{"template", "copy", "--fill", command.Args[3], "-"}
		if !slices.Equal(command.Args, want) || command.Detached {
			t.Errorf("command = %+v", command)
		}
	}
}

func TestClientTemplatesNone(t *testing.T) {
	for name, test := range map[string]struct {
		runner  *templateRunner
		cause   string
		suggest string
	}{
		"incomplete Lima": {
			&templateRunner{info: templateInfo, failure: `template \"_images/ubuntu.yaml\" not found`},
			"_images/ubuntu.yaml", "Update Lima to 2.0.1 or later",
		},
		"other failure": {&templateRunner{info: templateInfo, failure: "boom"}, "boom", "Try again"},
		"nothing compatible": {
			&templateRunner{info: `{"vmTypes":["qemu"],"templates":[{"name":"macos"}]}`,
				drivers: map[string]string{"macos": "vz"}},
			"no template can run on this computer", "Try again",
		},
		"unreadable": {&templateRunner{info: "nonsense"}, "could not be read", "Try again"},
	} {
		t.Run(name, func(t *testing.T) {
			templates, err := Client{Runner: test.runner}.Templates(context.Background())

			var structured *Error
			if !errors.As(err, &structured) || len(templates) != 0 {
				t.Fatalf("Templates() = (%v, %v)", templates, err)
			}
			if !strings.Contains(structured.Cause, test.cause) || structured.SuggestedAction != test.suggest {
				t.Errorf("error = %+v", structured)
			}
		})
	}
}
