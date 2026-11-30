package environment

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCheckQEMU(t *testing.T) {
	version := func(output string, err error) func(*Discoverer) {
		return func(d *Discoverer) {
			d.QEMUVersion = func(context.Context, string) ([]byte, error) { return []byte(output), err }
		}
	}
	lookPath := func(err error) func(*Discoverer) {
		return func(d *Discoverer) {
			d.LookPath = func(string) (string, error) { return "", err }
		}
	}

	tests := []struct {
		name        string
		setup       func(*Discoverer)
		wantStatus  Status
		wantVersion string
	}{
		{name: "present", setup: func(*Discoverer) {}, wantStatus: Present, wantVersion: "8.2.2"},
		{name: "not found", setup: lookPath(exec.ErrNotFound), wantStatus: Missing},
		{name: "path does not exist", setup: lookPath(fs.ErrNotExist), wantStatus: Missing},
		{name: "permission denied", setup: lookPath(fs.ErrPermission), wantStatus: Inaccessible},
		{name: "fails to run", setup: version("", errors.New("boom")), wantStatus: Inaccessible},
		{
			name:       "recommended minimum",
			setup:      version("QEMU emulator version 6.2.0", nil),
			wantStatus: Present, wantVersion: "6.2.0",
		},
		{
			name:       "below recommended",
			setup:      version("QEMU emulator version 6.1.1", nil),
			wantStatus: BelowRecommended, wantVersion: "6.1.1",
		},
		{
			name:       "two part version",
			setup:      version("QEMU emulator version 5.2", nil),
			wantStatus: BelowRecommended, wantVersion: "5.2",
		},
		{name: "unknown format", setup: version("something else", nil), wantStatus: Present},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			discoverer := healthy()
			tt.setup(&discoverer)

			got := discoverer.checkQEMU(context.Background())

			if got.Status != tt.wantStatus || got.DetectedVersion != tt.wantVersion || !got.Required {
				t.Errorf("checkQEMU() = %+v, want %q %q", got, tt.wantStatus, tt.wantVersion)
			}
			if (got.Guidance == nil) != (got.Status == Present) {
				t.Errorf("Guidance = %+v for status %q", got.Guidance, got.Status)
			}
		})
	}
}

func TestCheckQEMUUsesTheLimaVariable(t *testing.T) {
	discoverer := healthy()
	discoverer.Getenv = func(key string) string {
		if key == "QEMU_SYSTEM_X86_64" {
			return "/opt/qemu -cpu max"
		}
		return ""
	}
	var searched string
	discoverer.LookPath = func(name string) (string, error) {
		searched = name
		return "", exec.ErrNotFound
	}

	got := discoverer.checkQEMU(context.Background())

	if searched != "/opt/qemu" || !strings.Contains(got.Problem, "/opt/qemu") {
		t.Errorf("searched %q, problem %q", searched, got.Problem)
	}
}

func TestCheckQEMUUnsupportedArchitecture(t *testing.T) {
	discoverer := healthy()
	discoverer.GOARCH = "mips"

	if got := discoverer.checkQEMU(context.Background()); got.Status != Missing {
		t.Errorf("checkQEMU() = %+v", got)
	}
}

func TestRunQEMUVersion(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The test binary rejects the flag, which is enough to exercise a failure.
	if _, err := runQEMUVersion(context.Background(), path+"-missing"); err == nil {
		t.Error("runQEMUVersion() error = nil for a missing binary")
	}
}
