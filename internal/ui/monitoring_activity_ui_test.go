package ui

import (
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

func activityServices() *fakeServices {
	fake := monitoringServices()
	web := fake.guestMetrics["web"]
	web.PerCPU = []lima.GuestCPUTicks{{Total: 500, Idle: 400}, {Total: 500, Idle: 400}}
	web.PerCPUKnown = true
	web.DiskIO = map[string]lima.GuestDiskCounters{"vda": {ReadBytes: 1000, WriteBytes: 2000}}
	web.DiskIOKnown = true
	web.NetIO = map[string]lima.GuestNetCounters{"eth0": {RXBytes: 10 << 20, TXBytes: 5 << 20}}
	web.NetIOKnown = true
	fake.guestMetrics["web"] = web
	return fake
}

func advanceWebActivitySample(fake *fakeServices, secs uint64) {
	fake.clock = fake.clock.Add(time.Duration(secs) * time.Second) //nolint:gosec // test helper passes small positive durations
	web := fake.guestMetrics["web"]
	web.CPU = lima.GuestCPUTicks{Total: web.CPU.Total + 1000, Idle: web.CPU.Idle + 750}
	web.PerCPU = []lima.GuestCPUTicks{
		{Total: web.PerCPU[0].Total + 500, Idle: web.PerCPU[0].Idle + 400},
		{Total: web.PerCPU[1].Total + 500, Idle: web.PerCPU[1].Idle + 350},
	}
	web.DiskIO = map[string]lima.GuestDiskCounters{
		"vda": {
			ReadBytes:  web.DiskIO["vda"].ReadBytes + secs*(2<<20),
			WriteBytes: web.DiskIO["vda"].WriteBytes + secs*(1<<20),
		},
	}
	web.NetIO = map[string]lima.GuestNetCounters{
		"eth0": {
			RXBytes: web.NetIO["eth0"].RXBytes + secs*1_000_000,
			TXBytes: web.NetIO["eth0"].TXBytes + secs*500_000,
		},
	}
	web.UptimeSeconds += float64(secs)
	fake.guestMetrics["web"] = web
}

func TestMonitoringTabShowsStorageAndNetworkRates(t *testing.T) {
	fake := activityServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)

	// 1st sample: rates are Not available until a second sample gives a delta.
	test.Tap(window.details.monitoring.toggle.Check)
	view := window.details.monitoring
	for name, label := range map[string]*widget.Label{
		"disk read": view.diskRead, "disk write": view.diskWrite, "network RX": view.netRX, "network TX": view.netTX,
	} {
		if label.Text != notAvailable {
			t.Fatalf("1st sample %s = %q, want Not available", name, label.Text)
		}
	}

	// 2nd sample 5s later: rates appear in IEC bytes/s and decimal SI bits/s.
	advanceWebActivitySample(fake, 5)
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	if view.diskRead.Text != "2 MiB/s" || view.diskWrite.Text != "1 MiB/s" {
		t.Errorf("disk rates = %q / %q, want 2 MiB/s / 1 MiB/s", view.diskRead.Text, view.diskWrite.Text)
	}
	if view.netRX.Text != "8 Mbps" || view.netTX.Text != "4 Mbps" {
		t.Errorf("network rates = %q / %q, want 8 Mbps / 4 Mbps", view.netRX.Text, view.netTX.Text)
	}
}

func TestClickToChartGuestMetricsAndPerVCPU(t *testing.T) {
	fake := activityServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	test.Tap(window.details.monitoring.toggle.Check)

	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	advanceWebActivitySample(fake, 5)
	poll.cycle(poll.ctx)
	advanceWebActivitySample(fake, 5)
	poll.cycle(poll.ctx)

	// Open Guest CPU chart via click and confirm per-vCPU + live update + Esc focus return.
	test.Tap(window.details.monitoring.cpuTrigger)
	if window.charting == nil {
		t.Fatal("chart dialog did not open from Guest CPU trigger")
	}
	assertShows(t, window, "web — Guest CPU", "Per-vCPU utilization", "vCPU 0: 20.0%", "vCPU 1: 30.0%")
	// Live update while chart is open.
	advanceWebActivitySample(fake, 5)
	poll.cycle(poll.ctx)
	assertShows(t, window, "Current: 25.0%")

	pressKey(window, fyne.KeyEscape)
	if window.charting != nil {
		t.Fatal("chart dialog stayed open after Escape")
	}
	if window.window.Canvas().Focused() != window.details.monitoring.cpuTrigger {
		t.Errorf("focus = %v, want cpuTrigger", window.window.Canvas().Focused())
	}

	// Open Storage I/O and Network I/O via keyboard Return.
	window.details.monitoring.diskTrigger.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	assertShows(t, window, "web — Storage I/O", "Solid line: Read", "Dashed line: Write")
	test.Tap(findButton(t, window, "Close"))

	window.details.monitoring.netTrigger.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	assertShows(t, window, "web — Network I/O", "Solid line: RX", "Dashed line: TX")
	pressKey(window, fyne.KeyEscape)
}

