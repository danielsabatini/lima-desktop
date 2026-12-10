//go:build unix

package platform

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

// The Terminal of macOS takes no command to run: it opens files. So that no
// text from the user (an instance name, a directory) ever becomes part of a
// shell line, the command travels as data. The application writes it to a
// request file in a private directory, together with a script that holds only
// two paths made by the application, and asks Terminal to open the script. The
// script starts this same executable in an internal mode, which validates the
// request and runs it without a shell. Decisions: specs/036-macos-support,
// research R5.
const (
	terminalDirName = "terminal"
	requestPrefix   = "request-"
	requestSuffix   = ".json"
	scriptSuffix    = ".command"
	// maxRequestBytes bounds what the internal mode reads.
	maxRequestBytes = 64 << 10
	// staleRequestAge is how long a request that was never run is kept.
	staleRequestAge = time.Hour
)

// requestName is the name of a request file: the prefix and a random identifier.
var requestName = regexp.MustCompile(`^` + requestPrefix + `[0-9a-z]+` + regexp.QuoteMeta(requestSuffix) + `$`)

// allowedRequestEnv lists the only variables a request may set. Terminal starts
// the session from launchd, so it does not inherit the environment of the
// application, and Lima needs LIMA_HOME to find the instances. Nothing else is
// passed: variables such as PATH, LD_PRELOAD or DYLD_INSERT_LIBRARIES are never
// carried over.
var allowedRequestEnv = []string{"LIMA_HOME"}

// terminalRequest is the content of a request file.
type terminalRequest struct {
	Argv []string          `json:"argv"`
	Env  map[string]string `json:"env,omitempty"`
}

// terminalRequestDeps are the parts of the system a request depends on, so that
// tests do not open a terminal.
type terminalRequestDeps struct {
	// dir is the private directory of the requests.
	dir string
	// executable is the program the script starts to run the request.
	executable string
	getenv     func(string) string
	now        time.Time
	// launch asks the terminal to open the script.
	launch func(ctx context.Context, scriptPath string) error
}

// openMacTerminal opens Terminal with the command, for OpenTerminal on macOS.
func openMacTerminal(ctx context.Context, command []string) error {
	dir, err := terminalRequestDir()
	if err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the executable: %w", err)
	}
	return openTerminalRequest(ctx, terminalRequestDeps{
		dir: dir, executable: executable, getenv: os.Getenv, now: time.Now(), launch: launchTerminal,
	}, command)
}

func terminalRequestDir() (string, error) {
	base, err := SocketDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, terminalDirName), nil
}

// terminalOpenCommand is the command that asks Terminal to open a script. The
// program is fixed and the script is the only variable part, as one argument:
// nothing goes through a shell.
func terminalOpenCommand(scriptPath string) (program string, args []string) {
	return "/usr/bin/open", []string{"-a", "Terminal", scriptPath}
}

// launchTerminal asks Terminal to open the script. "open" returns as soon as
// the request is accepted, so a success only means that the launcher worked.
func launchTerminal(ctx context.Context, scriptPath string) error {
	program, args := terminalOpenCommand(scriptPath)
	//nolint:gosec // G204: the program is fixed and the path was made by the application.
	output, err := exec.CommandContext(ctx, program, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func openTerminalRequest(ctx context.Context, deps terminalRequestDeps, command []string) error {
	if err := validateArgv(command); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := EnsurePrivateDir(deps.dir); err != nil {
		return err
	}
	removeStaleRequests(deps.dir, deps.now)

	id, err := randomID()
	if err != nil {
		return err
	}
	requestPath := filepath.Join(deps.dir, requestPrefix+id+requestSuffix)
	scriptPath := filepath.Join(deps.dir, requestPrefix+id+scriptSuffix)

	content, err := json.Marshal(terminalRequest{Argv: command, Env: requestEnvironment(deps.getenv)})
	if err != nil {
		return fmt.Errorf("write the terminal request: %w", err)
	}
	if err := createPrivateFile(requestPath, content, 0o600); err != nil {
		return err
	}
	script := "#!/bin/sh\nexec " + shellQuote(deps.executable) + " " + TerminalRequestFlag + " " +
		shellQuote(requestPath) + "\n"
	if err := createPrivateFile(scriptPath, []byte(script), 0o700); err != nil {
		_ = os.Remove(requestPath)
		return err
	}
	if err := deps.launch(ctx, scriptPath); err != nil {
		_ = os.Remove(requestPath)
		_ = os.Remove(scriptPath)
		return fmt.Errorf("open Terminal: %w", err)
	}
	return nil
}

// validateArgv checks a command before it is written or run: a program given by
// an absolute path and arguments a process can receive.
func validateArgv(argv []string) error {
	if len(argv) == 0 || !filepath.IsAbs(argv[0]) {
		return errors.New("the terminal command must start with an absolute program path")
	}
	for _, argument := range argv {
		if strings.ContainsRune(argument, 0) {
			return errors.New("the terminal command has an invalid argument")
		}
	}
	return nil
}

// requestEnvironment returns the allowed variables that the session needs. A
// relative value is dropped: it would depend on the working directory.
func requestEnvironment(getenv func(string) string) map[string]string {
	env := map[string]string{}
	for _, name := range allowedRequestEnv {
		if value := getenv(name); filepath.IsAbs(value) && !strings.ContainsRune(value, 0) {
			env[name] = value
		}
	}
	if len(env) == 0 {
		return nil
	}
	return env
}

// shellQuote writes text as one shell word. Inside single quotes nothing is
// special, so only the single quote itself needs a way out.
func shellQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

func randomID() (string, error) {
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("create a request name: %w", err)
	}
	return hex.EncodeToString(random[:]), nil
}

// createPrivateFile creates a new file that only the user can use. O_EXCL makes
// it fail instead of writing through a file or link that already exists.
func createPrivateFile(path string, content []byte, mode os.FileMode) (err error) {
	//nolint:gosec // G302, G304: the path is in the private directory and the script must be executable.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("create the terminal request: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("write the terminal request: %w", closeErr)
		}
	}()
	// The umask can only remove permissions, so set the mode explicitly.
	if err := file.Chmod(mode); err != nil {
		return fmt.Errorf("protect the terminal request: %w", err)
	}
	if _, err := file.Write(content); err != nil {
		return fmt.Errorf("write the terminal request: %w", err)
	}
	return nil
}

