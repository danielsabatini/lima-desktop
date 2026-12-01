package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/lima"
)

func TestAccessDetailsStoppedAndRunning(t *testing.T) {
	fake := consoleServices()
	fake.instances[0].Access = lima.Access{
		User: "ana", Hostname: "lima-db", SSHAddress: "127.0.0.1", SSHLocalPort: 60022,
		SSHConfigFile: "/home/user/.lima/db/ssh.config", Known: true,
	}
	fake.instances[1].Access = lima.Access{
		User: "ana", Hostname: "lima-web", SSHAddress: "127.0.0.1", SSHLocalPort: 44585,
		SSHConfigFile: "/home/user/.lima/web/ssh.config", LoadDotSSHPubKeys: true, Known: true,
	}
	window := openWindow(t, fake)

	// Stopped instance shows key source in caption and "Not running" without port.
	selectInstance(t, window, "db")
	if got := window.details.value("Guest user"); got != "ana" {
		t.Errorf("Guest user = %q, want ana", got)
	}
	if got := window.details.sshTitle.Text; got != "SSH (Lima key)" {
		t.Errorf("Stopped SSH title = %q", got)
	}
	if got := window.details.value("SSH access"); got != "Not running" {
		t.Errorf("Stopped SSH access = %q, want Not running", got)
	}

	// Running instance includes address, port and key source.
	selectInstance(t, window, "web")
	if got := window.details.sshTitle.Text; got != "SSH (Lima + ~/.ssh)" {
		t.Errorf("Running SSH title = %q", got)
	}
	if got := window.details.value("SSH access"); got != "127.0.0.1:44585" {
		t.Errorf("Running SSH access = %q", got)
	}
}

func TestAccessDetailsUnknownFallback(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[0].Access = lima.Access{}
	window := openWindow(t, fake)
	selectInstance(t, window, "db")

	if got := window.details.value("Guest user"); got != notAvailable {
		t.Errorf("Guest user = %q, want %q", got, notAvailable)
	}
	if got := window.details.value("SSH access"); got != notAvailable {
		t.Errorf("SSH access = %q, want %q", got, notAvailable)
	}
}

func TestCLIDialogIncludesCopyableSSHCommand(t *testing.T) {
	fake := runningAndStopped()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	test.Tap(window.actions.commands)
	const want = "ssh -F /home/user/.lima/web/ssh.config lima-web"
	assertShows(t, window, "SSH", want)
	copyShellCommand(t, window, want)
	if len(fake.ran) != 0 {
		t.Fatalf("copying SSH command ran actions: %v", fake.ran)
	}
	test.Tap(findButton(t, window, "Close"))
}

func TestConsolePasswordNoteOnlyForQEMU(t *testing.T) {
	fake := runningAndStopped()
	fake.instances[1].VMType = "vz"
	window := openWindow(t, fake)

	selectInstance(t, window, "db")
	assertShows(t, window, consoleLoginNote)

	selectInstance(t, window, "web")
	assertHides(t, window, consoleLoginNote)
}

func TestAccessDetailsFitSmallestWindow(t *testing.T) {
	window := openWindow(t, consoleServices())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	selectInstance(t, window, "web")
	assertDetailsFit(t, window, "access running 800x600")
}
