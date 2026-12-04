package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func openMonitoringTab(window *Window) {
	test.Tap(&window.details.tabs.button(tabMonitoring).Button)
}

func openResourcesDialog(t *testing.T, window *Window) {
	t.Helper()
	test.Tap(window.bar.resources)
	if window.resourcing == nil {
		t.Fatal("Resources dialog did not open")
	}
}

func monitoringServices() *fakeServices {
	fake := &fakeServices{
		env:     readyEnvironment(),
		logFile: "/home/user/.local/state/lima-desktop/lima-desktop.log",
		clock:   time.Date(2026, 12, 3, 14, 0, 0, 0, time.Local),
		host:    inventory.HostResources{CPUs: 8, MemoryGiB: 16, FreeDiskGiB: 100},
		hostSample: inventory.HostSample{
			LogicalCPUs:      8,
			CPUTotal:         1000,
			CPUIdle:          800,
			CPUKnown:         true,
			MemTotal:         16 << 30,
			MemAvailable:     10 << 30,
			MemoryKnown:      true,
			StorageTotal:     200 << 30,
			StorageUsed:      80 << 30,
			StorageAvailable: 110 << 30,
			StorageKnown:     true,
		},
		instances: []lima.Instance{
			sampleInstance("api", lima.StateRunning),
			sampleInstance("db", lima.StateStopped),
			sampleInstance("web", lima.StateRunning),
			func() lima.Instance {
				w := sampleInstance("win", lima.StateRunning)
				w.OS = "Windows"
				return w
			}(),
		},
		guestMetrics: map[string]lima.GuestMetricsSample{
			"web": {
				CPU:              lima.GuestCPUTicks{Total: 1000, Idle: 800},
				CPUKnown:         true,
				VCPUs:            2,
				VCPUsKnown:       true,
				Load:             lima.GuestLoadAverage{One: 0.42, Five: 0.35, Fifteen: 0.28},
				LoadKnown:        true,
				Memory:           lima.GuestMemorySample{Total: 4 << 30, Available: 3 << 30, SwapTotal: 1 << 30, SwapFree: 768 << 20, SwapKnown: true},
				MemoryKnown:      true,
				RootStorage:      lima.GuestStorageSample{Total: 20 << 30, Used: 5 << 30, Available: 14 << 30},
				RootStorageKnown: true,
				Kernel:           "6.12.12-amd64",
				KernelKnown:      true,
				UptimeSeconds:    7265,
				UptimeKnown:      true,
			},
			"api": {
				CPU:           lima.GuestCPUTicks{Total: 500, Idle: 400},
				CPUKnown:      true,
				VCPUs:         4,
				VCPUsKnown:    true,
				Memory:        lima.GuestMemorySample{Total: 8 << 30, Available: 6 << 30, SwapKnown: true},
				MemoryKnown:   true,
				Kernel:        "6.12.15-0-virt",
				KernelKnown:   true,
				UptimeSeconds: 120,
				UptimeKnown:   true,
			},
		},
		allocatedSizes: map[string]uint64{
			"/home/user/.lima/web": 1536 << 20,
			"/home/user/.lima/api": 512 << 20,
			"/home/user/.lima/db":  2 << 30,
			"/home/user/.lima/win": 8 << 30,
		},
	}
	return fake
}

