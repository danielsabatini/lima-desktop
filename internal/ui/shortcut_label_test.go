package ui

import "testing"

func TestRefreshShortcutLabel(t *testing.T) {
	for goos, want := range map[string]string{
		"darwin":  "Command+R",
		"linux":   "Ctrl+R",
		"windows": "Ctrl+R",
		"":        "Ctrl+R",
	} {
		if got := refreshShortcutLabel(goos); got != want {
			t.Errorf("refreshShortcutLabel(%q) = %q, want %q", goos, got, want)
		}
	}
}
