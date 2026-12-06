package applog

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"lima-desktop/internal/platform"
)

const (
	fileName = "lima-desktop.log"
	// With two backups the log never takes more than 3 MiB.
	maxFileSize = 1 << 20
	backupCount = 2
)

// Log is the application log.
type Log struct {
	// Logger writes redacted records.
	Logger *slog.Logger
	// Path is the log file, or "" if it could not be opened.
	Path string

	output *fallbackWriter
	file   io.Closer
}

// Open starts the log in dir. It always returns a usable Log: if the file cannot
// be used, records go to the standard error and Problem explains why. redact is
// applied to every text before it is written.
func Open(dir string, redact func(string) string) *Log {
	return open(dir, redact, os.Stderr)
}

func open(dir string, redact func(string) string, fallback io.Writer) *Log {
	log := &Log{output: &fallbackWriter{fallback: fallback}}

	path := filepath.Join(dir, fileName)
	err := platform.EnsurePrivateDir(dir)
	if err == nil {
		var file *rotatingFile
		if file, err = openRotatingFile(path, maxFileSize, backupCount); err == nil {
			log.Path, log.file, log.output.primary = path, file, file
		}
	}
	if err != nil {
		log.output.problem = fmt.Errorf("log file unavailable: %w", err)
	}

	handler := slog.NewTextHandler(log.output, &slog.HandlerOptions{
		ReplaceAttr: redactAttr(redact),
	})
	log.Logger = slog.New(handler)
	if err != nil {
		log.Logger.Warn("log file unavailable", "error", err)
	}
	return log
}

// Problem returns why the log file is not being written, or nil.
func (l *Log) Problem() error {
	return l.output.lastProblem()
}

// Close closes the log file.
func (l *Log) Close() error {
	if l.file == nil {
		return nil
	}
	return l.file.Close()
}

// redactAttr redacts the message and every attribute that may carry text.
func redactAttr(redact func(string) string) func([]string, slog.Attr) slog.Attr {
	return func(_ []string, attr slog.Attr) slog.Attr {
		switch attr.Value.Kind() {
		case slog.KindString:
			attr.Value = slog.StringValue(redact(attr.Value.String()))
		case slog.KindAny:
			// The source of a record is a position in the code, not external text.
			if attr.Key != slog.SourceKey && attr.Key != slog.LevelKey {
				attr.Value = slog.StringValue(redact(fmt.Sprint(attr.Value.Any())))
			}
		}
		return attr
	}
}

// fallbackWriter writes to primary and, if that fails, to fallback, remembering
// the failure so that the interface can warn the user.
type fallbackWriter struct {
	fallback io.Writer

	// mu protects the fields below.
	mu      sync.Mutex
	primary io.Writer
	problem error
}

func (w *fallbackWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.primary != nil {
		_, err := w.primary.Write(p)
		if err == nil {
			return len(p), nil
		}
		w.problem = fmt.Errorf("log file unavailable: %w", err)
	}
	return w.fallback.Write(p)
}

func (w *fallbackWriter) lastProblem() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.problem
}