func TestMonitoringDisabledByDefaultZeroCollections(t *testing.T) {
	fake := monitoringServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)

	if fake.hostMetricsCalls != 0 || len(fake.guestMetricsQueries) != 0 || len(fake.monitorPolls) != 0 {
		t.Fatalf("collections ran while disabled: host=%d guest=%v polls=%d",
			fake.hostMetricsCalls, fake.guestMetricsQueries, len(fake.monitorPolls))
	}
	assertShows(t, window, "Monitoring", enableInstanceMonitoringLabel, instanceMonitoringDisabledNote)
	if window.details.monitoring.toggle.Check.Checked {
		t.Error("instance monitoring toggle should be unchecked by default")
	}

	// Resources dialog starts with host monitoring disabled while showing allocated summary.
	openResourcesDialog(t, window)
	assertShows(t, window, resourcesDialogTitle, enableHostMonitoringLabel, hostMonitoringDisabledNote,
		"Instances summary", "4 total · 3 running · 1 stopped", "12 / 8 host CPUs · exceeds host",
		"24 GiB / 16 GiB host · exceeds host", allocationSummaryNote)
	if window.resourcing.toggle.Check.Checked {
		t.Error("host monitoring toggle should be unchecked by default")
	}
	pressKey(window, fyne.KeyEscape)

	// Settings keeps Troubleshoot selected at index 0 and exposes Monitoring section.
	test.Tap(window.bar.settings)
	assertShows(t, window, "Troubleshoot", "Monitoring", "Open logs folder")
	var sections *keyList
	walk(window.window.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if l, ok := o.(*keyList); ok {
			sections = l
		}
	})
	if sections == nil {
		t.Fatal("Settings sections list not found")
	}
	sections.Select(1)
	assertShows(t, window, "Host monitoring", "Instance monitoring")
	if window.settingsHostCheck.Check.Checked || window.settingsInstanceCheck.Check.Checked {
		t.Error("Settings monitoring checkboxes should start unchecked")
	}
}

func TestMonitoringSettingsSyncAndPersistence(t *testing.T) {
	fake := monitoringServices()
	app := test.NewTempApp(t)
	w1 := newWindow(app, fake.services(), fake.dispatcher())
	w1.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	w1.Start()
	selectInstance(t, w1, "web")
	openMonitoringTab(w1)

	// Enable instance monitoring via quick toggle on the tab.
	test.Tap(w1.details.monitoring.toggle.Check)
	if !w1.monitor.InstanceSnapshot().Enabled {
		t.Fatal("instance monitoring did not enable")
	}
	// Enable host monitoring via Settings -> Monitoring.
	test.Tap(w1.bar.settings)
	var sections *keyList
	walk(w1.window.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if l, ok := o.(*keyList); ok {
			sections = l
		}
	})
	sections.Select(1)
	if !w1.settingsInstanceCheck.Check.Checked {
		t.Error("Settings Instance monitoring checkbox did not sync with tab toggle")
	}
	test.Tap(w1.settingsHostCheck.Check)
	pressKey(w1, fyne.KeyEscape)

	// Quick toggle in Resources dialog reflects enabled state.
	openResourcesDialog(t, w1)
	if !w1.resourcing.toggle.Check.Checked {
		t.Error("Resources quick toggle did not sync with Settings")
	}
	pressKey(w1, fyne.KeyEscape)
	w1.Close()

	// Reopening the window with the same preferences preserves both toggles.
	w2 := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(w2.Close)
	w2.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	w2.Start()
	if !w2.monitor.HostSnapshot().Enabled || !w2.monitor.InstanceSnapshot().Enabled {
		t.Fatalf("persisted monitoring state = host:%t instance:%t, want both true",
			w2.monitor.HostSnapshot().Enabled, w2.monitor.InstanceSnapshot().Enabled)
	}

	// Disabling cancels the active periodic loop context.
	activeHostCtx := fake.monitorPolls[len(fake.monitorPolls)-1].ctx
	w2.setHostMonitoring(false)
	if activeHostCtx.Err() == nil {
		t.Error("host monitor loop context was not cancelled when disabled")
	}
}

