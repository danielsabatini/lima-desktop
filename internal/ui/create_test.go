package ui

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func TestLocalInstallationImage(t *testing.T) {
	fake := creatingServices()
	var log bytes.Buffer
	fake.logger = slog.New(slog.NewTextHandler(&log, nil))
	fake.templates = append(fake.templates, "windows-11", "windows-2025")
	expected := filepath.Join(fake.home, "Downloads", "default.iso")
	chosen := filepath.Join(fake.home, "My images", "win.iso")
	var available bool
	fake.templateDetails = map[string]lima.Template{
		"windows-11":   {Arch: "x86_64", OS: "Windows", LocalImage: true, Image: "~/Downloads/default.iso"},
		"windows-2025": {OS: "Windows"},
	}
	fake.inspectFile = func(path string) (int64, string) {
		if (path == chosen || path == expected) && available {
			return 45 << 30, ""
		}
		return 0, "The file does not exist."
	}
	w := openWindow(t, fake)
	d := openCreation(t, w)
	d.name.SetText("win-lab")
	d.start.SetChecked(false)
	if d.image.section.Visible() {
		t.Fatal("default shows the image section")
	}
	d.template.SetSelected("windows-11")
	assertShows(t, w, "Installation image (x86_64)", "Download Windows 11",
		"The template expects default.iso in ~/Downloads.", "English (United States)",
		"Choose the installation image to create the instance.")
	if !d.confirm.Disabled() {
		t.Fatal("Create enabled without an image")
	}
	d.image.path.SetText("https://example.com/win.iso")
	assertShows(t, w, "Choose a file on this computer, not an address.")
	available = true
	d.image.path.SetText(chosen)
	d.disk.SetText("100")
	if d.confirm.Disabled() || !strings.Contains(d.command.Text, `"~/My images/win.iso"`) {
		t.Fatalf("Create disabled or incorrect command: %q", d.command.Text)
	}
	assertShows(t, w, "The disk (100 GiB) and the copy of the image (45 GiB) are larger than the free space (144 GiB).")
	available = false
	test.Tap(&d.confirm.Button)
	assertShows(t, w, "The file does not exist.")
	if !d.confirm.Disabled() || w.creating != d {
		t.Fatal("revalidation did not keep the dialog open and disable Create")
	}
	d.template.SetSelected("windows-2025")
	if d.image.section.Visible() || strings.Contains(d.command.Text, "--set") {
		t.Fatal("the ISO leaked into a download model")
	}
	available = true
	d.template.SetSelected("windows-11")
	if d.image.path.Text != expected || d.confirm.Disabled() {
		t.Fatalf("prefill = %q, disabled = %t", d.image.path.Text, d.confirm.Disabled())
	}
	d.image.path.SetText(chosen)
	assertInstallationImageSubmitted(t, d, fake, chosen, &log)
}

func assertInstallationImageSubmitted(t *testing.T, d *createDialog, fake *fakeServices, chosen string, log *bytes.Buffer) {
	t.Helper()
	d.image.path.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(fake.created) != 0 {
		t.Fatal("Enter in the image field confirmed the creation")
	}
	test.Tap(&d.confirm.Button)
	if len(fake.created) != 1 || fake.created[0].Image != chosen || fake.created[0].ImageArch != "x86_64" {
		t.Fatalf("create requests = %+v", fake.created)
	}
	if output := log.String(); !strings.Contains(output, "action=Create instance=win-lab") || strings.Contains(output, chosen) {
		t.Errorf("Create log = %q", output)
	}
}

func TestReadInstallationImageTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	unblock := make(chan struct{})
	defer close(unblock)
	got := readInstallationImage(ctx, make(chan struct{}, 1), func(string) (int64, string) {
		<-unblock
		return 1, ""
	}, "/image.iso")
	if got.size != 0 || got.problem != "The file cannot be read." {
		t.Errorf("result = %+v", got)
	}
}

