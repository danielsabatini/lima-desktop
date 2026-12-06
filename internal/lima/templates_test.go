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
	// metadata maps a template to its projected JSON; a missing one fails.
	metadata map[string]string
	failure  string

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
	name := strings.TrimPrefix(command.Args[2], "template:")
	output, ok := r.metadata[name]
	if !ok {
		stderr := `{"level":"fatal","msg":"` + r.failure + `"}`
		return Result{ExitCode: 1, Stderr: []byte(stderr)}, &ExitError{Code: 1}
	}
	return Result{Stdout: []byte(output)}, nil
}

const templateInfo = `{"vmTypes":["qemu"],"templates":[{"name":"ubuntu"},{"name":"_default/mounts"},` +
	`{"name":"experimental/gentoo"},{"name":"macos"},{"name":"default"},{"name":"broken"},` +
	`{"name":"-flag"},{"name":"windows-11"},{"name":"windows-2025"},{"name":"alpine"},{"name":"odd"},{"name":"empty"}]}`

const remoteTemplate = `{"vmType":null,"os":"Linux","arch":"x86_64","images":[{"location":"https://example.com/system.img","arch":"x86_64"}]}`

const windowsLocalTemplate = `{"vmType":"qemu","os":"Windows","arch":"x86_64","images":[` +
	`{"location":"~/Downloads/Win11_25H2_English_x64_v2.iso","arch":"x86_64"},` +
	`{"location":"~/Downloads/Win11_25H2_English_Arm64_v2.iso","arch":"aarch64"}]}`

func TestClientTemplates(t *testing.T) {
	runner := &templateRunner{info: templateInfo, failure: "broken template", metadata: map[string]string{
		"ubuntu": remoteTemplate, "default": remoteTemplate, "alpine": remoteTemplate,
		"macos":      strings.Replace(remoteTemplate, `"vmType":null`, `"vmType":"vz"`, 1),
		"windows-11": windowsLocalTemplate, "odd": "garbage", "empty": `{"arch":"x86_64","images":[]}`,
		"windows-2025": `{"vmType":"qemu","os":"Windows","arch":"x86_64","images":[{"location":"https://aka.ms/WinServ2025iso-enus","arch":"x86_64"}]}`,
	}}

	templates, err := Client{Runner: runner}.Templates(context.Background())

	if want := []string{"alpine", "default", "ubuntu", "windows-11", "windows-2025"}; err != nil || !slices.Equal(templateNames(templates), want) {
		t.Fatalf("Templates() = (%v, %v), want %v", templates, err, want)
	}
	if got := templates[3]; got != (Template{Name: "windows-11", Driver: "qemu", OS: "Windows", Arch: "x86_64",
		Image: "~/Downloads/Win11_25H2_English_x64_v2.iso", LocalImage: true}) || templates[4].LocalImage {
		t.Fatalf("Windows templates = %+v", templates[3:])
	}
	// Internal, experimental and unsafe names are never resolved.
	if len(runner.commands) != 10 {
		t.Errorf("commands = %v", runner.commands)
	}
	for _, command := range runner.commands[1:] {
		want := []string{"template", "yq", command.Args[2], templateQuery}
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
				metadata: map[string]string{"macos": strings.Replace(remoteTemplate, `"vmType":null`, `"vmType":"vz"`, 1)}},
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

func templateNames(templates []Template) []string {
	var names []string
	for _, template := range templates {
		names = append(names, template.Name)
	}
	return names
}

func TestIsLocalLocation(t *testing.T) {
	for location, want := range map[string]bool{
		"":                        false,
		"~/Downloads/install.iso": true,
		"file:///opt/install.iso": true,
		"https://example.com/iso": false,
	} {
		if got := IsLocalLocation(location); got != want {
			t.Errorf("IsLocalLocation(%q) = %t, want %t", location, got, want)
		}
	}
}
