package ui

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// fakeServices simulates Lima for the interface.
type fakeServices struct {
	env       environment.Environment
	instances []lima.Instance
	err       error
	// discoveries and listings count the calls made by the interface.
	discoveries int
	listings    int
	// held, when not nil, receives the background work instead of running it.
	held *[]func()
	// heldOperations does the same for the lifecycle operations.
	heldOperations *[]func()
	runErr         error
	diagnostic     lima.Diagnostic
	ran            []string
	logFile        string
	logger         *slog.Logger
	// guests answers the questions to the guest systems.
	guests       map[string]string
	guestErr     error
	guestQueries []string
	// clock is the time seen by the window, and pendingTick its next refresh.
	clock       time.Time
	pendingTick func()
	// delay is the wait asked for pendingTick.
	delay time.Duration
	// poll runs one automatic listing, once polling has started.
	poll  func(context.Context)
	polls int
	// emit sends an event from the simulated watch command.
	emit     func(lima.Event)
	watchers int
	watchCtx context.Context
	// templates are offered by the creation, and created are its requests.
	templates       []string
	templateDetails map[string]lima.Template
	inspectFile     func(string) (int64, string)
	templatesErr    error
	templateLoads   int
	host            inventory.HostResources
	home            string
	created         []lima.CreateRequest
	createErr       error
	edited          []lima.EditRequest
	editErr         error
	cloned          []lima.CloneRequest
	cloneErr        error
	// snapshots are those of any instance. snapshotKeep ignores the changes.
	snapshots        []string
	snapshotListErr  error
	snapshotErr      error
	snapshotKeep     bool
	snapshotRequests []lima.SnapshotRequest
	// onSnapshotList runs at each listing of snapshots, which snapshotListings counts.
	onSnapshotList   func()
	snapshotListings int
	// disks are those of Lima. diskKeep ignores the changes.
	disks         []lima.Disk
	diskListErr   error
	diskErr       error
	diskKeep      bool
	diskRequests  []lima.DiskRequest
	diskListings  int
	onDiskListing func()
	// networks are those of Lima. networkKeep ignores the changes.
	networks        []lima.Network
	networkListErr  error
	networkErr      error
	networkKeep     bool
	networkRequests []lima.NetworkRequest
	networkListings int
	// addresses are what the guests answer about their addresses.
	addresses        map[string][]lima.GuestAddress
	addressesErr     error
	addressQuestions int
	// viewer tells whether the viewer of the display is installed.
	viewer         bool
	openedDisplays []lima.Instance
	openDisplayErr error
	// graphics is what the guests answer about their graphics device.
	graphics        map[string]bool
	graphicsErr     error
	graphicsQueries []string
	// sizes is what DirSize reports for a directory; a missing one is unknown.
	sizes       map[string]uint64
	openShell   func(context.Context, environment.Environment, string) error
	openConsole func(context.Context, environment.Environment, lima.Instance) error
	// steps are reported by each command, and duringSteps runs after them.
	steps       []lima.Step
	duringSteps func()

	// monitoring fields simulate host/guest metric collection.
	hostSample          inventory.HostSample
	hostMetricsErr      error
	hostMetricsCalls    int
	hostProcesses       map[string]inventory.HostProcessSample
	hostProcTicks       uint64
	hostProcCPUKnown    bool
	hostProcLogicalCPUs int
	hostProcErr         error
	hostProcCalls       atomic.Int64
	guestMetrics        map[string]lima.GuestMetricsSample
	guestMetricsErr     error
	guestMetricsQueries []string
	allocatedSizes      map[string]uint64
	monitorPolls        []fakeMonitorPoll
}

type fakeMonitorPoll struct {
	ctx      context.Context
	interval time.Duration
	cycle    func(context.Context)
}

func (f *fakeServices) readHostProcesses(
	_ context.Context, _ environment.Environment, targets []inventory.HostProcessTarget,
) (inventory.HostProcessSnapshot, error) {
	f.hostProcCalls.Add(1)
	if f.hostProcErr != nil {
		return inventory.HostProcessSnapshot{}, f.hostProcErr
	}
	logical := f.hostProcLogicalCPUs
	if logical <= 0 {
		logical = f.hostSample.LogicalCPUs
	}
	snap := inventory.HostProcessSnapshot{
		HostCPUTicks: f.hostProcTicks,
		HostCPUKnown: f.hostProcCPUKnown,
		LogicalCPUs:  logical,
		Instances:    make(map[string]inventory.HostProcessSample, len(targets)),
	}
	for _, target := range targets {
		if sample, ok := f.hostProcesses[target.Name]; ok {
			snap.Instances[target.Name] = sample
		} else {
			snap.Instances[target.Name] = inventory.HostProcessSample{Supported: true}
		}
	}
	return snap, nil
}

