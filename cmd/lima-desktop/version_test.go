package main

import (
	"bytes"
	"strings"
	"testing"

	"lima-desktop/internal/buildinfo"
)

func TestHandleVersionFlag(t *testing.T) {
	info := buildinfo.Info{
		Version:   "0.1.0",
		Commit:    "abc1234",
		BuildTime: "2026-12-05T18:00:00Z",
		OS:        "linux",
		Arch:      "amd64",
	}

	var out bytes.Buffer
	if !handleVersionFlag([]string{"lima-desktop", "--version"}, &out, info) {
		t.Fatal("handleVersionFlag did not match --version")
	}
	got := out.String()
	for _, want := range []string{
		"Lima Desktop 0.1.0",
		"Commit: abc1234",
		"Built: 2026-12-05T18:00:00Z",
		"Platform: linux/amd64",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}

	out.Reset()
	if handleVersionFlag([]string{"lima-desktop"}, &out, info) {
		t.Error("matched when no --version flag was passed")
	}
	if handleVersionFlag([]string{"lima-desktop", "--version", "extra"}, &out, info) {
		t.Error("matched with unexpected extra argument")
	}
	if out.Len() != 0 {
		t.Errorf("unexpected output: %q", out.String())
	}
}
