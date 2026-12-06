package platform

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestLogDir(t *testing.T) {
	tests := []struct {
		name      string
		stateHome string
		want      string
	}{
		{name: "uses XDG_STATE_HOME", stateHome: "/state", want: "/state/lima-desktop"},
		{name: "falls back when unset", want: "/home/user/.local/state/lima-desktop"},
		{name: "ignores a relative value", stateHome: "state", want: "/home/user/.local/state/lima-desktop"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", "/home/user")
			t.Setenv("XDG_STATE_HOME", tt.stateHome)

			got, err := LogDir()
			if err != nil {
				t.Fatalf("LogDir() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("LogDir() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLogDirWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_STATE_HOME", "")

	if got, err := LogDir(); err == nil {
		t.Fatalf("LogDir() = %q, want an error", got)
	}
}

func TestSocketDir(t *testing.T) {
	fallback := filepath.Join(os.TempDir(), "lima-desktop-"+strconv.Itoa(os.Getuid()))

	tests := []struct {
		name       string
		runtimeDir string
		want       string
	}{
		{name: "uses XDG_RUNTIME_DIR", runtimeDir: "/run/user/1000", want: "/run/user/1000/lima-desktop"},
		{name: "falls back to a per-user temporary directory", want: fallback},
		{name: "ignores a relative value", runtimeDir: "run", want: fallback},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_RUNTIME_DIR", tt.runtimeDir)

			got, err := SocketDir()
			if err != nil {
				t.Fatalf("SocketDir() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("SocketDir() = %q, want %q", got, tt.want)
			}
		})
	}
}
