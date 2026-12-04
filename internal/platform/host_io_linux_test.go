//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSysfsHasDevice(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"block/nvme0n1/device", "block/loop0", "class/net/enp4s0/device", "class/net/docker0"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	disk := sysfsHasDevice(filepath.Join(root, "block"))
	if !disk("nvme0n1") || disk("loop0") || disk("missing") {
		t.Error("disk device check does not follow the device entry")
	}
	if disk("../class/net/enp4s0") {
		t.Error("disk device check accepted an unsafe name")
	}
	net := sysfsHasDevice(filepath.Join(root, "class", "net"))
	if !net("enp4s0") || net("docker0") {
		t.Error("network device check does not follow the device entry")
	}
}

func TestReadHostSampleCollectsIO(t *testing.T) {
	sample := ReadHostSample(t.TempDir())
	if !sample.IOSupported {
		t.Fatal("IOSupported = false on Linux")
	}
	for name := range sample.Disks {
		if !eligibleHostDisk(name) {
			t.Errorf("disk %q is not eligible", name)
		}
	}
	for name := range sample.Networks {
		if !eligibleHostInterface(name) {
			t.Errorf("interface %q is not eligible", name)
		}
	}
	if sample.DisksKnown != (len(sample.Disks) > 0) || sample.NetworksKnown != (len(sample.Networks) > 0) {
		t.Errorf("known flags disagree with maps: %+v", sample)
	}
}