func (f *fakeServices) report(progress lima.ProgressFunc) {
	for _, step := range f.steps {
		progress(step)
	}
	if f.duringSteps != nil {
		f.duringSteps()
	}
}

// tick runs the refresh scheduled by the window.
func (f *fakeServices) tick(t *testing.T) {
	t.Helper()
	tick := f.pendingTick
	if tick == nil {
		t.Fatal("no refresh is scheduled")
	}
	f.pendingTick = nil
	tick()
}

func (f *fakeServices) services() Services {
	return Services{
		Discover: func(context.Context) environment.Environment {
			f.discoveries++
			return f.env
		},
		NewLister: func(environment.Environment) inventory.ListFunc {
			return func(context.Context) ([]lima.Instance, error) {
				f.listings++
				return slices.Clone(f.instances), f.err
			}
		},
		NewActions: func(environment.Environment) inventory.RunFunc { return f.act },
		NewGuestOS: func(environment.Environment) inventory.GuestFunc { return f.askGuest },
		NewWatcher: func(environment.Environment) WatchFunc {
			return func(ctx context.Context, onEvent func(lima.Event)) error {
				f.watchers++
				f.watchCtx = ctx
				f.emit = onEvent
				return nil
			}
		},
		NewTemplates: func(environment.Environment) TemplatesFunc { return f.listTemplates },
		InspectFile:  f.inspectFile,
		NewCreator:   func(environment.Environment) CreateFunc { return f.create },
		NewEditor:    func(environment.Environment) EditFunc { return f.edit },
		NewCloner:    func(environment.Environment) CloneFunc { return f.clone },
		HasViewer:    func() bool { return f.viewer },
		OpenDisplay: func(_ context.Context, _ environment.Environment, instance lima.Instance) error {
			f.openedDisplays = append(f.openedDisplays, instance)
			return f.openDisplayErr
		},
		NewGuestGraphics: func(environment.Environment) GuestGraphicsFunc { return f.askGraphics },
		NewSnapshots: func(environment.Environment) Snapshots {
			return Snapshots{List: f.listSnapshots, Run: f.snapshot}
		},
		NewDisks: func(environment.Environment) Disks {
			return Disks{List: f.listDisks, Run: f.disk}
		},
		NewNetworks: func(environment.Environment) Networks {
			return Networks{List: f.listNetworks, Run: f.network}
		},
		NewGuestAddresses: func(environment.Environment) GuestAddressesFunc {
			return func(_ context.Context, name string) ([]lima.GuestAddress, error) {
				f.addressQuestions++
				return f.addresses[name], f.addressesErr
			}
		},
		DirSize: func(dir string) (uint64, bool) {
			size, ok := f.sizes[dir]
			return size, ok
		},
		AllocatedDirSize: func(dir string) (uint64, bool) {
			if f.allocatedSizes != nil {
				size, ok := f.allocatedSizes[dir]
				return size, ok
			}
			size, ok := f.sizes[dir]
			return size, ok
		},
		OpenShell:   f.openShell,
		OpenConsole: f.openConsole,
		HostResources: func(environment.Environment) inventory.HostResources {
			return f.host
		},
		ReadHostMetrics: func(context.Context, environment.Environment) (inventory.HostSample, error) {
			f.hostMetricsCalls++
			if f.hostMetricsErr != nil {
				return inventory.HostSample{}, f.hostMetricsErr
			}
			return f.hostSample, nil
		},
		ReadHostProcesses: f.readHostProcesses,
		NewGuestMetrics: func(environment.Environment) GuestMetricsFunc {
			return func(_ context.Context, name string) (lima.GuestMetricsSample, error) {
				f.guestMetricsQueries = append(f.guestMetricsQueries, name)
				if f.guestMetricsErr != nil {
					return lima.GuestMetricsSample{}, f.guestMetricsErr
				}
				return f.guestMetrics[name], nil
			}
		},
		Home:    f.home,
		LogFile: f.logFile,
		Logger:  f.logger,
	}
}