func TestImageInspectionIgnoresPreviousSelection(t *testing.T) {
	fake := creatingServices()
	fake.templates = append(fake.templates, "local")
	fake.templateDetails = map[string]lima.Template{
		"local": {Arch: "x86_64", LocalImage: true, Image: "~/Downloads/default.raw"},
	}
	fake.inspectFile = func(string) (int64, string) { return 42, "" }
	w := openWindow(t, fake)
	d := openCreation(t, w)
	d.name.SetText("local-lab")

	var held []func()
	fake.held = &held
	d.template.SetSelected("local")
	d.image.path.SetText(filepath.Join(fake.home, "chosen.raw"))
	if len(held) != 2 || !d.confirm.Disabled() {
		t.Fatalf("expected prefill and chosen file pending, got %d", len(held))
	}
	held[1]()
	held[0]()
	if d.image.validPath != filepath.Join(fake.home, "chosen.raw") || d.confirm.Disabled() {
		t.Fatalf("stale prefill replaced the current selection: %q", d.image.validPath)
	}
	if strings.Contains(visibleText(w), "Download Windows 11") {
		t.Fatal("non-Windows template shows the Windows download link")
	}
}

func TestInstallationImagePicker(t *testing.T) {
	fake := creatingServices()
	fake.home = t.TempDir()
	dir := filepath.Join(fake.home, "ISO fixtures")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	selected := filepath.Join(dir, "new image %.raw")
	if err := os.WriteFile(selected, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	fake.templates = append(fake.templates, "local")
	fake.templateDetails = map[string]lima.Template{
		"local": {Arch: "x86_64", LocalImage: true, Image: "~/ISO fixtures/default.raw"},
	}
	fake.inspectFile = func(path string) (int64, string) {
		if path == selected {
			return 1, ""
		}
		return 0, "The file does not exist."
	}
	w := openWindow(t, fake)
	d := openCreation(t, w)
	d.template.SetSelected("local")
	d.image.path.SetText(filepath.Join(dir, "selected.raw"))
	test.Tap(findButton(t, w, "Choose…"))
	assertShows(t, w, "ISO fixtures", lang.L("Open"))
	test.Tap(findButton(t, w, lang.L("Cancel")))
	if w.creating != d || d.image.path.Text != filepath.Join(dir, "selected.raw") {
		t.Fatal("canceling the file picker changed the entered path or closed the creation")
	}
	test.Tap(findButton(t, w, "Choose…"))
	var selectItem func(int)
	walkWindow(w, func(object fyne.CanvasObject) {
		switch list := object.(type) {
		case *widget.GridWrap:
			selectItem = list.Select
		case *widget.List:
			if list.Length() == 2 { // Parent folder and the only file in the fixture.
				selectItem = list.Select
			}
		}
	})
	if selectItem == nil {
		t.Fatal("the picker has no file list")
	}
	selectItem(1)
	test.Tap(findButton(t, w, lang.L("Open")))
	if d.image.validPath != selected {
		t.Fatalf("selected %q, want %q", d.image.validPath, selected)
	}
}

func creatingServices() *fakeServices {
	fake := runningAndStopped()
	fake.templates = []string{"alpine", "default", "fedora"}
	fake.host = inventory.HostResources{CPUs: 8, MemoryGiB: 31, FreeDiskGiB: 144}
	fake.home = "/home/user"
	return fake
}

// openCreation opens the dialog with the button, as the user does.
func openCreation(t *testing.T, window *Window) *createDialog {
	t.Helper()
	test.Tap(findButton(t, window, "New instance"))
	if window.creating == nil || !dialogIsOpen(window) {
		t.Fatal("the creation dialog is not open")
	}
	return window.creating
}

func TestNewInstanceIsOfferedWithoutInstances(t *testing.T) {
	fake := creatingServices()
	fake.instances = nil
	window := openWindow(t, fake)

	assertShows(t, window, "No Lima instances found")
	openCreation(t, window)
}

func TestCreationDialogStartsSafe(t *testing.T) {
	fake := creatingServices()
	window := openWindow(t, fake)

	d := openCreation(t, window)

	if d.template.Selected != "default" || !slices.Equal(d.template.Options, fake.templates) {
		t.Errorf("template = %q of %v", d.template.Selected, d.template.Options)
	}
	if got := []string{d.cpus.Text, d.memory.Text, d.disk.Text}; !slices.Equal(got, []string{"1", "2", "10"}) {
		t.Errorf("resources = %v", got)
	}
	if d.share.Checked || !d.start.Checked || !d.confirm.Disabled() || !d.copy.Disabled() {
		t.Errorf("share = %t, start = %t, create = %t", d.share.Checked, d.start.Checked, !d.confirm.Disabled())
	}
	assertShows(t, window, "New instance", "Template", "Name", "Location", "/home/user/.lima/<name>",
		"CPUs (1 to 8)", "Memory GiB (1 to 31)", "Disk GiB (5 or more)",
		"Creating may download a system image from the network.")
	if window.window.Canvas().Focused() != d.name {
		t.Error("the name does not have the focus")
	}
	d.sections.Select(1)
	assertShows(t, window, "Share my home folder with the instance (read-only)", "Start after creating")
	d.sections.Select(2)
	assertShows(t, window, "Equivalent command",
		"limactl create --name=<name> --cpus=1 --memory=2 --disk=10 --mount-none template:default")
}

func TestCreationDialogFollowsTheName(t *testing.T) {
	window := openWindow(t, creatingServices())
	d := openCreation(t, window)

	for name, problem := range map[string]string{
		"a b": "Use letters and numbers, separated by single dots, hyphens or underscores.",
		"db":  "An instance named db already exists.",
	} {
		d.name.SetText(name)
		assertShows(t, window, problem)
		if !d.confirm.Disabled() || !d.copy.Disabled() {
			t.Errorf("%q can be created", name)
		}
	}

	d.name.SetText("dev")
	d.template.SetSelected("alpine")

	assertShows(t, window, "/home/user/.lima/dev")
	assertHides(t, window, "already exists")
	d.sections.Select(2)
	assertShows(t, window, "limactl create --name=dev --cpus=1 --memory=2 --disk=10 --mount-none template:alpine")
	if d.confirm.Disabled() || d.copy.Disabled() {
		t.Error("a valid request cannot be created")
	}
}

func TestCreationDialogExplainsResources(t *testing.T) {
	window := openWindow(t, creatingServices())
	d := openCreation(t, window)
	d.name.SetText("dev")

	d.cpus.SetText("9")
	d.disk.SetText("4")

	assertShows(t, window, "CPUs must be a whole number from 1 to 8.",
		"Disk must be a whole number of GiB, 5 or more.")
	d.sections.Select(2)
	assertShows(t, window, "Fix the values above to see the command.")
	d.sections.Select(0)
	if !d.confirm.Disabled() {
		t.Error("invalid resources can be created")
	}

	d.cpus.SetText("2")
	d.disk.SetText("500")

	assertShows(t, window, "The disk is larger than the free space (144 GiB).")
	d.sections.Select(2)
	assertShows(t, window, "--disk=500")
	if d.confirm.Disabled() {
		t.Error("a large disk blocks the creation")
	}
}

func TestCancellingCreatesNothing(t *testing.T) {
	for name, cancel := range map[string]func(*Window, *createDialog){
		"button":            func(_ *Window, d *createDialog) { test.Tap(d.cancel) },
		"escape in a field": func(_ *Window, d *createDialog) { d.name.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) },
		"escape on a check": func(_ *Window, d *createDialog) { d.share.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) },
		"escape on a list":  func(_ *Window, d *createDialog) { d.template.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) },
		"escape elsewhere":  func(w *Window, _ *createDialog) { w.window.Canvas().Unfocus(); pressKey(w, fyne.KeyEscape) },
	} {
		t.Run(name, func(t *testing.T) {
			fake := creatingServices()
			window := openWindow(t, fake)
			d := openCreation(t, window)
			d.name.SetText("dev")

			cancel(window, d)

			if dialogIsOpen(window) || len(fake.created) != 0 || window.creating != nil {
				t.Errorf("open = %t, created = %v", dialogIsOpen(window), fake.created)
			}
		})
	}
}

