package ui

import (
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/buildinfo"
)

func TestTopBarIconsAndOrder(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	window.window.Resize(fyne.NewSize(minimumWidth, minimumHeight))

	assertShows(t, window, "Lima Desktop")
	buttons := []*widget.Button{
		window.bar.theme.button(themeSystem),
		window.bar.theme.button(themeLight),
		window.bar.theme.button(themeDark),
		window.bar.disks,
		window.bar.networks,
		window.bar.resources,
		window.bar.refresh,
		window.bar.settings,
		window.bar.help,
	}
	driver := fyne.CurrentApp().Driver()
	previousRight := float32(0)
	for i, btn := range buttons {
		if btn.Text != "" || btn.Icon == nil {
			t.Errorf("top bar button %d: text=%q icon=%v", i, btn.Text, btn.Icon)
		}
		pos := driver.AbsolutePositionForObject(btn)
		if pos.X < previousRight || pos.X+btn.Size().Width > minimumWidth {
			t.Errorf("top bar button %d outside or out of order: pos=%v width=%v", i, pos, btn.Size().Width)
		}
		previousRight = pos.X + btn.Size().Width
	}
	if window.bar.disks.Icon.Name() != disksIcon().Name() {
		t.Errorf("disks icon = %q, want %q", window.bar.disks.Icon.Name(), disksIcon().Name())
	}
	if window.bar.networks.Icon.Name() != networksIcon().Name() {
		t.Errorf("networks icon = %q, want %q", window.bar.networks.Icon.Name(), networksIcon().Name())
	}
	if window.bar.resources.Icon.Name() != resourcesIcon().Name() {
		t.Errorf("resources icon = %q, want %q", window.bar.resources.Icon.Name(), resourcesIcon().Name())
	}
	// Dividers separate Disks, Networks and Resources from the theme and the utilities.
	var dividers []float32
	walkWindow(window, func(object fyne.CanvasObject) {
		if _, ok := object.(*barDivider); ok {
			dividers = append(dividers, driver.AbsolutePositionForObject(object).X)
		}
	})
	disksX := driver.AbsolutePositionForObject(window.bar.disks).X
	resourcesX := driver.AbsolutePositionForObject(window.bar.resources).X
	refreshX := driver.AbsolutePositionForObject(window.bar.refresh).X
	if len(dividers) != 2 || dividers[0] >= disksX || dividers[1] <= resourcesX || dividers[1] >= refreshX {
		t.Errorf("dividers at %v, Disks at %v, Resources at %v, Refresh at %v", dividers, disksX, resourcesX, refreshX)
	}
	if window.bar.settings.Icon.Name() != theme.SettingsIcon().Name() {
		t.Errorf("settings icon = %q, want %q", window.bar.settings.Icon.Name(), theme.SettingsIcon().Name())
	}
}

func TestEnvironmentSummaryInActivityFooter(t *testing.T) {
	fake := runningAndStopped()
	fake.home = "/home/user"
	window := openWindow(t, fake)

	const want = "Lima v2.3.0 | linux/x86_64 | ~/.lima"
	assertShows(t, window, want)
	if window.activity.envSummary.Text != want {
		t.Errorf("collapsed footer = %q, want %q", window.activity.envSummary.Text, want)
	}

	openActivity(window)
	assertShows(t, window, want)
	if window.activity.envSummary.Text != want {
		t.Errorf("expanded footer = %q, want %q", window.activity.envSummary.Text, want)
	}
}

func TestHelpDialogContentAndFocus(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		window.window.Resize(size)
		test.Tap(window.bar.help)
		assertShows(t, window, "Help", "Action icons", "Settings (gear) with Troubleshoot",
			"Disks (hard disk)", "Networks (connected nodes)", "Resources (activity pulse)")
		assertHides(t, window, "wrench")

		var sections *keyList
		walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
			if list, ok := object.(*keyList); ok {
				sections = list
			}
		})
		if sections == nil {
			t.Fatalf("%v: Help has no section list", size)
		}
		sections.Select(1)
		// The key that refreshes the list is Command+R on macOS and Ctrl+R elsewhere.
		refresh, other := "Ctrl+R", "Command+R"
		if runtime.GOOS == "darwin" {
			refresh, other = other, refresh
		}
		assertShows(t, window, "Keyboard shortcuts", refresh, "Ctrl+]")
		assertHides(t, window, other)
		sections.Select(2)
		assertShows(t, window, "Closing Lima Desktop never stops virtual machines", "Lima documentation")

		closeBtn := findButton(t, window, "Close")
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(closeBtn)
		if pos.Y+closeBtn.Size().Height > size.Height {
			t.Errorf("%v: Close button ends at %v", size, pos.Y+closeBtn.Size().Height)
		}
		pressKey(window, fyne.KeyEscape)
		if dialogIsOpen(window) {
			t.Fatalf("%v: Help dialog stayed open after Escape", size)
		}
		if window.window.Canvas().Focused() != window.bar.help {
			t.Errorf("%v: focus did not return to Help button", size)
		}
	}
}

func TestHelpAboutShowsApplicationVersionMetadata(t *testing.T) {
	for _, choice := range []themeChoice{themeLight, themeDark} {
		for _, size := range []fyne.Size{
			fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
		} {
			checkHelpAbout(t, choice, size)
		}
	}
}

func checkHelpAbout(t *testing.T, choice themeChoice, size fyne.Size) {
	t.Helper()
	fake := runningAndStopped()
	services := fake.services()
	services.BuildInfo = buildinfo.Info{
		Version:   "0.1.0",
		Commit:    "97008f2",
		BuildTime: "2026-12-05T18:00:00Z",
		OS:        "linux",
		Arch:      "amd64",
	}
	app := test.NewTempApp(t)
	window := newWindow(app, services, fake.dispatcher())
	t.Cleanup(window.Close)
	app.Settings().SetTheme(newTheme(choice))
	window.window.Resize(size)
	window.Start()

	test.Tap(window.bar.help)
	var sections *keyList
	walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
		if list, ok := object.(*keyList); ok {
			sections = list
		}
	})
	if sections == nil {
		t.Fatalf("%s %v: Help has no section list", choice, size)
	}
	sections.Select(2)

	assertShows(t, window, "About Lima Desktop", "0.1.0", "97008f2", "2026-12-05T18:00:00Z", "linux/amd64")
	// Application version must not be confused with the host Lima version shown in Activity.
	assertShows(t, window, "Lima v2.3.0")
	walk(window.window.Canvas().Overlays().Top(), func(object fyne.CanvasObject) {
		scroll, ok := object.(*container.Scroll)
		if !ok || !scroll.Visible() {
			return
		}
		if need, have := scroll.Content.MinSize().Height, scroll.Size().Height; need > have {
			t.Errorf("%s %v: About page needs vertical scroll (content %v > viewport %v)", choice, size, need, have)
		}
	})
}

func TestDetailsMetadataValuesAreBold(t *testing.T) {
	window := openWindow(t, consoleServices())
	selectInstance(t, window, "web")
	for _, field := range []string{
		"Guest OS", "Architecture", "Virtualization driver",
		"Guest user", "SSH access", "Deletion protection", "Directory",
	} {
		label := window.details.values[field]
		if !label.TextStyle.Bold || label.SizeName != sizeDetailText {
			t.Errorf("%s: style=%+v size=%q", field, label.TextStyle, label.SizeName)
		}
	}
}