func (f *fakeServices) listTemplates(context.Context) ([]lima.Template, error) {
	f.templateLoads++
	templates := make([]lima.Template, 0, len(f.templates))
	for _, name := range f.templates {
		template := f.templateDetails[name]
		template.Name = name
		templates = append(templates, template)
	}
	return templates, f.templatesErr
}

// create simulates a creation, which leaves a stopped instance.
func (f *fakeServices) create(
	_ context.Context, request lima.CreateRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.created = append(f.created, request)
	f.report(progress)
	if f.createErr != nil {
		return f.diagnostic, f.createErr
	}
	f.instances = append(f.instances, sampleInstance(request.Name, lima.StateStopped))
	return f.diagnostic, nil
}

// edit simulates editing an instance.
func (f *fakeServices) edit(_ context.Context, request lima.EditRequest, progress lima.ProgressFunc) (lima.Diagnostic, error) {
	f.edited = append(f.edited, request)
	f.report(progress)
	if f.editErr != nil {
		return f.diagnostic, f.editErr
	}
	for i := range f.instances {
		if f.instances[i].Name == request.Name {
			applyFakeEdit(&f.instances[i], request)
			break
		}
	}
	return f.diagnostic, nil
}

func (f *fakeServices) listSnapshots(context.Context, string) ([]string, error) {
	f.snapshotListings++
	if f.onSnapshotList != nil {
		f.onSnapshotList()
	}
	return slices.Clone(f.snapshots), f.snapshotListErr
}

// snapshot simulates a change of the snapshots.
func (f *fakeServices) snapshot(
	_ context.Context, request lima.SnapshotRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.snapshotRequests = append(f.snapshotRequests, request)
	f.report(progress)
	switch {
	case f.snapshotErr != nil:
		return f.diagnostic, f.snapshotErr
	case f.snapshotKeep:
	case request.Action == lima.ActionSnapshotCreate:
		f.snapshots = append(f.snapshots, request.Tag)
	case request.Action == lima.ActionSnapshotDelete:
		f.snapshots = slices.DeleteFunc(f.snapshots, func(tag string) bool { return tag == request.Tag })
	}
	return f.diagnostic, nil
}

// clone simulates a copy, which is stopped and unprotected.
func (f *fakeServices) clone(
	_ context.Context, request lima.CloneRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.cloned = append(f.cloned, request)
	f.report(progress)
	if f.cloneErr != nil {
		return f.diagnostic, f.cloneErr
	}
	for _, instance := range f.instances {
		if instance.Name == request.Name {
			instance.Name, instance.Protected = request.NewName, false
			instance.Dir = "/home/user/.lima/" + request.NewName
			if len(request.Disks) > 0 {
				instance.AdditionalDisks = slices.Clone(instance.AdditionalDisks)
				for i, disk := range request.Disks {
					instance.AdditionalDisks[i].Name = disk.Target
					instance.AdditionalDisks[i].MountPoint = disk.MountPoint
				}
			}
			f.instances = append(f.instances, instance)
			break
		}
	}
	return f.diagnostic, nil
}

func applyFakeEdit(instance *lima.Instance, request lima.EditRequest) {
	if request.Display != "" {
		instance.Display = request.Display
	}
	if request.NewName != "" {
		instance.Name = request.NewName
		instance.Dir = "/home/user/.lima/" + request.NewName
	}
	for _, name := range request.AttachDisks {
		instance.AdditionalDisks = append(instance.AdditionalDisks, lima.AdditionalDisk{Name: name})
	}
	instance.AdditionalDisks = slices.DeleteFunc(instance.AdditionalDisks, func(disk lima.AdditionalDisk) bool {
		return slices.Contains(request.DetachDisks, disk.Name)
	})
	for _, name := range request.AttachNetworks {
		instance.Networks = append(instance.Networks, lima.InstanceNetwork{Lima: name})
	}
	instance.Networks = slices.DeleteFunc(instance.Networks, func(network lima.InstanceNetwork) bool {
		return slices.Contains(request.DetachNetworks, network.Lima)
	})
	if request.CPUs != nil {
		instance.Resources.CPUs = pointer(*request.CPUs)
	}
	if request.MemoryGiB != nil {
		instance.Resources.Memory = pointer(int64(*request.MemoryGiB) << 30)
	}
	if request.DiskGiB != nil {
		instance.Resources.Disk = pointer(int64(*request.DiskGiB) << 30)
	}
	if request.ShareHome == nil {
		return
	}
	instance.MountsKnown = true
	instance.Mounts = nil
	if *request.ShareHome {
		instance.Mounts = []lima.Mount{{Location: "~"}}
	}
}

