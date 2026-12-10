package lima

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"lima-desktop/internal/platform"
)

const (
	// maxStderrBytes keeps the end of the standard error, where failures are.
	maxStderrBytes = 1 << 20
	// defaultStdoutLimit applies when a Command does not set its own limit.
	defaultStdoutLimit = 1 << 20
	// pipeWaitDelay bounds the wait for pipes left open by grandchild processes.
	pipeWaitDelay = 5 * time.Second
)

// ErrOutputTooLarge reports a command that printed more than its limit.
var ErrOutputTooLarge = errors.New("limactl output is too large")

// ExitError reports a command that ran and ended with a non-zero exit code.
type ExitError struct {
	Code int
}

// Error implements the error interface.
func (e *ExitError) Error() string {
	return fmt.Sprintf("limactl exited with code %d", e.Code)
}

// Command is one limactl invocation.
type Command struct {
	// Args holds the subcommand and its arguments, without the global flags.
	Args []string
	// StdoutLimit is the largest accepted standard output, in bytes.
	StdoutLimit int
	// Detached marks a lifecycle operation: it is not cancelled by the context
	// and keeps running if the application is closed (FR-047).
	Detached bool
	// OnStderrLine receives each line of the standard error of a detached command
	// while it runs, from another goroutine. It may be nil.
	OnStderrLine func(line []byte)
	// OnStdoutLine receives each line of the standard output of a command that
	// keeps running until ctx is cancelled, while it runs. Stdout is not kept.
	OnStdoutLine func(line []byte)
}

// Result is what a command produced. It is filled even when Run returns an
// error, so that a diagnostic can be built.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner executes limactl commands. Tests replace it so that they do not need
// Lima installed.
type Runner interface {
	Run(ctx context.Context, command Command) (Result, error)
}

// ExecRunner runs the real limactl executable, never through a shell.
type ExecRunner struct {
	// Path is the executable returned by Locate.
	Path string
}

// Run executes the command and waits for it to finish. A non-zero exit code is
// returned as an *ExitError.
func (r ExecRunner) Run(ctx context.Context, command Command) (Result, error) {
	// --tty=false disables interactive prompts; JSON logs can be parsed.
	args := append([]string{"--tty=false", "--log-format=json"}, command.Args...)
	limit := command.StdoutLimit
	if limit <= 0 {
		limit = defaultStdoutLimit
	}
	if command.Detached {
		return r.runDetached(ctx, args, limit, command.OnStderrLine)
	}
	return r.runAttached(ctx, args, limit, command.OnStdoutLine)
}

// runAttached runs a short command, reading its output through pipes. The
// process is killed if the context ends or the output exceeds the limit.
func (r ExecRunner) runAttached(
	ctx context.Context, args []string, limit int, onStdoutLine func([]byte),
) (Result, error) {
	runCtx, stop := context.WithCancel(ctx)
	defer stop()

	stdout := &cappedBuffer{limit: limit, onExceed: stop}
	stderr := &tailBuffer{limit: maxStderrBytes}

	cmd := r.command(runCtx, args)
	if onStdoutLine != nil {
		cmd.Stdout = &lineWriter{reader: lineReader{onLine: onStdoutLine}}
	} else {
		cmd.Stdout = stdout
	}
	cmd.Stderr = stderr
	err := cmd.Run()

	result := Result{Stdout: stdout.data, Stderr: stderr.data, ExitCode: exitCode(cmd)}
	switch {
	case stdout.exceeded:
		return result, ErrOutputTooLarge
	case ctx.Err() != nil:
		return result, fmt.Errorf("run limactl: %w", ctx.Err())
	default:
		return result, runError(result.ExitCode, err)
	}
}

// runDetached runs a lifecycle command that may outlive the application. Its
// output goes to temporary files: writing to a pipe whose reader has exited
// would kill limactl with SIGPIPE and interrupt the operation.
func (r ExecRunner) runDetached(
	ctx context.Context, args []string, limit int, onStderrLine func([]byte),
) (result Result, err error) {
	stdout, removeStdout, err := temporaryFile()
	if err != nil {
		return Result{ExitCode: -1}, err
	}
	defer removeStdout()
	stderr, removeStderr, err := temporaryFile()
	if err != nil {
		return Result{ExitCode: -1}, err
	}
	defer removeStderr()

	cmd := r.command(context.WithoutCancel(ctx), args)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	platform.DetachProcess(cmd)
	stopFollowing := follow(stderr, onStderrLine)
	runErr := cmd.Run()
	stopFollowing()

	result.ExitCode = exitCode(cmd)
	var stdoutErr, stderrErr error
	result.Stdout, stdoutErr = readHead(stdout, limit)
	result.Stderr, stderrErr = readTail(stderr, maxStderrBytes)
	if err := runError(result.ExitCode, runErr); err != nil {
		return result, errors.Join(err, stderrErr)
	}
	return result, errors.Join(stdoutErr, stderrErr)
}

