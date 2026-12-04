package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// openMonitoringTab opens the Instance monitoring dialog of the selected
// instance from the actions, closing a previous one first.
func openMonitoringTab(window *Window) {
	closeInstanceMonitoring(window)
	test.Tap(window.actions.monitor)
}

func closeInstanceMonitoring(window *Window) {
	if window.monitoring != nil {
		pressKey(window, fyne.KeyEscape)
	}
}

func openResourcesDialog(t *testing.T, window *Window) {
	t.Helper()
	closeInstanceMonitoring(window)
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
	// The screens have no checkbox: a note at the end leads to Settings.
	assertShows(t, window, instanceMonitoringDialogTitle, instanceMonitoringDisabledNote, openSettingsLabel, "CPU")
	assertHides(t, window, "Enable instance monitoring")
	if !window.monitoring.disabled.Visible() {
		t.Error("disabled note hidden while instance monitoring is disabled")
	}
	test.Tap(findButton(t, window, openSettingsLabel))
	if window.monitoring != nil {
		t.Error("Instance monitoring stayed open after Open Settings")
	}
	assertShows(t, window, settingsDialogTitle, "Host monitoring", "Instance monitoring", "Collection interval (seconds)")
	pressKey(window, fyne.KeyEscape)

	// Resources dialog starts with host monitoring disabled and shows only the host card.
	openResourcesDialog(t, window)
	assertShows(t, window, resourcesDialogTitle, hostMonitoringDisabledNote, openSettingsLabel, "Host overview")
	assertHides(t, window, "Instances summary", "Enable host monitoring")
	test.Tap(findButton(t, window, openSettingsLabel))
	if window.resourcing != nil {
		t.Error("Resources stayed open after Open Settings")
	}
	assertShows(t, window, settingsDialogTitle, "Host monitoring")
	pressKey(window, fyne.KeyEscape)

	// Settings keeps Troubleshoot selected at index 0 and exposes Monitoring section.
	closeInstanceMonitoring(window)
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

	// Enable instance monitoring.
	toggleInstanceMonitoring(w1)
	if !w1.monitor.InstanceSnapshot().Enabled {
		t.Fatal("instance monitoring did not enable")
	}
	// Enable host monitoring via Settings -> Monitoring.
	closeInstanceMonitoring(w1)
	test.Tap(w1.bar.settings)
	var sections *keyList
	walk(w1.window.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if l, ok := o.(*keyList); ok {
			sections = l
		}
	})
	sections.Select(1)
	if !w1.settingsInstanceCheck.Check.Checked {
		t.Error("Settings Instance monitoring checkbox did not sync")
	}
	test.Tap(w1.settingsHostCheck.Check)
	pressKey(w1, fyne.KeyEscape)

	// Resources reflects the enabled state: no disabled note.
	openResourcesDialog(t, w1)
	if w1.resourcing.disabled.Visible() {
		t.Error("Resources still shows the disabled note after enabling in Settings")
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

func TestMonitoringButtonsHighlightWhenEnabled(t *testing.T) {
	fake := monitoringServices()
	app := test.NewTempApp(t)
	w1 := newWindow(app, fake.services(), fake.dispatcher())
	w1.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	w1.Start()
	selectInstance(t, w1, "web")

	assertImportance := func(w *Window, wantHost, wantInstance widget.Importance, phase string) {
		t.Helper()
		if w.bar.resources.Importance != wantHost {
			t.Errorf("%s: host button importance = %v, want %v", phase, w.bar.resources.Importance, wantHost)
		}
		if w.actions.monitor.Importance != wantInstance {
			t.Errorf("%s: instance button importance = %v, want %v", phase, w.actions.monitor.Importance, wantInstance)
		}
	}

	assertImportance(w1, widget.LowImportance, widget.LowImportance, "initial")

	w1.setHostMonitoring(true)
	assertImportance(w1, widget.HighImportance, widget.LowImportance, "host on")

	w1.setInstanceMonitoring(true)
	assertImportance(w1, widget.HighImportance, widget.HighImportance, "both on")
	w1.Close()

	// Reopening restores the highlighted state from persisted preferences.
	w2 := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(w2.Close)
	w2.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	w2.Start()
	assertImportance(w2, widget.HighImportance, widget.HighImportance, "reopened")

	w2.setHostMonitoring(false)
	w2.setInstanceMonitoring(false)
	assertImportance(w2, widget.LowImportance, widget.LowImportance, "both off")
}

func TestSelectedInstanceGuestMonitoringFlowAndEdgeCases(t *testing.T) {
	fake := monitoringServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)

	// Enable monitoring -> 1st sample has CPU Not available and all instant metrics populated.
	toggleInstanceMonitoring(window)
	if !slices.Equal(fake.guestMetricsQueries, []string{"web"}) {
		t.Fatalf("queried instances = %v, want only selected [web]", fake.guestMetricsQueries)
	}
	assertShows(t, window, instanceMonitoringDialogTitle, "web", "Linux · QEMU · 4 vCPUs", "Running",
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
	assertShows(t, window, "Could not read guest metrics: ssh timeout.", "25.0%")
	fake.guestMetricsErr = nil

	// Stopped instance shows its state and why there are no guest metrics, and is never queried.
	closeInstanceMonitoring(window)
	selectInstance(t, window, "db")
	openMonitoringTab(window)
	if slices.Contains(fake.guestMetricsQueries, "db") {
		t.Fatal("stopped instance db was queried for guest metrics")
	}
	assertShows(t, window, "db", "Stopped", instanceMonitoringNotRunning)

	// Non-Linux guest is never queried.
	closeInstanceMonitoring(window)
	selectInstance(t, window, "win")
	openMonitoringTab(window)
	if slices.Contains(fake.guestMetricsQueries, "win") {
		t.Fatal("non-Linux instance win was queried for guest metrics")
	}
	assertShows(t, window, "Windows · QEMU · 4 vCPUs", instanceMonitoringLinuxOnly)

	// Another running Linux instance shows its own guest usage.
	closeInstanceMonitoring(window)
	selectInstance(t, window, "api")
	openMonitoringTab(window)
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
	toggleInstanceMonitoring(window)
	if len(held) == 0 {
		t.Fatal("expected pending collection for web")
	}
	staleWebWork := held[0]
	held = held[1:]

	// Switch rapidly to "api" and complete api's work first, then run stale web work.
	closeInstanceMonitoring(window)
	selectInstance(t, window, "api")
	openMonitoringTab(window)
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
	assertShows(t, window, "Host overview")

	toggleHostMonitoring(window)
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

	// Setup view (Lima unavailable): Resources still opens with the host card.
	setupFake := monitoringServices()
	setupFake.env = environment.Environment{HostOS: "linux", HostArch: "x86_64", Readiness: environment.LimaMissing}
	setupWindow := openWindow(t, setupFake)
	openResourcesDialog(t, setupWindow)
	assertShows(t, setupWindow, "Host overview", hostMonitoringDisabledNote)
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
	toggleInstanceMonitoring(window)
	assertDetailsFit(t, window, string(choice)+" monitoring tab")
	if after := window.details.others.MinSize().Height; after != before {
		t.Errorf("%s %v: tab frame height changed from %v to %v", choice, size, before, after)
	}

	openResourcesDialog(t, window)
	toggleHostMonitoring(window)
	assertCloseFits(t, window, choice, size, "Resources")
	pressKey(window, fyne.KeyEscape)

	closeInstanceMonitoring(window)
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
	toggleInstanceMonitoring(window)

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
	if !strings.Contains(window.monitoring.cpu.Text, notAvailable) {
		t.Errorf("post-restart CPU = %q, want Not available", window.monitoring.cpu.Text)
	}
}

func TestMonitoringScreensEnableAndNoOverlappingRows(t *testing.T) {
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

	toggleHostMonitoring(window)
	if window.resourcing.disabled.Visible() {
		t.Fatal("disabled note still shown after enabling host monitoring")
	}

	// Values must not overlap their usage bars, even with long texts.
	assertNoOverlap(t, "Host CPU value", window.resourcing.cpuRow.bar, window.resourcing.hostCPU)
	assertNoOverlap(t, "Host memory value", window.resourcing.memoryRow.bar, window.resourcing.memoryRow.value)
	assertNoOverlap(t, "Host storage value", window.resourcing.storageRow.bar, window.resourcing.storageRow.detail)
	pressKey(window, fyne.KeyEscape)

	// Same hit-box and native checkbox checks on the Monitoring tab.
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	toggleInstanceMonitoring(window)
	if window.monitoring.disabled.Visible() {
		t.Fatal("disabled note still shown after enabling instance monitoring")
	}
	view := window.monitoring
	assertNoOverlap(t, "Guest CPU value", view.cpuRow.bar, view.cpu)
	assertNoOverlap(t, "Guest memory value", view.memoryRow.bar, view.memory)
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

// toggleHostMonitoring and toggleInstanceMonitoring flip the global settings,
// as the checkboxes of Settings → Monitoring do.
func toggleHostMonitoring(window *Window) {
	window.setHostMonitoring(!window.monitor.HostSnapshot().Enabled)
}

func toggleInstanceMonitoring(window *Window) {
	window.setInstanceMonitoring(!window.monitor.InstanceSnapshot().Enabled)
}