// act simulates the effect of a command on the instances.
func (f *fakeServices) act(
	_ context.Context, action lima.Action, name string, progress lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.ran = append(f.ran, string(action)+" "+name)
	f.report(progress)
	if f.runErr != nil {
		return f.diagnostic, f.runErr
	}
	if action == lima.ActionProtect || action == lima.ActionUnprotect {
		for i := range f.instances {
			if f.instances[i].Name == name {
				f.instances[i].Protected = action == lima.ActionProtect
			}
		}
		return f.diagnostic, nil
	}
	state := lima.StateRunning
	if action == lima.ActionStop {
		state = lima.StateStopped
	}
	for i := range f.instances {
		if f.instances[i].Name == name {
			f.instances[i].State = state
		}
	}
	if action == lima.ActionDelete {
		f.instances = slices.DeleteFunc(f.instances, func(i lima.Instance) bool { return i.Name == name })
	}
	return f.diagnostic, nil
}

// askGuest answers as the guest of an instance.
func (f *fakeServices) askGuest(_ context.Context, name string) (string, error) {
	f.guestQueries = append(f.guestQueries, name)
	if f.guestErr != nil {
		return "", f.guestErr
	}
	return f.guests[name], nil
}

// askGraphics answers as the guest of an instance.
func (f *fakeServices) askGraphics(_ context.Context, name string) (bool, error) {
	f.graphicsQueries = append(f.graphicsQueries, name)
	if f.graphicsErr != nil {
		return false, f.graphicsErr
	}
	return f.graphics[name], nil
}

// dispatcher runs everything on the test goroutine, unless the test holds it.
func (f *fakeServices) dispatcher() dispatcher {
	hold := func(held **[]func()) func(func()) {
		return func(work func()) {
			if *held != nil {
				**held = append(**held, work)
				return
			}
			work()
		}
	}
	return dispatcher{
		background: hold(&f.held),
		detached:   hold(&f.heldOperations),
		onUI:       func(update func()) { update() },
		now:        func() time.Time { return f.clock },
		poll: func(_ context.Context, cycle func(context.Context)) {
			f.polls++
			f.poll = cycle
		},
		monitorPoll: func(ctx context.Context, interval time.Duration, cycle func(context.Context)) {
			f.monitorPolls = append(f.monitorPolls, fakeMonitorPoll{ctx: ctx, interval: interval, cycle: cycle})
			hold(&f.held)(func() {
				cycle(ctx)
			})
		},
		schedule: func(delay time.Duration, tick func()) func() bool {
			f.pendingTick, f.delay = tick, delay
			return func() bool { return true }
		},
	}
}

func readyEnvironment() environment.Environment {
	return environment.Environment{
		HostOS: "linux", HostArch: "x86_64", LimaVersion: "v2.3.0",
		LimaHome: "/home/user/.lima", Readiness: environment.Ready,
	}
}

func pointer[T any](value T) *T { return &value }

func sampleInstance(name string, state lima.State) lima.Instance {
	port := 0
	if state == lima.StateRunning {
		port = 44585
	}
	return lima.Instance{
		// A listing of Lima reports the disks of a readable configuration.
		AdditionalDisksKnown: true,
		NetworksKnown:        true,
		Name:                 name, State: state, Dir: "/home/user/.lima/" + name, VMType: "qemu", Arch: "x86_64", OS: "Linux",
		Resources: lima.Resources{
			CPUs: pointer(4), Memory: pointer(int64(8 << 30)), Disk: pointer(int64(64 << 30)),
		},
		Access: lima.Access{
			User:          "user",
			Hostname:      "lima-" + name,
			SSHAddress:    "127.0.0.1",
			SSHLocalPort:  port,
			SSHConfigFile: "/home/user/.lima/" + name + "/ssh.config",
			Known:         true,
		},
	}
}