func TestSelectedInstanceGuestMonitoringFlowAndEdgeCases(t *testing.T) {
	fake := monitoringServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)

	// Enable monitoring -> 1st sample has CPU Not available and all instant metrics populated.
	test.Tap(window.details.monitoring.toggle.Check)
	if !slices.Equal(fake.guestMetricsQueries, []string{"web"}) {
		t.Fatalf("queried instances = %v, want only selected [web]", fake.guestMetricsQueries)
	}
	assertShows(t, window,
		"2 vCPUs",
		"1 GiB / 4 GiB", "3 GiB available",
		"5 GiB / 20 GiB", "14 GiB available",
		"2h 1m",
	)

	// 2nd sample 5s later calculates normalized CPU % (50% = (1000-500)/1000? Let's set 1000 delta, 750 idle delta -> 25%).
	fake.clock = fake.clock.Add(5 * time.Second)
	webSample := fake.guestMetrics["web"]
	webSample.CPU = lima.GuestCPUTicks{Total: 2000, Idle: 1550}
	webSample.UptimeSeconds = 7270
	fake.guestMetrics["web"] = webSample
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	assertShows(t, window, "25.0%", "2 vCPUs")

	// Error after success enters Stale while preserving prior metric values.
	fake.clock = fake.clock.Add(5 * time.Second)
	fake.guestMetricsErr = errors.New("ssh timeout")
	poll.cycle(poll.ctx)
	assertShows(t, window, "Stale", "Could not read guest metrics: ssh timeout.", "25.0%")
	fake.guestMetricsErr = nil

	// Stopped instance shows Not running, never queries guest, keeps Host disk used.
	selectInstance(t, window, "db")
	if slices.Contains(fake.guestMetricsQueries, "db") {
		t.Fatal("stopped instance db was queried for guest metrics")
	}
	assertShows(t, window, monitoringNotRunningLabel, instanceMonitoringNotRunning)

	// Non-Linux guest shows Linux guests only, never queries guest, keeps Host disk used.
	selectInstance(t, window, "win")
	if slices.Contains(fake.guestMetricsQueries, "win") {
		t.Fatal("non-Linux instance win was queried for guest metrics")
	}
	assertShows(t, window, monitoringUnsupportedOSLabel, instanceMonitoringLinuxOnly)

	// Another running Linux instance shows its own guest usage.
	selectInstance(t, window, "api")
	assertShows(t, window, "2 GiB / 8 GiB", "6 GiB available", "4 vCPUs")
}

func TestMonitoringDiscardsStaleSampleOnRapidSelectionSwitch(t *testing.T) {
	fake := monitoringServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)

	// Hold background collection so the sample for "web" completes after switching to "api".
	var held []func()
	fake.held = &held
	test.Tap(window.details.monitoring.toggle.Check)
	if len(held) == 0 {
		t.Fatal("expected pending collection for web")
	}
	staleWebWork := held[0]
	held = held[1:]

	// Switch rapidly to "api" and complete api's work first, then run stale web work.
	selectInstance(t, window, "api")
	for _, work := range held {
		work()
	}
	held = nil
	fake.held = nil

	staleWebWork()
	assertShows(t, window, "2 GiB / 8 GiB")
	assertHides(t, window, "1 GiB / 4 GiB")
}

func TestHostResourcesDialogZeroInstancesSetupAndLifecycle(t *testing.T) {
	// Zero instances: Resources still works and reports host metrics when enabled.
	fake := monitoringServices()
	fake.instances = nil
	window := openWindow(t, fake)
	openResourcesDialog(t, window)
	assertShows(t, window, "0 total · 0 running · 0 stopped")

	test.Tap(window.resourcing.toggle.Check)
	assertShows(t, window, "8 logical CPUs", "6 GiB / 16 GiB", "10 GiB available",
		"80 GiB / 200 GiB", "110 GiB available")
	// 1st sample: Host CPU is Not available.
	if window.resourcing.hostCPU.Text != notAvailable {
		t.Errorf("1st host CPU = %q, want %q", window.resourcing.hostCPU.Text, notAvailable)
	}
	// 2nd sample 5s later: Host CPU updates to 25.0%.
	fake.clock = fake.clock.Add(5 * time.Second)
	fake.hostSample.CPUTotal = 2000
	fake.hostSample.CPUIdle = 1550
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	if window.resourcing.hostCPU.Text != "25.0%" {
		t.Errorf("2nd host CPU = %q, want 25.0%%", window.resourcing.hostCPU.Text)
	}

	// Duplicate open is ignored; Escape returns focus to Resources button.
	window.openResources()
	if got := len(window.window.Canvas().Overlays().List()); got != 1 {
		t.Errorf("overlay count = %d, want 1", got)
	}
	pressKey(window, fyne.KeyEscape)
	if dialogIsOpen(window) {
		t.Fatal("Resources dialog stayed open after Escape")
	}
	if window.window.Canvas().Focused() != window.bar.resources {
		t.Errorf("focus = %v, want Resources button", window.window.Canvas().Focused())
	}

	// Setup view (Lima unavailable): Resources still opens, Instances summary shows Not available.
	setupFake := monitoringServices()
	setupFake.env = environment.Environment{HostOS: "linux", HostArch: "x86_64", Readiness: environment.LimaMissing}
	setupWindow := openWindow(t, setupFake)
	openResourcesDialog(t, setupWindow)
	assertShows(t, setupWindow, "Instances summary", notAvailable)
	assertHides(t, setupWindow, "0 total")
}

