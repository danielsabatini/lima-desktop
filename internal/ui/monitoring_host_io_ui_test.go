package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/inventory"
)

func hostIOServices() *fakeServices {
	fake := monitoringServices()
	fake.instances = nil
	fake.hostSample.IOSupported = true
	fake.hostSample.DiskIO = map[string]inventory.DiskCounters{"nvme0n1": {ReadBytes: 1 << 30, WriteBytes: 2 << 30}}
	fake.hostSample.DiskIOKnown = true
	fake.hostSample.NetIO = map[string]inventory.NetCounters{"enp4s0": {RXBytes: 1_000_000, TXBytes: 2_000_000}}
	fake.hostSample.NetIOKnown = true
	return fake
}

// stepHostIO advances the host counters by 12 MiB read, 4 MiB written,
// 10 MB received and 2.5 MB sent over 5 seconds.
func stepHostIO(fake *fakeServices) {
	fake.clock = fake.clock.Add(5 * time.Second)
	disk := fake.hostSample.DiskIO["nvme0n1"]
	fake.hostSample.DiskIO = map[string]inventory.DiskCounters{"nvme0n1": {
		ReadBytes: disk.ReadBytes + 60<<20, WriteBytes: disk.WriteBytes + 20<<20,
	}}
	net := fake.hostSample.NetIO["enp4s0"]
	fake.hostSample.NetIO = map[string]inventory.NetCounters{"enp4s0": {
		RXBytes: net.RXBytes + 10_000_000, TXBytes: net.TXBytes + 2_500_000,
	}}
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
}

func TestResourcesShowsHostIORates(t *testing.T) {
	fake := hostIOServices()
	window := openWindow(t, fake)
	openResourcesDialog(t, window)
	toggleHostMonitoring(window)

	d := window.resourcing
	if !d.ioGrid.Visible() {
		t.Fatal("host I/O grid hidden on a supported platform")
	}
	if d.diskRead.Text != notAvailable || d.diskWrite.Text != notAvailable ||
		d.netRX.Text != notAvailable || d.netTX.Text != notAvailable {
		t.Fatalf("1st sample = %q %q %q %q, want Not available",
			d.diskRead.Text, d.diskWrite.Text, d.netRX.Text, d.netTX.Text)
	}

	stepHostIO(fake)
	if d.diskRead.Text != "12 MiB/s" || d.diskWrite.Text != "4 MiB/s" {
		t.Errorf("disk = %q / %q, want 12 MiB/s / 4 MiB/s", d.diskRead.Text, d.diskWrite.Text)
	}
	if d.netRX.Text != "16 Mbps" || d.netTX.Text != "4 Mbps" {
		t.Errorf("network = %q / %q, want 16 Mbps / 4 Mbps", d.netRX.Text, d.netTX.Text)
	}
}

func TestResourcesHidesHostIOWhenUnsupported(t *testing.T) {
	fake := monitoringServices()
	window := openWindow(t, fake)
	openResourcesDialog(t, window)
	toggleHostMonitoring(window)
	if window.resourcing.ioGrid.Visible() {
		t.Error("host I/O grid visible on an unsupported platform")
	}
}

func TestHostIOLayoutFit(t *testing.T) {
	fake := hostIOServices()
	window := openWindow(t, fake)
	openResourcesDialog(t, window)
	toggleHostMonitoring(window)
	stepHostIO(fake)
	pressKey(window, fyne.KeyEscape)

	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight),
			fyne.NewSize(windowWidth, windowHeight),
		} {
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			openResourcesDialog(t, window)
			assertCloseFits(t, window, choice, size, "Resources")
			if need, have := window.resourcing.body.Content.MinSize().Height, window.resourcing.body.Size().Height; need > have {
				t.Errorf("%s %v: Resources needs vertical scroll (content %v > viewport %v)", choice, size, need, have)
			}
			pressKey(window, fyne.KeyEscape)
		}
	}
}

// A call to the system can fail on any platform, and macOS reads these counters
// from IOKit and the routing table. An unread counter is shown as not available,
// never as a rate of zero, however many samples pass.
func TestResourcesNeverShowsZeroForCountersThatCannotBeRead(t *testing.T) {
	fake := hostIOServices()
	fake.hostSample.DiskIO, fake.hostSample.DiskIOKnown = nil, false
	fake.hostSample.NetIO, fake.hostSample.NetIOKnown = nil, false
	window := openWindow(t, fake)
	openResourcesDialog(t, window)
	toggleHostMonitoring(window)

	for range 3 {
		fake.clock = fake.clock.Add(5 * time.Second)
		poll := fake.monitorPolls[len(fake.monitorPolls)-1]
		poll.cycle(poll.ctx)
	}

	d := window.resourcing
	if !d.ioGrid.Visible() {
		t.Fatal("the grid is hidden although the platform reads the counters")
	}
	for name, got := range map[string]string{
		"disk read": d.diskRead.Text, "disk write": d.diskWrite.Text, "network RX": d.netRX.Text, "network TX": d.netTX.Text,
	} {
		if got != notAvailable {
			t.Errorf("%s = %q, want %q", name, got, notAvailable)
		}
	}
}
