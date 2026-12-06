package lima

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestClientCloneArguments(t *testing.T) {
	runner := &fakeRunner{}
	request := CloneRequest{Name: "dev", NewName: "dev-copy"}
	if _, err := (Client{Runner: runner}).Clone(context.Background(), request, nil); err != nil {
		t.Fatalf("Clone() = %v", err)
	}
	command := runner.commands[0]
	want := []string{"clone", "--", "dev", "dev-copy"}
	if !slices.Equal(command.Args, want) || !command.Detached || runner.deadline != 0 {
		t.Errorf("command = %+v, deadline = %v", command, runner.deadline)
	}
	if got, ok := CloneCommand(request); !ok || got != "limactl clone dev dev-copy" {
		t.Errorf("CloneCommand() = (%q, %t)", got, ok)
	}
}

func TestClientCloneRefusesUnsafeInput(t *testing.T) {
	for name, request := range map[string]CloneRequest{
		"empty source": {NewName: "copy"},
		"empty copy":   {Name: "dev"},
		"same name":    {Name: "dev", NewName: "dev"},
		"flag source":  {Name: "--force", NewName: "copy"},
		"flag copy":    {Name: "dev", NewName: "--start"},
	} {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}
			var structured *Error
			if _, err := (Client{Runner: runner}).Clone(context.Background(), request, nil); !errors.As(err, &structured) {
				t.Fatalf("Clone() = %v", err)
			}
			if len(runner.commands) != 0 {
				t.Errorf("executed %+v", runner.commands)
			}
			if command, ok := CloneCommand(request); ok {
				t.Errorf("CloneCommand() = %q", command)
			}
		})
	}
}

