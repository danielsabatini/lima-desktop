package applog

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func redact(text string) string {
	return strings.ReplaceAll(text, "SECRET", "[redacted]")
}

func TestOpenWritesRedactedRecords(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	var fallback bytes.Buffer

	log := open(dir, redact, &fallback)
	log.Logger.Info("message SECRET",
		"text", "value SECRET",
		"error", errors.New("failed SECRET"),
		"list", []string{"SECRET"},
		"count", 3)
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	content := readFile(t, log.Path)
	if log.Path != filepath.Join(dir, "lima-desktop.log") {
		t.Errorf("Path = %q", log.Path)
	}
	if strings.Contains(content, "SECRET") {
		t.Errorf("log contains a secret: %s", content)
	}
	if !strings.Contains(content, "count=3") || strings.Count(content, "[redacted]") != 4 {
		t.Errorf("unexpected log content: %s", content)
	}
	if log.Problem() != nil || fallback.Len() != 0 {
		t.Errorf("Problem() = %v, fallback = %q", log.Problem(), fallback.String())
	}
}

func TestOpenFallsBackWhenTheDirectoryIsUnusable(t *testing.T) {
	var fallback bytes.Buffer

	log := open("relative/dir", redact, &fallback)
	log.Logger.Warn("still logged SECRET")

	if log.Problem() == nil || log.Path != "" {
		t.Errorf("Problem() = %v, Path = %q, want a problem and no path", log.Problem(), log.Path)
	}
	if got := fallback.String(); !strings.Contains(got, "still logged [redacted]") {
		t.Errorf("fallback = %q", got)
	}
	if err := log.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestWriteFailureFallsBack(t *testing.T) {
	var fallback bytes.Buffer
	log := open(filepath.Join(t.TempDir(), "logs"), redact, &fallback)

	// Closing the file makes every later write fail, like a full disk would.
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	log.Logger.Info("after failure")

	if log.Problem() == nil {
		t.Error("Problem() = nil, want the write failure")
	}
	if !strings.Contains(fallback.String(), "after failure") {
		t.Errorf("fallback = %q", fallback.String())
	}
}

func TestOpenUsesStandardError(t *testing.T) {
	log := Open(filepath.Join(t.TempDir(), "logs"), redact)

	if log.Problem() != nil {
		t.Errorf("Problem() = %v", log.Problem())
	}
	if err := log.Close(); err != nil {
		t.Error(err)
	}
}