// openWindow builds the window and runs background work immediately.
func openWindow(t *testing.T, fake *fakeServices) *Window {
	t.Helper()
	app := test.NewTempApp(t)
	window := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(window.Close)
	window.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	window.Start()
	return window
}

// walk visits every visible object below root.
func walk(root fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	if root == nil || !root.Visible() {
		return
	}
	visit(root)
	if button, ok := root.(*keyButton); ok {
		// Also seen as the button it extends.
		visit(&button.Button)
		return
	}
	switch object := root.(type) {
	case *fyne.Container:
		for _, child := range object.Objects {
			walk(child, visit)
		}
	case *widget.Label, *widget.Button, *widget.Hyperlink:
		// Their text is read from the widget, not from what draws it.
	case fyne.Widget:
		for _, child := range test.WidgetRenderer(object).Objects() {
			walk(child, visit)
		}
	}
}

// walkWindow visits the content of the window and the open dialog, if any.
func walkWindow(window *Window, visit func(fyne.CanvasObject)) {
	walk(window.window.Content(), visit)
	if overlay := window.window.Canvas().Overlays().Top(); overlay != nil {
		walk(overlay, visit)
	}
}

// visibleText joins the texts shown to the user.
func visibleText(window *Window) string {
	var texts []string
	walkWindow(window, func(object fyne.CanvasObject) {
		switch o := object.(type) {
		case *widget.Label:
			texts = append(texts, o.Text)
		case *widget.Button:
			texts = append(texts, o.Text)
		case *widget.Hyperlink:
			texts = append(texts, o.Text)
		case *canvas.Text:
			// Form labels are drawn directly on the canvas.
			texts = append(texts, o.Text)
		}
	})
	return strings.Join(texts, "\n")
}

func findButton(t *testing.T, window *Window, text string) *widget.Button {
	t.Helper()
	var found *widget.Button
	walkWindow(window, func(object fyne.CanvasObject) {
		if button, ok := object.(*widget.Button); ok && button.Text == text {
			found = button
		}
	})
	if found == nil {
		t.Fatalf("no visible button %q in:\n%s", text, visibleText(window))
	}
	return found
}

func assertShows(t *testing.T, window *Window, wanted ...string) {
	t.Helper()
	text := visibleText(window)
	for _, want := range wanted {
		if !strings.Contains(text, want) {
			t.Errorf("window does not show %q:\n%s", want, text)
		}
	}
}

func assertHides(t *testing.T, window *Window, unwanted ...string) {
	t.Helper()
	text := visibleText(window)
	for _, not := range unwanted {
		if strings.Contains(text, not) {
			t.Errorf("window should not show %q:\n%s", not, text)
		}
	}
}

func TestWindowShowsTheInventory(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		sampleInstance("web", lima.StateRunning), sampleInstance("db", lima.StateStopped),
	}}

	window := openWindow(t, fake)

	if got := window.window.Title(); got != "Lima Desktop" {
		t.Errorf("title = %q", got)
	}
	if size := window.window.Canvas().Size(); size != fyne.NewSize(windowWidth, windowHeight) {
		t.Errorf("size = %v, want %dx%d", size, windowWidth, windowHeight)
	}
	assertShows(t, window,
		"Lima v2.3.0 | linux/x86_64 | /home/user/.lima",
		"web", "Running", "db", "Stopped",
		"Linux | qemu | x86_64", "4 CPU | 8.0 GiB memory | 64.0 GiB disk",
		"Select an instance to see its details")
	assertHides(t, window, "Outdated", "No Lima instances found")
	if text := visibleText(window); strings.Index(text, "db") > strings.Index(text, "web") {
		t.Errorf("instances are not sorted by name:\n%s", text)
	}
	var split bool
	walk(window.window.Content(), func(object fyne.CanvasObject) {
		if _, ok := object.(*container.Split); ok {
			split = true
		}
	})
	if !split {
		t.Error("the list and the details are not in a resizable split")
	}
}

