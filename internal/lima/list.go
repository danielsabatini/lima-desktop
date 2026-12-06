package lima

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"lima-desktop/internal/platform"
)

// maxListBytes limits the output of "limactl list".
const maxListBytes = 16 << 20

// Resources holds the resources allocated to an instance. A nil value means that
// Lima did not report it, which is different from zero.
type Resources struct {
	CPUs *int
	// Memory and Disk are sizes in bytes.
	Memory *int64
	Disk   *int64
}

// Mount is a folder of the host that an instance can reach.
type Mount struct {
	// Location is redacted: the home folder is written as "~".
	Location string
	Writable bool
}

// Instance is a virtual machine reported by Lima.
type Instance struct {
	// Name identifies the instance. It is external input: validate it with
	// ValidateName before passing it to a command.
	Name   string
	State  State
	Dir    string
	VMType string
	Arch   string
	// OS is the type of the guest system, such as "Linux", or "".
	OS        string
	Resources Resources
	// Protected instances cannot be deleted.
	Protected bool
	// MinimumLimaVersion is the oldest Lima able to manage the instance, or "".
	MinimumLimaVersion string
	// Mounts are the folders of the host it can reach. MountsKnown tells an
	// instance without any from one whose configuration was not reported.
	Mounts      []Mount
	MountsKnown bool
	// SerialConsole reports that a usable QEMU serial.sock is present.
	SerialConsole bool
	// Display is video.display of the configuration ("none" when not set), and
	// DisplayActive reports that Lima offers its VNC session now.
	Display       string
	DisplayActive bool
	// Access holds the guest user and SSH metadata reported by Lima.
	Access Access
	// AdditionalDisks are the Lima disks the configuration attaches.
	// AdditionalDisksKnown tells an instance without any from one whose
	// configuration was not reported.
	AdditionalDisks      []AdditionalDisk
	AdditionalDisksKnown bool
	// Networks are the ones the configuration adds to the default user-mode
	// network. NetworksKnown tells an instance without any from one whose
	// configuration was not reported.
	Networks      []InstanceNetwork
	NetworksKnown bool
	// Message and Errors are already redacted.
	Message string
	Errors  []string
}

// InstanceNetwork is a network added by the configuration of an instance. Lima
// is the name of a network of "limactl network"; Socket, VZNAT and VNL are the
// other kinds, which the application only shows and preserves.
type InstanceNetwork struct {
	Lima string
	// Socket and VNL are redacted: the home folder is written as "~".
	Socket string
	VZNAT  bool
	VNL    string
	// Interface is the name inside the guest.
	Interface  string
	MACAddress string
	Metric     int
}

// AdditionalDisk is a Lima disk attached by the configuration of an instance.
type AdditionalDisk struct {
	Name string
	// MountPoint is the one configured, or "" for the default of Lima.
	MountPoint string
	// NotMounted reports a disk attached with "mount: false", which Lima 2.3.0
	// or later does not mount in the guest.
	NotMounted bool
}

// MountPath returns the configured or default guest path. NotMounted indicates
// separately whether the guest mounts the disk there.
func (d AdditionalDisk) MountPath() string {
	if d.MountPoint != "" {
		return d.MountPoint
	}
	return defaultDiskMountPoint(d.Name)
}

func defaultDiskMountPoint(name string) string {
	return "/mnt/lima-" + name
}

// RequiresNewerLima reports whether the instance needs a newer Lima than the
// installed one. A requirement that cannot be understood counts as newer.
func (i Instance) RequiresNewerLima(installed string) bool {
	if i.MinimumLimaVersion == "" {
		return false
	}
	ok, err := AtLeast(installed, i.MinimumLimaVersion)
	return err != nil || !ok
}

