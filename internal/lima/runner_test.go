package lima

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// helperEnv turns the test binary into a fake limactl. Running the test binary
// itself avoids depending on a shell or on a real Lima installation.
const helperEnv = "LIMA_DESKTOP_TEST_HELPER"

func TestMain(m *testing.M) {
	if mode := os.Getenv(helperEnv); mode != "" {
		os.Exit(runHelper(mode))
	}
	os.Exit(m.Run())
}

func runHelper(mode string) int {
	switch mode {
	case "echo":
		fmt.Print(strings.Join(os.Args[1:], "\n"))
		fmt.Fprint(os.Stderr, "to stderr")
		return 0
	case "fail":
		fmt.Fprint(os.Stderr, `{"level":"fatal","msg":"boom"}`)
		return 3
	case "sleep":
		time.Sleep(30 * time.Second)
		return 0
	case "flood":
		fmt.Print(strings.Repeat("x", 4096))
		return 0
	case "flood-stderr":
		fmt.Fprint(os.Stderr, strings.Repeat("a", maxStderrBytes), "the end")
		return 0
	case "stream":
		fmt.Println("first")
		fmt.Println("second")
		time.Sleep(30 * time.Second)
		return 0
	}
	return 99
}

func helperRunner(t *testing.T, mode string) ExecRunner {
	t.Helper()
	t.Setenv(helperEnv, mode)
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return ExecRunner{Path: path}
}

// Short commands use pipes and lifecycle commands use files; both must behave alike.
var runModes = []struct {
	name     string
	detached bool
}{
	{name: "attached"},
	{name: "detached", detached: true},
}

func TestExecRunnerPassesArgumentsVerbatim(t *testing.T) {
	for _, mode := range runModes {
		t.Run(mode.name, func(t *testing.T) {
			runner := helperRunner(t, "echo")

			result, err := runner.Run(context.Background(), Command{
				Args:     []string{"stop", "--", "a b; $(whoami)"},
				Detached: mode.detached,
			})
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			got := strings.Split(string(result.Stdout), "\n")
			want := []string{"--tty=false", "--log-format=json", "stop", "--", "a b; $(whoami)"}
			if !slices.Equal(got, want) {
				t.Errorf("arguments = %q, want %q", got, want)
			}
			if string(result.Stderr) != "to stderr" {
				t.Errorf("stderr = %q", result.Stderr)
			}
		})
	}
}

func TestExecRunnerReportsExitCode(t *testing.T) {
	for _, mode := range runModes {
		t.Run(mode.name, func(t *testing.T) {
			runner := helperRunner(t, "fail")

			result, err := runner.Run(context.Background(), Command{Detached: mode.detached})

			var exitErr *ExitError
			if !errors.As(err, &exitErr) || exitErr.Code != 3 || result.ExitCode != 3 {
				t.Fatalf("Run() = (%d, %v), want exit code 3", result.ExitCode, err)
			}
			if !strings.Contains(string(result.Stderr), "boom") {
				t.Errorf("stderr = %q, want the diagnostic message", result.Stderr)
			}
		})
	}
}

func TestExecRunnerHonoursTimeout(t *testing.T) {
	runner := helperRunner(t, "sleep")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := runner.Run(ctx, Command{})

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run() error = %v, want deadline exceeded", err)
	}
}

// A lifecycle operation must not be interrupted when its context is cancelled.
func TestExecRunnerDetachedIgnoresCancellation(t *testing.T) {
	runner := helperRunner(t, "echo")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := runner.Run(ctx, Command{Detached: true}); err != nil {
		t.Fatalf("Run() error = %v, want the command to complete", err)
	}
}

func TestExecRunnerLimitsStdout(t *testing.T) {
	for _, mode := range runModes {
		t.Run(mode.name, func(t *testing.T) {
			runner := helperRunner(t, "flood")

			result, err := runner.Run(context.Background(), Command{StdoutLimit: 100, Detached: mode.detached})

			if !errors.Is(err, ErrOutputTooLarge) {
				t.Fatalf("Run() error = %v, want %v", err, ErrOutputTooLarge)
			}
			if len(result.Stdout) > 100 {
				t.Errorf("len(stdout) = %d, want at most 100", len(result.Stdout))
			}
		})
	}
}

func TestExecRunnerKeepsTheEndOfStderr(t *testing.T) {
	for _, mode := range runModes {
		t.Run(mode.name, func(t *testing.T) {
			runner := helperRunner(t, "flood-stderr")

			result, err := runner.Run(context.Background(), Command{Detached: mode.detached})
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			if len(result.Stderr) != maxStderrBytes || !strings.HasSuffix(string(result.Stderr), "the end") {
				t.Errorf("stderr has %d bytes, want the last %d", len(result.Stderr), maxStderrBytes)
			}
		})
	}
}

func TestExecRunnerMissingExecutable(t *testing.T) {
	for _, mode := range runModes {
		t.Run(mode.name, func(t *testing.T) {
			runner := ExecRunner{Path: t.TempDir() + "/missing"}

			_, err := runner.Run(context.Background(), Command{Detached: mode.detached})

			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("Run() error = %v, want %v", err, fs.ErrNotExist)
			}
		})
	}
}

func TestExecRunnerStreamsStdoutLinesAndCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runner := helperRunner(t, "stream")
	var got []string

	result, err := runner.Run(ctx, Command{
		OnStdoutLine: func(line []byte) {
			got = append(got, string(line))
			if len(got) == 2 {
				cancel()
			}
		},
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run() error = %v, want Canceled", err)
	}
	if !slices.Equal(got, []string{"first", "second"}) || len(result.Stdout) != 0 {
		t.Errorf("got = %q, stdout = %q", got, result.Stdout)
	}
}

func TestEnvironWithToolDir(t *testing.T) {
	const dir = "/opt/homebrew/bin"
	fallback := []string{"/usr/local/bin", dir}
	sep := string(os.PathListSeparator)

	tests := []struct {
		name     string
		environ  []string
		dir      string
		fallback []string
		want     []string // nil means the environment is left to the default
	}{
		{
			name:     "adds a fallback directory missing from PATH",
			environ:  []string{"HOME=/h", "PATH=/usr/bin" + sep + "/bin"},
			dir:      dir,
			fallback: fallback,
			want:     []string{"HOME=/h", "PATH=/usr/bin" + sep + "/bin" + sep + dir},
		},
		{
			name:     "keeps a PATH that already has the directory",
			environ:  []string{"PATH=" + dir + sep + "/usr/bin"},
			dir:      dir,
			fallback: fallback,
		},
		{
			name:     "adds PATH when the environment has none",
			environ:  []string{"HOME=/h"},
			dir:      dir,
			fallback: fallback,
			want:     []string{"HOME=/h", "PATH=" + dir},
		},
		{
			name:     "leaves a directory outside the fallback list alone",
			environ:  []string{"PATH=/usr/bin"},
			dir:      "/somewhere/else",
			fallback: fallback,
		},
		{
			name:    "does nothing without fallback directories",
			environ: []string{"PATH=/usr/bin"},
			dir:     dir,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := environWithToolDir(tt.environ, tt.dir, tt.fallback)
			if !slices.Equal(got, tt.want) {
				t.Errorf("environWithToolDir() = %v, want %v", got, tt.want)
			}
		})
	}
}
