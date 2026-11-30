package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClientGuestOSCommand(t *testing.T) {
	runner := &fakeRunner{result: Result{Stdout: []byte("PRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\nID=debian\n")}}

	got, err := Client{Runner: runner}.GuestOS(context.Background(), "dev")
	if err != nil || got != "Debian GNU/Linux 13 (trixie)" {
		t.Fatalf("GuestOS() = (%q, %v)", got, err)
	}

	command := runner.commands[0]
	// A fixed read only command that never starts the instance (FR-060, FR-061).
	want := []string{"shell", "--start=false", "--workdir=/", "dev", "cat", "/etc/os-release"}
	if !slices.Equal(command.Args, want) {
		t.Errorf("args = %q, want %q", command.Args, want)
	}
	if command.Detached || command.StdoutLimit != 64<<10 {
		t.Errorf("command = %+v", command)
	}
	if runner.deadline <= 0 || runner.deadline > 15*time.Second {
		t.Errorf("deadline = %v", runner.deadline)
	}
}

func TestClientGuestOSParsing(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "pretty name", content: "NAME=Alpine\nPRETTY_NAME=\"Alpine Linux v3.24\"\n", want: "Alpine Linux v3.24"},
		{name: "name and version", content: "NAME=\"Fedora Linux\"\nVERSION_ID=45\n", want: "Fedora Linux 45"},
		{name: "name only", content: "NAME='Arch Linux'", want: "Arch Linux"},
		{name: "control characters are removed", content: "PRETTY_NAME=\"Evil\x1b[31m\tOS\x00\"", want: "Evil[31mOS"},
		{name: "long names are cut", content: "PRETTY_NAME=" + strings.Repeat("é", 200), want: strings.Repeat("é", 80)},
		{name: "windows line endings", content: "PRETTY_NAME=\"A\"\r\n", want: "A"},
		{name: "nothing useful", content: "ID=x\nHOME_URL=http://x\n"},
		{name: "empty name", content: "PRETTY_NAME=\"\"\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &fakeRunner{result: Result{Stdout: []byte(tt.content)}}

			got, err := Client{Runner: runner}.GuestOS(context.Background(), "dev")

			if got != tt.want || (err == nil) != (tt.want != "") {
				t.Errorf("GuestOS() = (%q, %v), want %q", got, err, tt.want)
			}
		})
	}
}

func TestClientGuestOSFailures(t *testing.T) {
	runner := &fakeRunner{err: &ExitError{Code: 255}}

	_, err := Client{Runner: runner}.GuestOS(context.Background(), "dev")

	var structured *Error
	if !errors.As(err, &structured) || !structured.Retryable {
		t.Errorf("GuestOS() error = %v", err)
	}

	unsafe := &fakeRunner{}
	if _, err := (Client{Runner: unsafe}).GuestOS(context.Background(), "--start"); !errors.Is(err, ErrInvalidName) {
		t.Errorf("GuestOS() error = %v, want an invalid name", err)
	}
	if len(unsafe.commands) != 0 {
		t.Errorf("commands = %v", unsafe.commands)
	}
}

// The fixture is the real answer of a Debian guest.
func TestClientGuestOSContract(t *testing.T) {
	runner := &fakeRunner{result: Result{Stdout: fixture(t, "guest", "debian-13.os-release")}}

	got, err := Client{Runner: runner}.GuestOS(context.Background(), "dev")

	if err != nil || got != "Debian GNU/Linux 13 (trixie)" {
		t.Errorf("GuestOS() = (%q, %v)", got, err)
	}
}