// listEntry lists the only fields of "limactl list --json" that are decoded. The
// rest of the output, including IdentityFile, provisioning scripts and
// arbitrary parameters, never enters the application (FR-037).
type listEntry struct {
	Name          string   `json:"name"`
	Status        string   `json:"status"`
	Dir           string   `json:"dir"`
	VMType        string   `json:"vmType"`
	Arch          string   `json:"arch"`
	Hostname      string   `json:"hostname"`
	SSHAddress    string   `json:"sshAddress"`
	SSHLocalPort  int      `json:"sshLocalPort"`
	SSHConfigFile string   `json:"sshConfigFile"`
	CPUs          *int     `json:"cpus"`
	Memory        *int64   `json:"memory"`
	Disk          *int64   `json:"disk"`
	Protected     bool     `json:"protected"`
	Message       string   `json:"message"`
	Errors        []string `json:"errors"`
	Config        struct {
		MinimumLimaVersion string `json:"minimumLimaVersion"`
		OS                 string `json:"os"`
		User               struct {
			Name string `json:"name"`
		} `json:"user"`
		SSH struct {
			LoadDotSSHPubKeys bool `json:"loadDotSSHPubKeys"`
		} `json:"ssh"`
		Video struct {
			Display string `json:"display"`
		} `json:"video"`
		Mounts []struct {
			Location string `json:"location"`
			Writable bool   `json:"writable"`
		} `json:"mounts"`
		AdditionalDisks []struct {
			Name       string `json:"name"`
			MountPoint string `json:"mountPoint"`
			Mount      *bool  `json:"mount"`
		} `json:"additionalDisks"`
		Networks []struct {
			Lima       string `json:"lima"`
			Socket     string `json:"socket"`
			VZNAT      bool   `json:"vzNAT"`
			VNL        string `json:"vnl"`
			Interface  string `json:"interface"`
			MACAddress string `json:"macAddress"`
			Metric     int    `json:"metric"`
		} `json:"networks"`
	} `json:"config"`
}

// List runs "limactl list --json". It returns every instance or an error, never a
// partial list, which could make an existing instance look deleted.
func (c Client) List(ctx context.Context) ([]Instance, error) {
	const what = "list instances"
	output, err := c.query(ctx, what, maxListBytes, "list", "--json")
	if err != nil {
		return nil, err
	}

	var instances []Instance
	// The output has one JSON object per line.
	for line := range bytes.Lines(output) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		instance, err := c.parseInstance(line)
		if err != nil {
			return nil, unreadableOutput(what, fmt.Errorf("instance %d: %w", len(instances)+1, err))
		}
		instances = append(instances, instance)
	}
	return instances, nil
}

func (c Client) parseInstance(line []byte) (Instance, error) {
	var entry listEntry
	if err := json.Unmarshal(line, &entry); err != nil {
		return Instance{}, err
	}
	if entry.Name == "" {
		return Instance{}, errors.New("the name is missing")
	}

	instance := Instance{
		Name:               entry.Name,
		State:              ParseState(entry.Status),
		Dir:                entry.Dir,
		VMType:             entry.VMType,
		Arch:               entry.Arch,
		OS:                 entry.Config.OS,
		Resources:          Resources{CPUs: entry.CPUs, Memory: entry.Memory, Disk: entry.Disk},
		Protected:          entry.Protected,
		MinimumLimaVersion: entry.Config.MinimumLimaVersion,
		Message:            c.Redactor.Redact(entry.Message),
	}
	// A configuration always names the system; without it nothing is known.
	instance.MountsKnown = entry.Config.OS != ""
	instance.AdditionalDisksKnown = instance.MountsKnown
	for _, disk := range entry.Config.AdditionalDisks {
		instance.AdditionalDisks = append(instance.AdditionalDisks,
			AdditionalDisk{
				Name: disk.Name, MountPoint: disk.MountPoint, NotMounted: disk.Mount != nil && !*disk.Mount,
			})
	}
	instance.NetworksKnown = instance.MountsKnown
	for _, network := range entry.Config.Networks {
		instance.Networks = append(instance.Networks, InstanceNetwork{
			Lima: network.Lima, Socket: c.Redactor.Redact(network.Socket), VZNAT: network.VZNAT,
			VNL: c.Redactor.Redact(network.VNL), Interface: network.Interface,
			MACAddress: network.MACAddress, Metric: network.Metric,
		})
	}
	port := entry.SSHLocalPort
	if port < 0 || port > 65535 {
		port = 0
	}
	instance.Access = Access{
		User:              entry.Config.User.Name,
		Hostname:          entry.Hostname,
		SSHAddress:        entry.SSHAddress,
		SSHLocalPort:      port,
		SSHConfigFile:     entry.SSHConfigFile,
		LoadDotSSHPubKeys: entry.Config.SSH.LoadDotSSHPubKeys,
		Known:             entry.Config.OS != "" || entry.Config.User.Name != "",
	}
	if instance.VMType == "qemu" && instance.Dir != "" {
		instance.SerialConsole = platform.HasSerialSocket(instance.Dir)
	}
	instance.Display = entry.Config.Video.Display
	instance.DisplayActive = instance.Display == displayVNC && hasDisplaySession(instance.Dir)
	for _, mount := range entry.Config.Mounts {
		instance.Mounts = append(instance.Mounts,
			Mount{Location: c.Redactor.Redact(mount.Location), Writable: mount.Writable})
	}
	if len(entry.Errors) > 0 {
		instance.Errors = c.Redactor.Lines(entry.Errors)
	}
	return instance, nil
}