func TestWindowShowsTheDetailsOfTheSelection(t *testing.T) {
	incomplete := lima.Instance{Name: "bare", State: lima.StateStopped, Resources: lima.Resources{CPUs: pointer(0)}}
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		incomplete, sampleInstance("web", lima.StateRunning),
	}}
	window := openWindow(t, fake)

	window.listing.widget.Select(1)
	assertShows(t, window, "Allocated CPUs", "Allocated memory", "Allocated disk", "/home/user/.lima/web")
	assertHides(t, window, "Select an instance to see its details")

	window.listing.widget.Select(0)
	// Unavailable values are never shown as zero, and a real zero is shown.
	assertShows(t, window, "Not available")
	if got := window.details.value("Allocated CPUs"); got != "0" {
		t.Errorf("CPUs = %q, want the reported zero", got)
	}
	if got := window.details.value("Allocated memory"); got != "Not available" {
		t.Errorf("memory = %q", got)
	}
	if got := window.details.value("Directory"); got != "Not available" {
		t.Errorf("directory = %q", got)
	}
}

func TestWindowKeepsTheSelectionByName(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		sampleInstance("web", lima.StateStopped),
	}}
	window := openWindow(t, fake)
	window.listing.widget.Select(0)

	// A new instance sorted first moves the selected one to another row.
	fake.instances = []lima.Instance{sampleInstance("api", lima.StateStopped), sampleInstance("web", lima.StateRunning)}
	test.Tap(window.bar.refresh)

	if got := window.details.value("Name"); got != "web" || window.details.value("Status") != "Running" {
		t.Errorf("details show %q %q, want the updated web", got, window.details.value("Status"))
	}

	fake.instances = []lima.Instance{sampleInstance("api", lima.StateStopped)}
	test.Tap(window.bar.refresh)

	assertShows(t, window, "Select an instance to see its details")
}

func TestWindowSelectsWithTheKeyboard(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{
		sampleInstance("a", lima.StateStopped), sampleInstance("b", lima.StateStopped),
	}}
	window := openWindow(t, fake)
	window.window.Canvas().Focus(window.listing.widget)

	for _, step := range []struct {
		key  fyne.KeyName
		want string
	}{{fyne.KeyDown, "a"}, {fyne.KeyDown, "b"}, {fyne.KeyDown, "b"}, {fyne.KeyUp, "a"}} {
		window.listing.widget.TypedKey(&fyne.KeyEvent{Name: step.key})

		if got := window.details.value("Name"); got != step.want {
			t.Errorf("after %s the selection is %q, want %q", step.key, got, step.want)
		}
	}
}

func TestWindowRefreshShortcut(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment()}
	window := openWindow(t, fake)

	window.refreshShortcut(nil)

	if fake.listings != 2 || fake.discoveries != 1 {
		t.Errorf("listings = %d, discoveries = %d", fake.listings, fake.discoveries)
	}
}

func TestWindowShowsAnEmptyInventory(t *testing.T) {
	window := openWindow(t, &fakeServices{env: readyEnvironment()})

	assertShows(t, window, "No Lima instances found", "limactl start", "Copy", "Lima documentation")
	assertHides(t, window, "Outdated", "Try again")
}

func TestWindowShowsAListingFailureWithoutData(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), err: &lima.Error{
		Context: "list instances", Cause: "limactl did not answer in time", SuggestedAction: "Try again",
	}}
	window := openWindow(t, fake)

	assertShows(t, window, "Could not list instances: limactl did not answer in time. Try again.")
	assertHides(t, window, "No Lima instances found")

	fake.err, fake.instances = nil, []lima.Instance{sampleInstance("web", lima.StateRunning)}
	test.Tap(findButton(t, window, "Try again"))

	assertShows(t, window, "web")
	assertHides(t, window, "Could not list instances")
}

func TestWindowMarksTheInventoryOutdated(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{sampleInstance("web", lima.StateRunning)}}
	window := openWindow(t, fake)

	fake.err = errors.New("unexpected")
	test.Tap(window.bar.refresh)

	assertShows(t, window, "Outdated", "Could not list instances: unexpected.", "web", "Try again")
}