func TestClickToChartHostOverResourcesAndStoppedRetainedHistory(t *testing.T) {
	fake := activityServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	test.Tap(window.details.monitoring.toggle.Check)
	instPoll := fake.monitorPolls[len(fake.monitorPolls)-1]
	advanceWebActivitySample(fake, 5)
	instPoll.cycle(instPoll.ctx)
	advanceWebActivitySample(fake, 5)
	instPoll.cycle(instPoll.ctx)

	// Stop instance -> current usage shows Not running, but chart shows retained history.
	fake.instances[2].State = lima.StateStopped
	fake.poll(t.Context())
	assertShows(t, window, monitoringNotRunningLabel)
	test.Tap(window.details.monitoring.cpuTrigger)
	assertShows(t, window, "Instance is not running — showing retained history before stop.")
	pressKey(window, fyne.KeyEscape)

	// Delete instance while chart is open -> chart closes safely.
	test.Tap(window.details.monitoring.cpuTrigger)
	if window.charting == nil {
		t.Fatal("expected chart open before delete")
	}
	fake.instances = slices.DeleteFunc(fake.instances, func(i lima.Instance) bool { return i.Name == "web" })
	fake.poll(t.Context())
	if window.charting != nil {
		t.Fatal("chart did not close after instance deletion")
	}

	// Open Host CPU chart on top of Resources modal; Esc closes chart only and returns focus.
	openResourcesDialog(t, window)
	test.Tap(window.resourcing.toggle.Check)
	hostPoll := fake.monitorPolls[len(fake.monitorPolls)-1]
	fake.clock = fake.clock.Add(5 * time.Second)
	fake.hostSample.CPUTotal = 2000
	fake.hostSample.CPUIdle = 1550
	hostPoll.cycle(hostPoll.ctx)
	fake.clock = fake.clock.Add(5 * time.Second)
	fake.hostSample.CPUTotal = 3000
	fake.hostSample.CPUIdle = 2300
	hostPoll.cycle(hostPoll.ctx)

	test.Tap(window.resourcing.cpuTrigger)
	if window.charting == nil {
		t.Fatal("Host CPU chart did not open over Resources")
	}
	assertShows(t, window, "Host — Host CPU", "Current:")
	pressKey(window, fyne.KeyEscape)
	if window.charting != nil || window.resourcing == nil {
		t.Fatalf("after Escape: charting=%v resourcing=%v", window.charting, window.resourcing)
	}
	if window.window.Canvas().Focused() != window.resourcing.cpuTrigger {
		t.Errorf("focus = %v, want resourcing.cpuTrigger", window.window.Canvas().Focused())
	}
	pressKey(window, fyne.KeyEscape)
	if window.resourcing != nil {
		t.Fatal("second Escape should close Resources")
	}
}

func TestSettingsMonitoringTimingValidationApplyAndPersistence(t *testing.T) {
	fake := activityServices()
	app := test.NewTempApp(t)
	w1 := newWindow(app, fake.services(), fake.dispatcher())
	w1.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	w1.Start()
	selectInstance(t, w1, "web")
	test.Tap(w1.details.monitoring.toggle.Check)

	// Open Settings -> Monitoring section.
	test.Tap(w1.bar.settings)
	selectSettingsSection(t, w1, 1)
	if w1.settingsIntervalEntry.Text != "5" || w1.settingsRetentionEntry.Text != "15" {
		t.Fatalf("default timing entries = (%q, %q), want (5, 15)",
			w1.settingsIntervalEntry.Text, w1.settingsRetentionEntry.Text)
	}

	// Invalid entry is rejected inline without changing active timing.
	w1.settingsIntervalEntry.SetText("1")
	test.Tap(findButton(t, w1, "Apply"))
	assertShows(t, w1, "between 2 and 60 seconds")
	if gotInt, _ := w1.monitor.Timing(); gotInt != 5*time.Second {
		t.Errorf("invalid apply changed interval to %v", gotInt)
	}

	// Valid entry applies immediately, restarts active collectors with new interval, and persists.
	pollsBefore := len(fake.monitorPolls)
	w1.settingsIntervalEntry.SetText("2")
	w1.settingsRetentionEntry.SetText("10")
	test.Tap(findButton(t, w1, "Apply"))
	assertShows(t, w1, "Saved")
	if gotInt, gotRet := w1.monitor.Timing(); gotInt != 2*time.Second || gotRet != 10*time.Minute {
		t.Errorf("applied timing = (%v, %v), want (2s, 10m)", gotInt, gotRet)
	}
	if len(fake.monitorPolls) != pollsBefore+1 || fake.monitorPolls[len(fake.monitorPolls)-1].interval != 2*time.Second {
		t.Errorf("collector did not restart cleanly with 2s interval: %+v", fake.monitorPolls)
	}
	if fake.monitorPolls[pollsBefore-1].ctx.Err() == nil {
		t.Error("previous collector context was not cancelled on interval change")
	}
	w1.Close()

	// Reopening preserves interval and retention.
	w2 := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(w2.Close)
	w2.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	w2.Start()
	if gotInt, gotRet := w2.monitor.Timing(); gotInt != 2*time.Second || gotRet != 10*time.Minute {
		t.Errorf("persisted timing = (%v, %v), want (2s, 10m)", gotInt, gotRet)
	}
}

func TestActivityAndChartsFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight),
			fyne.NewSize(windowWidth, windowHeight),
		} {
			assertChartAndSettingsFit(t, choice, size)
		}
	}
}

func assertChartAndSettingsFit(t *testing.T, choice themeChoice, size fyne.Size) {
	t.Helper()
	fake := activityServices()
	window := openWindow(t, fake)
	fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
	window.window.Resize(size)
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	test.Tap(window.details.monitoring.toggle.Check)
	advanceWebActivitySample(fake, 5)
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	assertDetailsFit(t, window, string(choice)+" activity monitoring")

	test.Tap(window.details.monitoring.cpuTrigger)
	assertCloseFits(t, window, choice, size, "Chart")
	pressKey(window, fyne.KeyEscape)

	test.Tap(window.bar.settings)
	selectSettingsSection(t, window, 1)
	assertCloseFits(t, window, choice, size, "Settings")
	if size.Width == minimumWidth && size.Height == minimumHeight {
		assertDialogFits(t, window)
	}
	pressKey(window, fyne.KeyEscape)
}