// removeStaleRequests deletes the requests that were never run, for example
// because Terminal failed to open the script. Other files are left alone.
func removeStaleRequests(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, requestPrefix) ||
			(!strings.HasSuffix(name, requestSuffix) && !strings.HasSuffix(name, scriptSuffix)) {
			continue
		}
		if info, err := entry.Info(); err == nil && now.Sub(info.ModTime()) > staleRequestAge {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

// RunTerminalRequest is the internal mode that Terminal reaches through the
// script: it runs the request at path and replaces this process with the
// command. It returns only if the request is refused or cannot be run. allowed
// tells which programs a request may run.
func RunTerminalRequest(path string, allowed func(program string) bool) error {
	dir, err := terminalRequestDir()
	if err != nil {
		return err
	}
	return runTerminalRequest(path, dir, allowed, os.Environ(), execProgram)
}

func execProgram(program string, argv, env []string) error {
	//nolint:gosec // G204: the program was validated by runTerminalRequest and no shell is involved.
	return syscall.Exec(program, argv, env)
}

func runTerminalRequest(
	path, dir string, allowed func(string) bool, environ []string,
	run func(program string, argv, env []string) error,
) error {
	request, err := readTerminalRequest(path, dir)
	if err != nil {
		return err
	}
	if err := validateArgv(request.Argv); err != nil {
		return err
	}
	if !allowed(request.Argv[0]) {
		return fmt.Errorf("the terminal request cannot run %q", request.Argv[0])
	}
	env, err := mergeEnvironment(environ, request.Env)
	if err != nil {
		return err
	}
	return run(request.Argv[0], request.Argv, env)
}

// readTerminalRequest reads and validates the request file, and removes it and
// its script before anything runs, so that a request is used once.
func readTerminalRequest(path, dir string) (terminalRequest, error) {
	var request terminalRequest
	if !filepath.IsAbs(path) || filepath.Dir(path) != filepath.Clean(dir) || !requestName.MatchString(filepath.Base(path)) {
		return request, errors.New("the terminal request is not in the request directory")
	}
	if err := EnsurePrivateDir(dir); err != nil {
		return request, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return request, fmt.Errorf("read the terminal request: %w", err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return request, errors.New("cannot read the owner of the terminal request")
	}
	if err := checkRequestFile(info.Mode(), int(stat.Uid), os.Getuid()); err != nil {
		return request, err
	}

	// O_NOFOLLOW closes the gap between the check above and the open.
	//nolint:gosec // G304: the path is a request file of the private directory, checked above.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return request, fmt.Errorf("read the terminal request: %w", err)
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return request, errors.New("the terminal request changed while it was read")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxRequestBytes+1))
	if err != nil {
		return request, fmt.Errorf("read the terminal request: %w", err)
	}
	// A request is used once, whatever its content.
	_ = os.Remove(path)
	_ = os.Remove(strings.TrimSuffix(path, requestSuffix) + scriptSuffix)
	if len(data) > maxRequestBytes {
		return request, errors.New("the terminal request is too large")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil || decoder.More() {
		return terminalRequest{}, errors.New("the terminal request is not valid")
	}
	return request, nil
}

// checkRequestFile is the access rule of a request file, apart from the file
// system so that every case is tested without special privileges: a regular
// file owned by the user that nobody else can read or write.
func checkRequestFile(mode os.FileMode, ownerID, userID int) error {
	switch {
	case !mode.IsRegular():
		return errors.New("the terminal request is not a regular file")
	case ownerID != userID:
		return fmt.Errorf("the terminal request is owned by user %d, not by user %d", ownerID, userID)
	case mode.Perm()&0o077 != 0:
		return fmt.Errorf("the terminal request is accessible to others (%o)", mode.Perm())
	}
	return nil
}

// mergeEnvironment sets the variables of the request in the environment: an
// existing one is replaced where it is, and a new one is added at the end.
func mergeEnvironment(environ []string, extra map[string]string) ([]string, error) {
	merged := slices.Clone(environ)
	names := make([]string, 0, len(extra))
	for name := range extra {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		value := extra[name]
		if !slices.Contains(allowedRequestEnv, name) || !filepath.IsAbs(value) || strings.ContainsRune(value, 0) {
			return nil, fmt.Errorf("the terminal request cannot set %q", name)
		}
		entry := name + "=" + value
		index := slices.IndexFunc(merged, func(item string) bool { return strings.HasPrefix(item, name+"=") })
		if index >= 0 {
			merged[index] = entry
		} else {
			merged = append(merged, entry)
		}
	}
	return merged, nil
}