func TestMonitoringScreensFitWindowSizesAndThemes(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight),
			fyne.NewSize(windowWidth, windowHeight),
		} {
			assertMonitoringScreensFit(t, choice, size)
		}
	}
}

func assertMonitoringScreensFit(t *testing.T, choice themeChoice, size fyne.Size) {
	t.Helper()
	fake := monitoringServices()
	window := openWindow(t, fake)
	fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
	window.window.Resize(size)
	selectInstance(t, window, "web")
	window.details.relayout()
	before := window.details.others.MinSize().Height

	openMonitoringTab(window)
	test.Tap(window.details.monitoring.toggle.Check)
	assertDetailsFit(t, window, string(choice)+" monitoring tab")
	if after := window.details.others.MinSize().Height; after != before {
		t.Errorf("%s %v: tab frame height changed from %v to %v", choice, size, before, after)
	}

	openResourcesDialog(t, window)
	test.Tap(window.resourcing.toggle.Check)
	assertCloseFits(t, window, choice, size, "Resources")
	pressKey(window, fyne.KeyEscape)

	test.Tap(window.bar.settings)
	selectSettingsSection(t, window, 1)
	assertCloseFits(t, window, choice, size, "Settings")
	if size.Width == minimumWidth && size.Height == minimumHeight {
		assertDialogFits(t, window)
	}
	pressKey(window, fyne.KeyEscape)
}

func assertCloseFits(t *testing.T, window *Window, choice themeChoice, size fyne.Size, name string) {
	t.Helper()
	driver := fyne.CurrentApp().Driver()
	closeBtn := findButton(t, window, "Close")
	end := driver.AbsolutePositionForObject(closeBtn).Add(closeBtn.Size())
	if end.X > size.Width || end.Y > size.Height {
		t.Errorf("%s %v: %s Close ends at %v", choice, size, name, end)
	}
}

func selectSettingsSection(t *testing.T, window *Window, index int) {
	t.Helper()
	var sections *keyList
	walk(window.window.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if l, ok := o.(*keyList); ok {
			sections = l
		}
	})
	if sections == nil {
		t.Fatal("Settings sections list not found")
	}
	sections.Select(index)
}

func TestRestartResetsGuestCPUBaseline(t *testing.T) {
	fake := monitoringServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	test.Tap(window.details.monitoring.toggle.Check)

	fake.clock = fake.clock.Add(5 * time.Second)
	webSample := fake.guestMetrics["web"]
	webSample.CPU = lima.GuestCPUTicks{Total: 2000, Idle: 1550}
	fake.guestMetrics["web"] = webSample
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	assertShows(t, window, "25.0%", "2 vCPUs")

	// Restart clears CPU baseline -> next sample shows Not available until another baseline settles.
	test.Tap(window.actions.button(lima.ActionRestart))
	pressKey(window, fyne.KeyReturn)
	if !strings.Contains(window.details.monitoring.cpu.Text, notAvailable) {
		t.Errorf("post-restart CPU = %q, want Not available", window.details.monitoring.cpu.Text)
	}
}

