package lima

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// contractVersions are the Lima releases whose real output is kept in testdata.
var contractVersions = []string{"v2.0.0", "v2.3.0"}

func fixture(t *testing.T, version, name string) []byte {
	t.Helper()
	//nolint:gosec // G304: the parts of the path are constants of the tests.
	data, err := os.ReadFile(filepath.Join("testdata", version, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// fakeRunner answers every command with a prepared result.
type fakeRunner struct {
	result   Result
	err      error
	commands []Command
	deadline time.Duration
}

func (f *fakeRunner) Run(ctx context.Context, command Command) (Result, error) {
	f.commands = append(f.commands, command)
	if deadline, ok := ctx.Deadline(); ok {
		f.deadline = time.Until(deadline)
	}
	return f.result, f.err
}

func TestClientInfoContract(t *testing.T) {
	for _, version := range contractVersions {
		t.Run(version, func(t *testing.T) {
			runner := &fakeRunner{result: Result{Stdout: fixture(t, version, "info.json")}}

			info, err := Client{Runner: runner}.Info(context.Background())
			if err != nil {
				t.Fatalf("Info() error = %v", err)
			}

			want := Info{
				Version: version, LimaHome: "/home/user/.lima", VMTypes: []string{"qemu"},
				HostOS: "linux", HostArch: "x86_64",
			}
			if !reflect.DeepEqual(info, want) {
				t.Errorf("Info() = %+v, want %+v", info, want)
			}
			assertQuery(t, runner)
		})
	}
}

// assertQuery checks how "limactl info" was run.
func assertQuery(t *testing.T, runner *fakeRunner) {
	t.Helper()
	command := runner.commands[0]
	if !slices.Equal(command.Args, []string{"info"}) || command.StdoutLimit != 1<<20 || command.Detached {
		t.Errorf("command = %+v", command)
	}
	if runner.deadline <= 0 || runner.deadline > 15*time.Second {
		t.Errorf("deadline = %v, want at most 15s", runner.deadline)
	}
}

func TestClientInfoFailures(t *testing.T) {
	tests := []struct {
		name      string
		result    Result
		err       error
		wantCause string
		wantErr   error
	}{
		{name: "not JSON", result: Result{Stdout: []byte("oops")}, wantCause: "could not be read"},
		{name: "missing version", result: Result{Stdout: []byte(`{"limaHome":"/x"}`)}, wantCause: "could not be read"},
		{name: "missing Lima home", result: Result{Stdout: []byte(`{"version":"v2.0.0"}`)}, wantCause: "could not be read"},
		{
			name:      "exit code with a redacted message",
			result:    Result{Stderr: []byte(`{"level":"fatal","msg":"cannot read /home/ana/.lima/_config/user"}`), ExitCode: 1},
			err:       &ExitError{Code: 1},
			wantCause: "cannot read [redacted]",
		},
		{name: "exit code without a message", err: &ExitError{Code: 7}, wantCause: "limactl exited with code 7"},
		{name: "timeout", err: context.DeadlineExceeded, wantCause: "did not answer in time", wantErr: context.DeadlineExceeded},
		{name: "too much output", err: ErrOutputTooLarge, wantCause: "too much output", wantErr: ErrOutputTooLarge},
		{name: "cannot run", err: os.ErrPermission, wantCause: "could not be executed", wantErr: os.ErrPermission},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := Client{Runner: &fakeRunner{result: tt.result, err: tt.err}, Redactor: NewRedactor("/home/ana", "")}

			_, err := client.Info(context.Background())

			var structured *Error
			if !errors.As(err, &structured) {
				t.Fatalf("Info() error = %v, want a structured error", err)
			}
			if !strings.Contains(structured.Cause, tt.wantCause) || !structured.Retryable {
				t.Errorf("error = %+v, want cause %q", structured, tt.wantCause)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("error does not wrap %v", tt.wantErr)
			}
		})
	}
}
