package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func hostConsumptionServices() *fakeServices {
	fake := activityServices()
	fake.hostProcTicks = 1000
	fake.hostProcCPUKnown = true
	fake.hostProcLogicalCPUs = 8
	fake.hostProcesses = map[string]inventory.HostProcessSample{
		"web": {
			Supported: true, FoundAny: true, Complete: true,
			Processes:    []inventory.HostProcessTick{{PID: 100, StartTime: 1, CPUTicks: 200}},
			MemoryBytes:  1536 << 20,
			MemoryMethod: inventory.HostMemPSS,
		},
		"api": {
			Supported: true, FoundAny: true, Complete: false,
			Processes:    []inventory.HostProcessTick{{PID: 200, StartTime: 1, CPUTicks: 50}},
			MemoryBytes:  512 << 20,
			MemoryMethod: inventory.HostMemRSS,
			Limitation:   "Only part of the instance process tree could be read.",
		},
		"win": {
			Supported: true, FoundAny: true, Complete: true,
			Processes:    []inventory.HostProcessTick{{PID: 300, StartTime: 1, CPUTicks: 400}},
			MemoryBytes:  3 << 30,
			MemoryMethod: inventory.HostMemPSS,
		},
	}
	return fake
}

func stepHostProcs(fake *fakeServices, secs uint64) {
	fake.clock = fake.clock.Add(time.Duration(secs) * time.Second) //nolint:gosec // test helper uses small duration
	fake.hostProcTicks += secs * 800
	update := func(name string, delta uint64) {
		s := fake.hostProcesses[name]
		if len(s.Processes) > 0 {
			s.Processes[0].CPUTicks += delta
		}
		fake.hostProcesses[name] = s
	}
	// On 800*secs host ticks over secs, 100*secs = 12.5% of 8 CPUs = 1.0 CPUs.
	update("web", secs*100)
	update("api", secs*50)
	update("win", secs*200)
}

func TestMonitoringTabHostConsumptionLinuxAndNonLinux(t *testing.T) {
	fake := hostConsumptionServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)

	// 1st sample: Host CPU Not available, Host memory shown in IEC.
	test.Tap(window.details.monitoring.toggle.Check)
	if window.details.monitoring.hostCPU.Text != notAvailable {
		t.Fatalf("1st Host CPU = %q, want Not available", window.details.monitoring.hostCPU.Text)
	}
	assertShows(t, window, "1.5 GiB")

	// 2nd sample: Host CPU shows % of host + equivalent CPUs.
	stepHostProcs(fake, 5)
	advanceWebActivitySample(fake, 5)
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	assertShows(t, window, "12.5% of host · 1.0 CPUs", "1.5 GiB")

	// Partial/RSS limitation shown explicitly for api.
	selectInstance(t, window, "api")
	assertShows(t, window, "512 MiB (partial)", "Only part of the instance process tree could be read.")

	// Running non-Linux guest ("win"): guest internals stay unavailable, host consumption works.
	guestBefore := len(fake.guestMetricsQueries)
	selectInstance(t, window, "win")
	if len(fake.guestMetricsQueries) != guestBefore {
		t.Fatal("Windows guest should not run internal guest collection")
	}
	winPoll := fake.monitorPolls[len(fake.monitorPolls)-1]
	stepHostProcs(fake, 5)
	winPoll.cycle(winPoll.ctx)
	assertShows(t, window, "Linux guests only", "25.0% of host · 2.0 CPUs", "3 GiB")

	// Stopped instance clears Host CPU and Host memory back to Not available.
	selectInstance(t, window, "db")
	if window.details.monitoring.hostCPU.Text != notAvailable || window.details.monitoring.hostMemory.Text != notAvailable {
		t.Fatalf("stopped host consumption = cpu:%q mem:%q",
			window.details.monitoring.hostCPU.Text, window.details.monitoring.hostMemory.Text)
	}
}

func TestResourcesDialogAggregatedConsumptionAndPartiality(t *testing.T) {
	fake := hostConsumptionServices()
	window := openWindow(t, fake)
	openResourcesDialog(t, window)
	assertShows(t, window, "Instances host CPU", "Instances host memory", "Disabled")

	// Enable host monitoring -> 1st sample has memory (5 GiB partial across 3 running: web+api+win).
	test.Tap(window.resourcing.toggle.Check)
	assertShows(t, window, "5 GiB (partial)", "3 / 3 running", "Only part of the running instances could be measured on the host.")

	// 2nd sample computes aggregated CPU: 12.5 + 6.25 + 25 = 43.75% (~43.8% of host · 3.5 CPUs).
	stepHostProcs(fake, 5)
	fake.hostSample.CPUTotal = 2000
	fake.hostSample.CPUIdle = 1550
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	assertShows(t, window, "43.8% of host · 3.5 CPUs (partial)", "5 GiB (partial)")
	pressKey(window, fyne.KeyEscape)

	// Zero running instances shows clean 0.0% / 0 B.
	zeroFake := hostConsumptionServices()
	zeroFake.instances = []lima.Instance{sampleInstance("db", lima.StateStopped)}
	zeroWindow := openWindow(t, zeroFake)
	openResourcesDialog(t, zeroWindow)
	test.Tap(zeroWindow.resourcing.toggle.Check)
	assertShows(t, zeroWindow, "0.0% of host · 0.0 CPUs", "0 B", "0 running")
}

func TestHostConsumptionClickToChartAndLayoutFit(t *testing.T) {
	fake := hostConsumptionServices()
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	openMonitoringTab(window)
	test.Tap(window.details.monitoring.toggle.Check)

	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	stepHostProcs(fake, 5)
	poll.cycle(poll.ctx)
	stepHostProcs(fake, 5)
	poll.cycle(poll.ctx)

	// Open Host CPU chart.
	test.Tap(window.details.monitoring.hostCPUTrigger)
	if window.charting == nil {
		t.Fatal("Host CPU chart did not open")
	}
	assertShows(t, window, "web — Host CPU", "Solid line: CPU % of host", "Current: 12.5%")
	pressKey(window, fyne.KeyEscape)
	if window.window.Canvas().Focused() != window.details.monitoring.hostCPUTrigger {
		t.Errorf("focus = %v, want hostCPUTrigger", window.window.Canvas().Focused())
	}

	// Open Host memory chart via keyboard.
	window.details.monitoring.hostMemoryTrigger.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	assertShows(t, window, "web — Host memory", "Solid line: Host memory (IEC)", "Current: 1.5 GiB")
	pressKey(window, fyne.KeyEscape)

	// Verify 800x600 and 1024x768 fit in light and dark themes.
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight),
			fyne.NewSize(windowWidth, windowHeight),
		} {
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			assertDetailsFit(t, window, string(choice)+" host consumption tab")
			openResourcesDialog(t, window)
			assertCloseFits(t, window, choice, size, "Resources")
			pressKey(window, fyne.KeyEscape)
		}
	}
}