func TestEnterInTheFieldsDoesNotCreate(t *testing.T) {
	fake := creatingServices()
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")

	d.name.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})

	if !dialogIsOpen(window) || len(fake.created) != 0 {
		t.Errorf("created = %v", fake.created)
	}
}

func TestCreationIsFollowedInTheActivity(t *testing.T) {
	fake := creatingServices()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")
	d.start.SetChecked(false)

	test.Tap(d.confirm)

	if dialogIsOpen(window) {
		t.Error("the dialog stayed open")
	}
	assertShows(t, window, "1 operation in progress")
	window.activity.reveal()
	assertShows(t, window, "Create", "Creating…")

	(*fake.heldOperations)[0]()

	assertShows(t, window, "Created")
	if len(window.listing.instances) != 3 || len(fake.ran) != 0 {
		t.Errorf("instances = %d, actions = %v", len(window.listing.instances), fake.ran)
	}
	want := lima.CreateRequest{Name: "dev", Template: "default", CPUs: 1, MemoryGiB: 2, DiskGiB: 10}
	if !slices.Equal(fake.created, []lima.CreateRequest{want}) {
		t.Errorf("created = %+v", fake.created)
	}
}

func TestStartAfterCreating(t *testing.T) {
	fake := creatingServices()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")
	d.share.SetChecked(true)
	d.sections.Select(2)
	assertShows(t, window, "--mount-only=/home/user")
	test.Tap(d.confirm)

	(*fake.heldOperations)[0]()

	if fake.created[0].ShareHome != "/home/user" {
		t.Errorf("created = %+v", fake.created)
	}
	// The start is another operation, requested after the creation succeeded.
	if len(*fake.heldOperations) != 2 {
		t.Fatalf("operations = %d", len(*fake.heldOperations))
	}
	(*fake.heldOperations)[1]()
	if !slices.Equal(fake.ran, []string{"Start dev"}) {
		t.Errorf("actions = %v", fake.ran)
	}
	history := window.tracker.History()
	if len(history) != 2 || history[0].Action != lima.ActionStart || history[1].Action != lima.ActionCreate {
		t.Errorf("history = %+v", history)
	}
}