func TestWindowShowsTheGuidedSetup(t *testing.T) {
	env := environment.Environment{
		HostOS: "linux", HostArch: "x86_64", Readiness: environment.LimaMissing,
		Prerequisites: []environment.Prerequisite{
			{
				Name: environment.LimaName, Required: true, Status: environment.Missing,
				Problem: "Lima is not installed: limactl was not found",
				Guidance: &environment.Guidance{
					Summary: "Install Lima using one of the official methods.", Commands: []string{"brew install lima"},
					DocumentationURL: "https://lima-vm.io/docs/installation/",
				},
			},
			{
				Name: environment.QEMUName, Required: true, Status: environment.Missing, Problem: "QEMU is not installed",
				Guidance: &environment.Guidance{
					Summary: "Install QEMU.", Commands: []string{"apt-get install qemu-system"}, RequiresAdmin: true,
					DocumentationURL: "https://www.qemu.org/download/",
				},
			},
		},
	}
	fake := &fakeServices{env: env}
	window := openWindow(t, fake)

	assertShows(t, window,
		"Lima is not available | linux/x86_64",
		"Lima is not installed: limactl was not found", "brew install lima",
		"QEMU is not installed", "apt-get install qemu-system",
		"Run in a terminal. Requires administrator privileges.", "Official documentation")
	if count := strings.Count(visibleText(window), "Requires administrator"); count != 1 {
		t.Errorf("administrator label shown %d times, want only for QEMU", count)
	}
	if fake.listings != 0 {
		t.Errorf("listings = %d, want none while Lima is not ready", fake.listings)
	}

	// After the user installs Lima, checking again shows the inventory.
	fake.env = readyEnvironment()
	test.Tap(findButton(t, window, "Check again"))

	assertShows(t, window, "No Lima instances found")
	if fake.discoveries != 2 || fake.listings != 1 {
		t.Errorf("discoveries = %d, listings = %d", fake.discoveries, fake.listings)
	}
}

func TestWindowShowsAnIncompatibleLima(t *testing.T) {
	env := environment.Environment{
		HostOS: "linux", HostArch: "x86_64", LimaVersion: "v1.2.3", Readiness: environment.LimaIncompatible,
		Prerequisites: []environment.Prerequisite{{
			Name: environment.LimaName, Required: true, Status: environment.Incompatible,
			Problem:  "Lima v1.2.3 is installed, but 2.0.0 or later is required",
			Guidance: &environment.Guidance{Summary: "Upgrade Lima.", DocumentationURL: "https://lima-vm.io/docs/installation/"},
		}},
	}
	window := openWindow(t, &fakeServices{env: env})

	assertShows(t, window, "Lima is not ready", "2.0.0 or later is required", "Upgrade Lima.", "Check again")
}

func TestWindowShowsProgressWhileWorking(t *testing.T) {
	var held []func()
	fake := &fakeServices{env: readyEnvironment(), held: &held}
	window := openWindow(t, fake)

	assertShows(t, window, "Checking Lima environment…")
	if button := window.bar.refresh; !button.Disabled() {
		t.Error("Refresh is enabled while checking")
	}
	// A second request while busy is ignored.
	window.refreshShortcut(nil)
	if len(held) != 1 {
		t.Fatalf("pending work = %d, want 1", len(held))
	}

	held[0]()
	assertShows(t, window, "Loading instances…")
	held[1]()
	assertShows(t, window, "No Lima instances found")
}

func TestWindowShowsWarnings(t *testing.T) {
	env := readyEnvironment()
	env.Prerequisites = []environment.Prerequisite{{
		Name: environment.QEMUName, Status: environment.BelowRecommended,
		Problem: "QEMU 5.2 is older than the recommended version 6.2.0",
	}}
	fake := &fakeServices{env: env}
	app := test.NewTempApp(t)
	services := fake.services()
	services.Warnings = []string{"Log file unavailable"}
	window := newWindow(app, services, fake.dispatcher())
	t.Cleanup(window.Close)
	window.Start()

	assertShows(t, window, "QEMU 5.2 is older than the recommended version 6.2.0", "Log file unavailable")
}

func TestStatusIconsDifferInShape(t *testing.T) {
	test.NewTempApp(t)
	var shapes []string
	for _, state := range []lima.State{lima.StateRunning, lima.StateStopped, lima.StateBroken} {
		shapes = append(shapes, statusIcon(state).Name())
	}

	slices.Sort(shapes)
	if len(slices.Compact(shapes)) != 3 {
		t.Errorf("icons = %v, want a different shape for each state", shapes)
	}
}

func TestNewWindowRunsInTheBackground(t *testing.T) {
	app := test.NewTempApp(t)
	fake := &fakeServices{env: readyEnvironment()}

	window := NewWindow(app, fake.services())
	window.Start()
	// Close waits for the background work to finish.
	window.Close()

	if fake.discoveries != 1 {
		t.Errorf("discoveries = %d", fake.discoveries)
	}
}