func (r ExecRunner) command(ctx context.Context, args []string) *exec.Cmd {
	//nolint:gosec // G204: the path comes from Locate, arguments are separate and no shell is used.
	cmd := exec.CommandContext(ctx, r.Path, args...)
	cmd.WaitDelay = pipeWaitDelay
	// Lima runs tools installed next to it, such as qemu-img. When limactl was
	// found in a fallback directory, that directory may not be in PATH.
	cmd.Env = environWithToolDir(os.Environ(), filepath.Dir(r.Path), platform.LimaInstallDirs())
	return cmd
}

// environWithToolDir appends dir to PATH when limactl was found in one of the
// fallback directories and PATH lacks it. It returns nil, which leaves the
// default environment, in every other case, so nothing changes where the PATH
// of the session already reaches Lima.
func environWithToolDir(environ []string, dir string, fallbackDirs []string) []string {
	if !slices.Contains(fallbackDirs, dir) {
		return nil
	}
	list := ""
	pathIndex := -1
	for index, entry := range environ {
		if value, ok := strings.CutPrefix(entry, "PATH="); ok {
			list, pathIndex = value, index
		}
	}
	if slices.Contains(filepath.SplitList(list), dir) {
		return nil
	}
	if list != "" {
		list += string(os.PathListSeparator)
	}
	updated := slices.Clone(environ)
	if pathIndex < 0 {
		return append(updated, "PATH="+list+dir)
	}
	updated[pathIndex] = "PATH=" + list + dir
	return updated
}

// exitCode returns -1 if the process did not start or was killed.
func exitCode(cmd *exec.Cmd) int {
	if cmd.ProcessState == nil {
		return -1
	}
	return cmd.ProcessState.ExitCode()
}

// runError converts the error of exec.Cmd.Run into the errors of this package.
func runError(code int, err error) error {
	switch {
	case code > 0:
		return &ExitError{Code: code}
	// The command succeeded and only a grandchild kept a pipe open.
	case err == nil || (code == 0 && errors.Is(err, exec.ErrWaitDelay)):
		return nil
	default:
		return fmt.Errorf("run limactl: %w", err)
	}
}

// temporaryFile creates a file readable only by the current user. On Unix it is
// removed immediately and stays usable while open, so nothing is left behind
// even if the application exits. On Windows the returned function removes it.
func temporaryFile() (*os.File, func(), error) {
	file, err := os.CreateTemp("", "lima-desktop-*")
	if err != nil {
		return nil, nil, fmt.Errorf("create output file: %w", err)
	}
	removedEarly := os.Remove(file.Name()) == nil
	cleanup := func() {
		// Nothing can be done about a failure to discard a temporary file.
		_ = file.Close()
		if !removedEarly {
			_ = os.Remove(file.Name())
		}
	}
	return file, cleanup, nil
}

// lineWriter splits a stream into lines as it is written.
type lineWriter struct {
	reader lineReader
}

func (w *lineWriter) Write(data []byte) (int, error) {
	w.reader.split(data)
	return len(data), nil
}

// readHead reads a file that must not be larger than limit.
func readHead(file *os.File, limit int) ([]byte, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("read limactl output: %w", err)
	}
	// One extra byte reveals that the output is too large.
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("read limactl output: %w", err)
	}
	if len(data) > limit {
		return data[:limit], ErrOutputTooLarge
	}
	return data, nil
}

// readTail reads at most the last limit bytes of a file.
func readTail(file *os.File, limit int) ([]byte, error) {
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, fmt.Errorf("read limactl output: %w", err)
	}
	if _, err := file.Seek(max(0, size-int64(limit)), io.SeekStart); err != nil {
		return nil, fmt.Errorf("read limactl output: %w", err)
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)))
	if err != nil {
		return nil, fmt.Errorf("read limactl output: %w", err)
	}
	return data, nil
}

// cappedBuffer keeps the first limit bytes written to it and reports the excess.
// It discards the rest without returning an error, so the copy goroutine of
// os/exec ends normally while the process is being stopped.
type cappedBuffer struct {
	data     []byte
	limit    int
	exceeded bool
	onExceed func()
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	room := b.limit - len(b.data)
	if len(p) <= room {
		b.data = append(b.data, p...)
		return len(p), nil
	}
	b.data = append(b.data, p[:room]...)
	b.exceeded = true
	b.onExceed()
	return len(p), nil
}

// tailBuffer keeps the last limit bytes written to it.
type tailBuffer struct {
	data  []byte
	limit int
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	if excess := len(b.data) - b.limit; excess > 0 {
		b.data = b.data[excess:]
	}
	return len(p), nil
}
