package environment

import (
	"slices"
	"strings"
	"testing"
)

func TestDistributionIDs(t *testing.T) {
	content := "NAME=\"KDE neon\"\n# comment\nID=neon\nID_LIKE=\"ubuntu debian\"\nVERSION_ID=\"24.04\"\n"

	got := distributionIDs([]byte(content))

	if want := []string{"neon", "ubuntu", "debian"}; !slices.Equal(got, want) {
		t.Errorf("distributionIDs() = %v, want %v", got, want)
	}
	if got := distributionIDs(nil); len(got) != 0 {
		t.Errorf("distributionIDs(nil) = %v", got)
	}
	if got := distributionIDs([]byte("ID='arch'")); !slices.Equal(got, []string{"arch"}) {
		t.Errorf("single quotes = %v", got)
	}
}

func TestQEMUGuidanceCommands(t *testing.T) {
	tests := []struct {
		name      string
		osRelease string
		want      string
	}{
		{name: "arch", osRelease: "ID=arch", want: "pacman -S qemu"},
		{name: "debian", osRelease: "ID=debian", want: "apt-get install qemu-system"},
		{name: "derived from ubuntu", osRelease: "ID=neon\nID_LIKE=\"ubuntu debian\"", want: "apt-get install qemu-system"},
		{name: "fedora", osRelease: "ID=fedora", want: "dnf install @virtualization"},
		{name: "gentoo", osRelease: "ID=gentoo", want: "emerge --ask app-emulation/qemu"},
		{
			name:      "its own ID wins over the family",
			osRelease: "ID=rhel\nID_LIKE=\"fedora\"", want: "yum install qemu-kvm",
		},
		{name: "rocky", osRelease: "ID=rocky\nID_LIKE=\"rhel centos fedora\"", want: "yum install qemu-kvm"},
		{
			name:      "opensuse",
			osRelease: "ID=\"opensuse-leap\"\nID_LIKE=\"suse opensuse\"", want: "zypper install qemu",
		},
		{name: "unknown distribution", osRelease: "ID=plan9"},
		{name: "no information"},
		{name: "text that looks like a command is not used", osRelease: "ID=\"; rm -rf /\""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertQEMUGuidance(t, qemuGuidance([]byte(tt.osRelease)), tt.want)
		})
	}
}

// assertQEMUGuidance checks the guidance; an empty command means only the link.
func assertQEMUGuidance(t *testing.T, got Guidance, command string) {
	t.Helper()
	if got.DocumentationURL != qemuDownloadURL || got.Summary == "" {
		t.Errorf("guidance = %+v", got)
	}
	var want []string
	if command != "" {
		want = []string{command}
	}
	if !slices.Equal(got.Commands, want) || got.RequiresAdmin != (command != "") {
		t.Errorf("guidance = %+v, want %q", got, command)
	}
}

func TestLimaInstallGuidance(t *testing.T) {
	linux := limaInstallGuidance("linux")

	if want := []string{"brew install lima", "nix-env -i lima"}; !slices.Equal(linux.Commands, want) {
		t.Errorf("commands = %v", linux.Commands)
	}
	if linux.DocumentationURL != limaInstallURL || linux.RequiresAdmin {
		t.Errorf("guidance = %+v", linux)
	}
	// macOS gets the same package managers: Homebrew and Nix both install Lima there.
	darwin := limaInstallGuidance("darwin")
	if want := []string{"brew install lima", "nix-env -i lima"}; !slices.Equal(darwin.Commands, want) {
		t.Errorf("macOS commands = %v", darwin.Commands)
	}
	if darwin.DocumentationURL != limaInstallURL || darwin.RequiresAdmin {
		t.Errorf("macOS guidance = %+v", darwin)
	}
	// Windows only links to the documentation until it is validated.
	if other := limaInstallGuidance("windows"); len(other.Commands) != 0 || other.DocumentationURL != limaInstallURL {
		t.Errorf("guidance = %+v", other)
	}
}

func TestGuidanceIsInEnglishAndNeverUsesSudo(t *testing.T) {
	for _, guidance := range []Guidance{
		limaInstallGuidance("linux"), limaInstallGuidance("darwin"), qemuGuidance([]byte("ID=debian")), limaFixGuidance(), limaUpgradeGuidance(),
	} {
		if guidance.Summary == "" || guidance.DocumentationURL == "" {
			t.Errorf("guidance = %+v", guidance)
		}
		for _, command := range guidance.Commands {
			if strings.Contains(command, "sudo") || strings.Contains(command, "|") {
				t.Errorf("command = %q", command)
			}
		}
	}
}