func TestFailedCreationDoesNotStart(t *testing.T) {
	fake := creatingServices()
	fake.createErr = &lima.Error{Context: "create instance dev", Cause: "download failed"}
	fake.diagnostic = lima.Diagnostic{ExitCode: 1, Messages: []string{"download failed"}}
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")

	test.Tap(d.confirm)

	if len(fake.ran) != 0 || len(window.tracker.History()) != 1 {
		t.Errorf("actions = %v, history = %+v", fake.ran, window.tracker.History())
	}
	assertShows(t, window, "Error", "Show details")
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "Create dev", "download failed", "Lima reports: "+notAvailable)
}

func TestNameTakenWhileTheDialogIsOpen(t *testing.T) {
	fake := creatingServices()
	window := openWindow(t, fake)
	d := openCreation(t, window)
	d.name.SetText("dev")
	fake.instances = append(fake.instances, sampleInstance("dev", lima.StateStopped))

	test.Tap(d.confirm)

	if len(fake.created) != 0 || len(fake.ran) != 0 {
		t.Errorf("created = %v, actions = %v", fake.created, fake.ran)
	}
	test.Tap(findButton(t, window, "Show details"))
	assertShows(t, window, "an instance with this name already exists")
}

func TestNameInUseByAnOperation(t *testing.T) {
	fake := creatingServices()
	fake.heldOperations = &[]func(){}
	window := openWindow(t, fake)
	first := openCreation(t, window)
	first.name.SetText("dev")
	test.Tap(first.confirm)

	second := openCreation(t, window)
	second.name.SetText("dev")
	assertShows(t, window, "Another operation is in progress for this name.")

	// Another name can be created at the same time.
	second.name.SetText("web2")
	test.Tap(second.confirm)
	if window.tracker.ActiveCount() != 2 {
		t.Errorf("active = %d", window.tracker.ActiveCount())
	}
}

// The templates are read as soon as Lima is ready, so that the dialog opens
// filled.
func TestTemplatesAreReadAhead(t *testing.T) {
	fake := creatingServices()
	fake.templates = []string{"alpine", "fedora"}
	window := openWindow(t, fake)
	if fake.templateLoads != 1 {
		t.Fatalf("loads after starting = %d", fake.templateLoads)
	}

	d := openCreation(t, window)
	// Without the default template the first one is selected.
	if d.template.Selected != "alpine" {
		t.Errorf("template = %q", d.template.Selected)
	}
	test.Tap(d.cancel)
	openCreation(t, window)

	if fake.templateLoads != 1 {
		t.Errorf("loads = %d", fake.templateLoads)
	}
}

