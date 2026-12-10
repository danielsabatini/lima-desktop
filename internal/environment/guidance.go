package environment

// Official pages used as the only source of the guidance.
const (
	limaInstallURL  = "https://lima-vm.io/docs/installation/"
	qemuDownloadURL = "https://www.qemu.org/download/"
)

// qemuCommand returns the installation command published on the official QEMU
// download page for a distribution ID, or "".
func qemuCommand(id string) string {
	switch id {
	case "arch":
		return "pacman -S qemu"
	case "debian", "ubuntu":
		return "apt-get install qemu-system"
	case "fedora":
		return "dnf install @virtualization"
	case "gentoo":
		return "emerge --ask app-emulation/qemu"
	case "rhel", "centos":
		return "yum install qemu-kvm"
	case "suse", "opensuse":
		return "zypper install qemu"
	default:
		return ""
	}
}

func qemuGuidance(osRelease []byte) Guidance {
	guidance := Guidance{
		Summary:          "Install QEMU with the package manager of your distribution.",
		DocumentationURL: qemuDownloadURL,
	}
	// The first known ID wins, so the distribution comes before its family.
	for _, id := range distributionIDs(osRelease) {
		if command := qemuCommand(id); command != "" {
			guidance.Commands = []string{command}
			guidance.RequiresAdmin = true
			break
		}
	}
	return guidance
}

func limaInstallGuidance(goos string) Guidance {
	guidance := Guidance{
		Summary:          "Install Lima using one of the official methods.",
		DocumentationURL: limaInstallURL,
	}
	// Homebrew and Nix are official installation methods on Linux and macOS.
	// MacPorts needs root, so it is only reachable through the documentation.
	if goos == "linux" || goos == "darwin" {
		guidance.Commands = []string{"brew install lima", "nix-env -i lima"}
	}
	return guidance
}

func limaFixGuidance() Guidance {
	return Guidance{
		Summary:          "Check the Lima installation, its permissions and the LIMACTL variable.",
		DocumentationURL: limaInstallURL,
	}
}

func limaUpgradeGuidance() Guidance {
	return Guidance{
		Summary:          "Upgrade Lima using the same method used to install it.",
		DocumentationURL: limaInstallURL,
	}
}