func TestClientCloneFailureKeepsCause(t *testing.T) {
	runner := &fakeRunner{
		result: Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"cannot clone a running instance"}` + "\n")},
		err:    &ExitError{Code: 1},
	}
	_, err := (Client{Runner: runner}).Clone(context.Background(), CloneRequest{Name: "dev", NewName: "copy"}, nil)
	var structured *Error
	if !errors.As(err, &structured) || structured.Cause != "cannot clone a running instance" {
		t.Errorf("Clone() = %v", err)
	}
}

func TestCloneIsNotAnActionOnDo(t *testing.T) {
	runner := &fakeRunner{}
	if _, err := (Client{Runner: runner}).Do(context.Background(), ActionClone, "dev", nil); err == nil {
		t.Error("Do() accepted Clone")
	}
	if _, ok := CLICommand(ActionClone, "dev"); ok {
		t.Error("CLICommand() built a clone command without a copy name")
	}
	if len(runner.commands) != 0 {
		t.Errorf("executed %+v", runner.commands)
	}
}

const resetID = "3f9c1a7b5d2e8046"

// cloneDirs prepares the directory of a source and, as limactl would, of its copy.
func cloneDirs(t *testing.T) (source, copied string) {
	t.Helper()
	home := t.TempDir()
	source, copied = filepath.Join(home, "dev"), filepath.Join(home, "dev-copy")
	for _, dir := range []string{source, copied} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{pinnedHostKeyFile, "lima.yaml"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return source, copied
}

func resetRequest(copied string) CloneRequest {
	return CloneRequest{Name: "dev", NewName: "dev-copy", ResetToken: resetID, CopyDir: copied}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestClientCloneResetsIdentity(t *testing.T) {
	source, copied := cloneDirs(t)
	runner := &fakeRunner{}
	if _, err := (Client{Runner: runner}).Clone(context.Background(), resetRequest(copied), nil); err != nil {
		t.Fatalf("Clone() = %v", err)
	}

	args := runner.commands[0].Args
	if len(args) != 6 || args[0] != "clone" || args[1] != "--set" ||
		!slices.Equal(args[3:], []string{"--", "dev", "dev-copy"}) {
		t.Fatalf("args = %q", args)
	}
	encoded, found := strings.CutPrefix(args[2], ".provision += ")
	var provision []map[string]string
	if !found || json.Unmarshal([]byte(encoded), &provision) != nil || len(provision) != 1 ||
		provision[0]["mode"] != "boot" {
		t.Fatalf("expression = %q", args[2])
	}
	script := provision[0]["script"]
	if !strings.Contains(script, "identity-"+resetID+"\n") || strings.Contains(script, "@TOKEN@") ||
		strings.Contains(script, "exit ") {
		t.Errorf("script = %s", script)
	}
	// The expression keeps the characters of the script as they are.
	if strings.Contains(args[2], `\u00`) {
		t.Errorf("expression has unicode escapes: %s", args[2])
	}

	if exists(filepath.Join(copied, pinnedHostKeyFile)) || !exists(filepath.Join(copied, "lima.yaml")) ||
		!exists(filepath.Join(source, pinnedHostKeyFile)) {
		t.Error("only the pinned key of the copy must be removed")
	}
}

func TestCloneCommandWithReset(t *testing.T) {
	_, copied := cloneDirs(t)
	command, ok := CloneCommand(resetRequest(copied))
	if !ok || !strings.HasPrefix(command, "limactl clone --set '.provision += [") ||
		!strings.Contains(command, "' dev dev-copy && rm -f ") ||
		!strings.HasSuffix(command, shellQuote(filepath.Join(copied, pinnedHostKeyFile))) {
		t.Errorf("CloneCommand() = (%q, %t)", command, ok)
	}
}

func TestClientCloneRefusesUnsafeReset(t *testing.T) {
	_, copied := cloneDirs(t)
	for name, change := range map[string]func(*CloneRequest){
		"short token":     func(r *CloneRequest) { r.ResetToken = "abc" },
		"shell token":     func(r *CloneRequest) { r.ResetToken = "$(reboot)0000000" },
		"upper token":     func(r *CloneRequest) { r.ResetToken = strings.ToUpper(resetID) },
		"no directory":    func(r *CloneRequest) { r.CopyDir = "" },
		"relative":        func(r *CloneRequest) { r.CopyDir = "dev-copy" },
		"other directory": func(r *CloneRequest) { r.CopyDir = filepath.Dir(copied) },
	} {
		request := resetRequest(copied)
		change(&request)
		runner := &fakeRunner{}
		_, err := (Client{Runner: runner}).Clone(context.Background(), request, nil)
		if _, ok := CloneCommand(request); ok || err == nil || len(runner.commands) != 0 {
			t.Errorf("%s: accepted (%v)", name, err)
		}
	}
}

func TestClientCloneKeepsTheKeyUnlessItSucceedsWithReset(t *testing.T) {
	_, copied := cloneDirs(t)
	pinned := filepath.Join(copied, pinnedHostKeyFile)
	failing := &fakeRunner{err: &ExitError{Code: 1}}
	if _, err := (Client{Runner: failing}).Clone(context.Background(), resetRequest(copied), nil); err == nil {
		t.Error("Clone() succeeded")
	}
	plain := CloneRequest{Name: "dev", NewName: "dev-copy", CopyDir: copied}
	if _, err := (Client{Runner: &fakeRunner{}}).Clone(context.Background(), plain, nil); err != nil {
		t.Errorf("Clone() = %v", err)
	}
	if !exists(pinned) {
		t.Error("the pinned key was removed")
	}
}

func TestClientCloneResetWithoutPinnedKeyOrWithAnUnusableCopy(t *testing.T) {
	source, copied := cloneDirs(t)
	client := Client{Runner: &fakeRunner{}}
	// Lima before 2.3.0 pins no key.
	if err := os.Remove(filepath.Join(copied, pinnedHostKeyFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Clone(context.Background(), resetRequest(copied), nil); err != nil {
		t.Errorf("Clone() without a pinned key = %v", err)
	}

	// A link in the place of the copy is not followed.
	if err := os.RemoveAll(copied); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source, copied); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	var structured *Error
	_, err := client.Clone(context.Background(), resetRequest(copied), nil)
	if !errors.As(err, &structured) || !strings.Contains(structured.SuggestedAction, "Delete") {
		t.Errorf("Clone() onto a link = %v", err)
	}
	if !exists(filepath.Join(source, pinnedHostKeyFile)) {
		t.Error("the key of the source was removed")
	}
}
