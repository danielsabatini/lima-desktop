package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func TestUsageLevelFor(t *testing.T) {
	for percent, want := range map[float64]usageLevel{
		0: usageNormal, 79.9: usageNormal, 80: usageWarning, 89.9: usageWarning, 90: usageCritical, 100: usageCritical,
	} {
		if got := usageLevelFor(percent); got != want {
			t.Errorf("usageLevelFor(%v) = %v, want %v", percent, got, want)
		}
	}
}

// listRow returns the visible row of the instance named name.
func listRow(t *testing.T, window *Window, name string) *instanceRow {
	t.Helper()
	var found *instanceRow
	walkWindow(window, func(o fyne.CanvasObject) {
		if row, ok := o.(*instanceRow); ok && row.name.Text == name {
			found = row
		}
	})
	if found == nil {
		t.Fatalf("row %q not found", name)
	}
	return found
}

func enableHostMonitoringFromResources(t *testing.T, window *Window) {
	t.Helper()
	openResourcesDialog(t, window)
	toggleHostMonitoring(window)
	pressKey(window, fyne.KeyEscape)
}

func usageTexts(row *instanceRow) [3]string {
	return [3]string{row.cpu.value.Text, row.memory.value.Text, row.storage.value.Text}
}

func TestInstanceListShowsUsageWithHostMonitoring(t *testing.T) {
	fake := hostConsumptionServices()
	window := openWindow(t, fake)

	// Counts are always shown; usage only with host monitoring.
	assertShows(t, window, "4 instances", "3 running", "1 stopped")
	if listRow(t, window, "web").usage.Visible() {
		t.Fatal("usage visible while host monitoring is disabled")
	}
	disabledHeight := listRow(t, window, "web").MinSize().Height

	enableHostMonitoringFromResources(t, window)
	web := listRow(t, window, "web")
	if !web.usage.Visible() || web.MinSize().Height <= disabledHeight {
		t.Fatal("usage not shown after enabling host monitoring")
	}
	// 1st sample: CPU waits for a baseline; memory 1.5 of 8 GiB; storage 1.5 of 64 GiB.
	if got := usageTexts(web); got != [3]string{noUsage, "19%", "2%"} {
		t.Errorf("1st web usage = %v", got)
	}

	// 2nd sample: 1 of 4 vCPUs.
	stepHostProcs(fake, 5)
	poll := fake.monitorPolls[len(fake.monitorPolls)-1]
	poll.cycle(poll.ctx)
	web = listRow(t, window, "web")
	if got := usageTexts(web); got[0] != "25%" {
		t.Errorf("2nd web usage = %v, want CPU 25%%", got)
	}
	if web.cpu.bar.level != usageNormal || !web.cpu.bar.known {
		t.Errorf("web CPU bar = %+v", web.cpu.bar)
	}
	if got := usageTexts(listRow(t, window, "db")); got != [3]string{noUsage, noUsage, noUsage} {
		t.Errorf("stopped db usage = %v", got)
	}

	// Disabling hides the usage again.
	enableHostMonitoringFromResources(t, window)
	if listRow(t, window, "web").usage.Visible() {
		t.Error("usage still visible after disabling host monitoring")
	}
}

func TestInstanceListUsageColorsAndFit(t *testing.T) {
	fake := hostConsumptionServices()
	// web occupies 60 of 64 GiB: critical storage bar.
	fake.allocatedSizes["/home/user/.lima/web"] = 60 << 30
	window := openWindow(t, fake)
	enableHostMonitoringFromResources(t, window)
	storage := listRow(t, window, "web").storage
	if storage.value.Text != "94%" || storage.bar.level != usageCritical {
		t.Errorf("web storage = %q level %v, want 94%% critical", storage.value.Text, storage.bar.level)
	}

	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight),
			fyne.NewSize(windowWidth, windowHeight),
		} {
			fyne.CurrentApp().Settings().SetTheme(newTheme(choice))
			window.window.Resize(size)
			row := listRow(t, window, "web")
			assertNoOverlap(t, string(choice)+" CPU and memory", row.cpu.content, row.memory.content)
			assertNoOverlap(t, string(choice)+" memory and storage", row.memory.content, row.storage.content)
			assertNoOverlap(t, string(choice)+" resources and usage", row.resources, row.usage)
		}
	}
}

// The counts use the separator of the rows.
func TestInstanceCountsUseTheRowSeparator(t *testing.T) {
	window := openWindow(t, hostConsumptionServices())
	list := window.listing

	if got := list.total.Text + list.running.Text + list.others.Text; got != "4 instances | 3 running | 1 stopped" {
		t.Errorf("counts = %q", got)
	}
	if list.running.Importance != widget.SuccessImportance {
		t.Error("running is not highlighted")
	}
}