func TestTemplatesAreReadAgainForANewEnvironment(t *testing.T) {
	fake := creatingServices()
	window := openWindow(t, fake)

	window.discover()

	if fake.templateLoads != 2 {
		t.Errorf("loads = %d", fake.templateLoads)
	}
}

// startingWithTemplatesPending opens a window whose templates are not read yet and
// returns the pending work, which includes reading them.
func startingWithTemplatesPending(t *testing.T) (*fakeServices, *Window, *[]func()) {
	t.Helper()
	fake := creatingServices()
	held := &[]func(){}
	fake.held = held
	window := openWindow(t, fake)
	// The discovery asks for the listing and for the templates.
	(*held)[0]()
	(*held)[1]()
	*held = (*held)[2:]
	return fake, window, held
}

func TestDialogWaitsForTheTemplatesBeingRead(t *testing.T) {
	fake, window, held := startingWithTemplatesPending(t)

	d := openCreation(t, window)

	assertShows(t, window, "Loading templates…")
	if !d.confirm.Disabled() {
		t.Error("Create is enabled before the templates")
	}
	for _, work := range *held {
		work()
	}
	d.sections.Select(2)
	assertShows(t, window, "Equivalent command")
	if fake.templateLoads != 1 {
		t.Errorf("loads = %d", fake.templateLoads)
	}
}

// Results that arrive after the dialog closed change nothing.
func TestTemplatesAfterTheDialogClosed(t *testing.T) {
	_, window, held := startingWithTemplatesPending(t)
	d := openCreation(t, window)
	test.Tap(d.cancel)

	for _, work := range *held {
		work()
	}

	if dialogIsOpen(window) {
		t.Error("the dialog came back")
	}
}

func TestTemplatesFailure(t *testing.T) {
	fake := creatingServices()
	fake.templatesErr = &lima.Error{
		Context: "list templates", Cause: "boom", SuggestedAction: "Update Lima to 2.0.1 or later",
	}
	window := openWindow(t, fake)
	// A failure while starting is only shown by the dialog.
	assertHides(t, window, "boom")

	d := openCreation(t, window)

	assertShows(t, window, "Could not list templates", "boom", "Update Lima to 2.0.1 or later")
	assertHides(t, window, "Equivalent command")
	if !d.confirm.Disabled() {
		t.Error("Create is enabled without templates")
	}

	fake.templatesErr = nil
	test.Tap(findButton(t, window, "Try again"))

	d.sections.Select(2)
	assertShows(t, window, "Equivalent command")
	// When starting, when opening and when trying again.
	if fake.templateLoads != 3 {
		t.Errorf("loads = %d", fake.templateLoads)
	}
}

func TestHomeThatCannotBeShared(t *testing.T) {
	fake := creatingServices()
	fake.home = "/home/a:b"
	window := openWindow(t, fake)

	d := openCreation(t, window)

	if !d.share.Disabled() {
		t.Error("the folder can be shared")
	}
	d.sections.Select(1)
	assertShows(t, window, "Your home folder cannot be shared because of its path.")
}

func TestCreationDialogFitsTheSmallestWindow(t *testing.T) {
	for _, size := range []fyne.Size{
		fyne.NewSize(minimumWidth, minimumHeight), fyne.NewSize(windowWidth, windowHeight),
	} {
		window := openWindow(t, creatingServices())
		window.window.Resize(size)
		d := openCreation(t, window)
		d.name.SetText(strings.Repeat("long-name-", 7))

		overlay := window.window.Canvas().Overlays().Top()
		if got := overlay.MinSize(); got.Width > size.Width || got.Height > size.Height {
			t.Errorf("%v: the dialog needs %v", size, got)
		}
		for _, object := range []fyne.CanvasObject{d.cancel, d.confirm} {
			position := fyne.CurrentApp().Driver().AbsolutePositionForObject(object)
			if position.X < 0 || position.Y < 0 || position.X+object.Size().Width > size.Width ||
				position.Y+object.Size().Height > size.Height {
				t.Errorf("%v: a button is outside the window at %v", size, position)
			}
		}
	}
}