func TestWindowShowsExternalChangesAutomatically(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{sampleInstance("web", lima.StateRunning)}}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")

	fake.instances = []lima.Instance{sampleInstance("web", lima.StateStopped), sampleInstance("new", lima.StateStopped)}
	fake.poll(context.Background())

	assertShows(t, window, "new")
	if got := window.details.value("Status"); got != "Stopped" {
		t.Errorf("status = %q, want the externally changed Stopped", got)
	}
	// Checking the environment again does not start a second polling.
	window.discover()
	if fake.polls != 1 {
		t.Errorf("polls = %d, want 1", fake.polls)
	}
}

// A long operation must not make a current inventory look outdated.
func TestWindowStaysCurrentWhilePolling(t *testing.T) {
	fake := &fakeServices{env: readyEnvironment(), instances: []lima.Instance{sampleInstance("web", lima.StateRunning)}}
	window := openWindow(t, fake)

	for range 10 {
		fake.clock = fake.clock.Add(inventory.PollInterval)
		fake.poll(context.Background())
	}

	assertHides(t, window, "Outdated")
}

func TestWindowDoesNotPollWhileLimaIsNotReady(t *testing.T) {
	fake := &fakeServices{env: environment.Environment{Readiness: environment.LimaMissing}}

	openWindow(t, fake)

	if fake.polls != 0 {
		t.Errorf("polls = %d", fake.polls)
	}
}

// Parts that appear after the first layout must not be drawn over other parts.
func TestNothingOverlapsAfterPartsAppear(t *testing.T) {
	var held []func()
	fake := &fakeServices{env: readyEnvironment(), heldOperations: &held, instances: []lima.Instance{
		sampleInstance("web", lima.StateRunning),
	}}
	window := openWindow(t, fake)
	selectInstance(t, window, "web")
	test.Tap(window.actions.button(lima.ActionStop))
	pressKey(window, fyne.KeyReturn)
	fake.err = errors.New("down")
	test.Tap(window.bar.refresh)

	below := func(name string, upper, lower fyne.CanvasObject) {
		t.Helper()
		if bottom := upper.Position().Y + upper.Size().Height; lower.Position().Y < bottom {
			t.Errorf("%s overlaps: starts at %v, the part above ends at %v", name, lower.Position().Y, bottom)
		}
	}
	// stacked checks that the visible parts of a vertical box do not overlap.
	stacked := func(name string, box *fyne.Container) {
		t.Helper()
		var previous fyne.CanvasObject
		for _, object := range box.Objects {
			if !object.Visible() || object.MinSize().Height == 0 {
				continue
			}
			if previous != nil {
				below(name, previous, object)
			}
			previous = object
		}
	}
	below("the actions", window.details.header, window.actions.content)
	below("the resources", window.actions.content, window.details.resources)
	below("the list", window.banner.content, window.listStack)
	stacked("the details", window.details.body)

	// A reason shared by consecutive actions is written once.
	if count := strings.Count(visibleText(window), "Another operation is in progress"); count != 1 {
		t.Errorf("the shared reason is shown %d times", count)
	}
}

func (f *fakeServices) listDisks(context.Context) ([]lima.Disk, error) {
	f.diskListings++
	if f.onDiskListing != nil {
		f.onDiskListing()
	}
	return slices.Clone(f.disks), f.diskListErr
}

// disk simulates the commands on the disks.
func (f *fakeServices) disk(
	_ context.Context, request lima.DiskRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error) {
	f.diskRequests = append(f.diskRequests, request)
	f.report(progress)
	switch {
	case f.diskErr != nil:
		return f.diagnostic, f.diskErr
	case f.diskKeep:
	case request.Action == lima.ActionCreate:
		f.disks = append(f.disks, lima.Disk{Name: request.Name, Size: int64(request.SizeGiB) << 30, Format: "qcow2"})
	case request.Action == lima.ActionDelete:
		f.disks = slices.DeleteFunc(f.disks, func(d lima.Disk) bool { return d.Name == request.Name })
	default:
		for i := range f.disks {
			if f.disks[i].Name != request.Name {
				continue
			}
			if request.Action == lima.ActionDiskResize {
				f.disks[i].Size = int64(request.SizeGiB) << 30
			} else {
				f.disks[i].Instance, f.disks[i].InstanceDir = "", ""
			}
		}
	}
	return f.diagnostic, nil
}