func TestResourcesDialogCheckboxAndNoOverlappingRows(t *testing.T) {
	fake := hostConsumptionServices()
	// Realistic long IEC strings like 104.2 GiB / 233.9 GiB (46.7%) · 119.0 GiB avail.
	fake.hostSample.MemTotal = 32 << 30
	fake.hostSample.MemAvailable = 24<<30 + 200<<20
	fake.hostSample.StorageTotal = 234 << 30
	fake.hostSample.StorageUsed = 104<<30 + 200<<20
	fake.hostSample.StorageAvailable = 119 << 30

	window := openWindow(t, fake)
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))
	openResourcesDialog(t, window)

	// The checkbox placed in the canvas tree must be the native *widget.Check itself.
	var foundNativeCheck bool
	walk(window.window.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if o == window.resourcing.toggle.Check {
			foundNativeCheck = true
		}
	})
	if !foundNativeCheck {
		t.Fatal("native *widget.Check was not placed directly in the Resources dialog tree")
	}

	test.Tap(window.resourcing.toggle.Check)
	if !window.resourcing.toggle.Check.Checked {
		t.Fatal("Enable host monitoring checkbox did not stay checked after tap")
	}

	driver := fyne.CurrentApp().Driver()
	// Trigger hit-box must not overlap its selectable value label (so clicks open the chart).
	assertNoOverlap(t, "Host CPU trigger", window.resourcing.cpuTrigger, window.resourcing.hostCPU)
	assertNoOverlap(t, "Host memory trigger", window.resourcing.memoryTrigger, window.resourcing.memoryRow.value)
	// Host section must end before Instances summary starts.
	hostBottom := driver.AbsolutePositionForObject(window.resourcing.hostGrid).Y +
		window.resourcing.hostGrid.Size().Height
	summaryTop := driver.AbsolutePositionForObject(window.resourcing.summaryGrid).Y
	if summaryTop < hostBottom {
		t.Errorf("hostGrid bottom (%v) overlaps summaryGrid top (%v)", hostBottom, summaryTop)
	}
	pressKey(window, fyne.KeyEscape)

	// Same hit-box and native checkbox checks on the Monitoring tab.
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	var foundTabCheck bool
	walkWindow(window, func(o fyne.CanvasObject) {
		if o == window.details.monitoring.toggle.Check {
			foundTabCheck = true
		}
	})
	if !foundTabCheck {
		t.Fatal("native *widget.Check was not placed directly in the Monitoring tab")
	}
	test.Tap(window.details.monitoring.toggle.Check)
	if !window.details.monitoring.toggle.Check.Checked {
		t.Fatal("Enable instance monitoring checkbox did not stay checked after tap")
	}
	view := window.details.monitoring
	assertNoOverlap(t, "Guest CPU trigger", view.cpuTrigger, view.cpu)
	assertNoOverlap(t, "Guest memory trigger", view.memoryTrigger, view.memory)
	assertNoOverlap(t, "Disk read trigger", view.diskTrigger, view.diskRead)
	assertNoOverlap(t, "Network RX trigger", view.netTrigger, view.netRX)
}

// assertNoOverlap fails when the absolute bounds of a and b intersect.
func assertNoOverlap(t *testing.T, name string, a, b fyne.CanvasObject) {
	t.Helper()
	driver := fyne.CurrentApp().Driver()
	ap, bp := driver.AbsolutePositionForObject(a), driver.AbsolutePositionForObject(b)
	as, bs := a.Size(), b.Size()
	if ap.X < bp.X+bs.Width && bp.X < ap.X+as.Width && ap.Y < bp.Y+bs.Height && bp.Y < ap.Y+as.Height {
		t.Errorf("%s at %v %v overlaps its value at %v %v", name, ap, as, bp, bs)
	}
}
