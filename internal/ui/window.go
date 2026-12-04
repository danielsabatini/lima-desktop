package ui

import (
	"context"
	"image/color"
	"log/slog"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	windowTitle  = "Lima Desktop"
	windowWidth  = 1024
	windowHeight = 768
	// Below the minimum size texts and buttons would be cut off.
	minimumWidth  = 800
	minimumHeight = 600
	// listShare is the initial share of the width taken by the instance list.
	listShare = 0.45
)

// Window is the main window. Its fields are only used on the interface
// goroutine; background work receives copies and returns through onUI.
type Window struct {
	window   fyne.Window
	services Services
	dispatch dispatcher
	logger   *slog.Logger

	// ctx is cancelled when the window closes, stopping read only commands.
	ctx    context.Context
	cancel context.CancelFunc
	group  *sync.WaitGroup

	store *inventory.Store
	env   environment.Environment
	// list and act are nil until the environment is ready.
	list    inventory.ListFunc
	act     inventory.RunFunc
	tracker *inventory.Tracker
	// openURL opens an address with the programs of the system.
	openURL func(*url.URL) error
	// ticking reports that a refresh of the elapsed times is scheduled.
	ticking bool
	// busy prevents overlapping discoveries and manual listings.
	busy bool
	// polled is the lister used by the polling, which runs on its own goroutine;
	// it is nil while Lima is not ready.
	polled  atomic.Pointer[lister]
	polling bool
	// listings keeps the polling and the manual listing from overlapping.
	listings *sync.Mutex
	guests   *inventory.Guests
	phases   *inventory.Phases
	ports    *inventory.PortForwards
	// watchCancel stops the watch of the previous environment.
	watchCancel context.CancelFunc
	// asking prevents two rounds of questions to the guests at the same time.
	asking atomic.Bool

	bar       *environmentBar
	loading   *loadingView
	setup     *setupView
	ready     fyne.CanvasObject
	listing   *instanceList
	empty     fyne.CanvasObject
	failure   *problemView
	banner    *problemView
	listStack *fyne.Container
	listArea  *fyne.Container
	details   *detailsView
	actions   *actionsPanel
	activity  *activityPanel
	notice    *notice

	// creator is empty until the environment is ready.
	creator creator
	// templates are those of the current environment, once read.
	templates        []lima.Template
	readingTemplates bool
	imageReads       chan struct{}
	// environments counts the ones shown, to discard results of an older one.
	environments uint64
	// creating, editing and cloning hold the open dialogs, or nil.
	creating *createDialog
	editing  *editDialog
	cloning  *cloneDialog
	// snapshotting and snapshotConfirm hold the snapshot dialogs, or nil.
	snapshotting    *snapshotDialog
	snapshotConfirm *snapshotConfirmation
	// disking and diskConfirm hold the Disk Manager and its confirmation, or nil.
	disking     *diskDialog
	diskConfirm *diskConfirmation
	// networking and networkConfirm hold the Network Manager and its
	// confirmation, or nil.
	networking     *networkDialog
	networkConfirm *networkConfirmation
	// snapshotStatus holds how many snapshots the stopped instances have.
	snapshotStatus snapshotState
	// networkStatus holds what was read about the networks of the selection.
	networkStatus networkState
	// followUps are the actions still to run on instances being created.
	followUps map[string]followUp

	rediscovery inventory.Rediscovery
	// quitting reports that the confirmation to quit is open.
	quitting bool

	started                bool
	preferences            fyne.Preferences
	monitor                *inventory.MonitorState
	guestMetrics           GuestMetricsFunc
	hostMonitorCancel      context.CancelFunc
	instanceMonitorCancel  context.CancelFunc
	resourcing             *resourcesDialog
	charting               *chartDialog
	settingsHostCheck      *syncedCheck
	settingsInstanceCheck  *syncedCheck
	settingsIntervalEntry  *confirmEntry
	settingsRetentionEntry *confirmEntry
}

// lister is what the background work needs from a ready environment.
type lister struct {
	list        inventory.ListFunc
	guest       inventory.GuestFunc
	graphics    GuestGraphicsFunc
	limaVersion string
}

// NewWindow creates the main window. Call Start to begin, and Close after the
// application ends.
func NewWindow(app fyne.App, services Services) *Window {
	var group sync.WaitGroup
	window := newWindow(app, services, goroutines(&group))
	window.group = &group
	return window
}

func newWindow(app fyne.App, services Services, dispatch dispatcher) *Window {
	logger := services.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	themeSelector := applyTheme(app)
	app.SetIcon(appIcon())
	prefs := loadMonitoringPreferences(app.Preferences())
	monitor := inventory.NewMonitorState()
	_ = monitor.SetTiming(
		time.Duration(prefs.IntervalSeconds)*time.Second,
		time.Duration(prefs.RetentionMinutes)*time.Minute,
		dispatch.now(),
	)
	monitor.SetHostEnabled(prefs.HostEnabled)
	monitor.SetInstanceEnabled(prefs.InstanceEnabled)

	w := &Window{
		window:      app.NewWindow(windowTitle),
		services:    services,
		dispatch:    dispatch,
		logger:      logger,
		store:       inventory.NewStore(dispatch.now),
		openURL:     app.OpenURL,
		listings:    &sync.Mutex{},
		guests:      inventory.NewGuests(dispatch.now),
		phases:      inventory.NewPhases(),
		ports:       inventory.NewPortForwards(),
		preferences: app.Preferences(),
		monitor:     monitor,
		loading:     newLoadingView(),
		empty:       newEmptyView(),

		followUps:  map[string]followUp{},
		imageReads: make(chan struct{}, 1),
	}
	w.ctx, w.cancel = context.WithCancel(context.Background())
	w.tracker = inventory.NewTracker(w.store, dispatch.now, nil, w.operationChanged)
	w.bar = newEnvironmentBar(themeSelector, w.refresh, w.openDisks, w.openNetworks, w.openResources, w.openSettings, w.openHelp)
	w.setup = newSetupView(w.discover)
	w.actions = newActionsPanel(w.request, w.showEdit, w.showClone, w.showSnapshots, w.showCommands)
	w.activity = newActivityPanel(app.Preferences(), func(operation inventory.Operation, opener fyne.Focusable) {
		w.showOperationDetails(operation, opener)
	})
	w.details = newDetailsView(w.actions.content, w.actions.button(lima.ActionShell),
		w.actions.button(lima.ActionConsole), w.actions.button(lima.ActionDisplay), w.actions.commands,
		w.actions.reasons, monitoringCallbacks{
			onToggle: w.setInstanceMonitoring,
			onOpenChart: func(metric inventory.ChartMetric, opener fyne.Focusable) {
				if target := w.listing.selected; target != "" {
					w.showChart(target, metric, opener)
				}
			},
		})
	w.listing = newInstanceList(w.showSelection, w.rowState, w.request)
	w.failure = newProblemView("", w.refresh)
	w.banner = newProblemView("Outdated", w.refresh)

	w.listStack = container.NewStack(w.listing.widget, w.empty, w.failure.content)
	add := widget.NewButtonWithIcon(newInstanceLabel, theme.ContentAddIcon(), nil)
	add.Importance = widget.HighImportance
	add.OnTapped = func() { w.showCreation(add) }
	w.listArea = container.NewBorder(container.NewVBox(add, w.banner.content), nil, nil, nil, w.listStack)
	split := container.NewHSplit(w.listArea, w.details.content)
	split.SetOffset(listShare)
	w.ready = split

	views := container.NewStack(w.loading.content, w.setup.content, w.ready)
	// Fyne has no minimum window size; an invisible area enforces one.
	minimum := canvas.NewRectangle(color.Transparent)
	minimum.SetMinSize(fyne.NewSize(minimumWidth, minimumHeight))
	// The window is laid out again when the notice appears or goes away.
	var content *fyne.Container
	w.notice = newNotice(func() { content.Refresh() })
	top := container.NewVBox(w.bar.content, w.notice.content)
	area := container.New(activityLayout{panel: w.activity}, views, w.activity.content)
	w.activity.onResize = area.Refresh
	content = container.NewBorder(top, nil, nil, nil, area)
	w.window.SetContent(container.NewStack(minimum, content))
	w.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	// Ctrl+R, or Command+R on macOS.
	w.window.Canvas().AddShortcut(
		&desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: fyne.KeyModifierShortcutDefault},
		w.refreshShortcut)
	w.window.SetCloseIntercept(w.requestClose)
	w.showView(w.loading.content)
	return w
}

// Start discovers the environment and loads the inventory.
func (w *Window) Start() {
	w.started = true
	if w.monitor.HostSnapshot().Enabled {
		w.startHostMonitor()
	}
	w.discover()
}

// ShowAndRun shows the window and runs the application until it is closed.
func (w *Window) ShowAndRun() {
	w.window.ShowAndRun()
}

// Close stops the background work and waits for it.
func (w *Window) Close() {
	w.stopHostMonitor()
	w.stopInstanceMonitor()
	w.cancel()
	// Lifecycle operations are not waited for: limactl keeps running (FR-047).
	if w.group != nil {
		w.group.Wait()
	}
}

func (w *Window) refreshShortcut(fyne.Shortcut) {
	w.refresh()
}

// refresh lists the instances again, or repeats the discovery while the
// environment is not ready.
func (w *Window) refresh() {
	if w.list == nil {
		w.discover()
		return
	}
	if w.busy {
		return
	}
	// The manual refresh reads the snapshots of the selection again.
	w.snapshotStatus.forget(w.listing.selected)
	w.networkStatus.forget()
	w.setBusy(true)
	if !w.store.Snapshot().Loaded {
		w.showLoading(loadingMessage)
	}

	list, store, listings := w.list, w.store, w.listings
	w.run(func(ctx context.Context) func() {
		listings.Lock()
		inventory.Refresh(ctx, store, list)
		listings.Unlock()
		return func() {
			w.setBusy(false)
			w.reconcile()
			w.showInventory()
			w.askGuests()
			w.rediscoverIfLost()
		}
	})
}

// discover inspects the environment and, if it is ready, loads the inventory.
func (w *Window) discover() {
	if w.busy {
		return
	}
	w.setBusy(true)
	// The setup view stays on screen while it is checked again.
	if !w.setup.content.Visible() {
		w.showLoading(checkingMessage)
	}

	services := w.services
	w.run(func(ctx context.Context) func() {
		env := services.Discover(ctx)
		var list inventory.ListFunc
		var act inventory.RunFunc
		var guest inventory.GuestFunc
		var graphics GuestGraphicsFunc
		var creating creator
		if env.Readiness == environment.Ready {
			list, act = services.NewLister(env), services.NewActions(env)
			creating = services.creator(env)
			if services.NewGuestOS != nil {
				guest = services.NewGuestOS(env)
			}
			if services.NewGuestGraphics != nil {
				graphics = services.NewGuestGraphics(env)
			}
		}
		return func() { w.showEnvironment(env, list, act, guest, graphics, creating) }
	})
}

// creator gathers what a ready environment offers beyond the lifecycle actions.
func (s Services) creator(env environment.Environment) creator {
	creating := creator{templates: s.NewTemplates(env), create: s.NewCreator(env), host: s.HostResources}
	if s.NewEditor != nil {
		creating.edit = s.NewEditor(env)
	}
	if s.NewCloner != nil {
		creating.clone = s.NewCloner(env)
	}
	if s.NewSnapshots != nil {
		creating.snapshots = s.NewSnapshots(env)
	}
	if s.NewDisks != nil {
		creating.disks = s.NewDisks(env)
	}
	if s.NewNetworks != nil {
		creating.networks = s.NewNetworks(env)
	}
	if s.NewGuestAddresses != nil {
		creating.guestAddresses = s.NewGuestAddresses(env)
	}
	return creating
}

// run executes work in the background and then applies its result on the
// interface goroutine, unless the window was closed meanwhile.
func (w *Window) run(work func(context.Context) (update func())) {
	ctx := w.ctx
	w.dispatch.background(func() {
		update := work(ctx)
		if ctx.Err() == nil {
			w.dispatch.onUI(update)
		}
	})
}

func (w *Window) showEnvironment(
	env environment.Environment, list inventory.ListFunc, act inventory.RunFunc, guest inventory.GuestFunc,
	graphics GuestGraphicsFunc, creating creator,
) {
	w.env, w.list, w.act = env, list, act
	if list != nil && w.services.NewGuestMetrics != nil {
		w.guestMetrics = w.services.NewGuestMetrics(env)
	} else {
		w.guestMetrics = nil
	}
	// What was read from the previous environment is no longer valid.
	w.creator, w.templates, w.readingTemplates = creating, nil, false
	w.environments++
	w.networkStatus.forget()
	if w.creating != nil {
		w.creating.close()
	}
	if w.editing != nil {
		w.editing.close()
	}
	if w.cloning != nil {
		w.cloning.close()
	}
	if w.snapshotting != nil {
		w.snapshotting.close()
	}
	if w.disking != nil {
		w.disking.close()
	}
	if w.networking != nil {
		w.networking.close()
	}
	if w.charting != nil {
		w.charting.close()
	}
	w.logger.Info("environment discovered", "readiness", string(env.Readiness), "lima", env.LimaVersion)
	w.setBusy(false)
	w.activity.setEnvironment(w.bar.show(env, w.services.Home, w.services.Warnings))
	if w.monitor.HostSnapshot().Enabled {
		w.startHostMonitor()
	}
	if list == nil {
		w.stopWatch()
		w.stopInstanceMonitor()
		w.monitor.SelectInstance(nil, false)
		w.polled.Store(nil)
		w.setup.show(env)
		w.showView(w.setup.content)
		if w.resourcing != nil {
			w.resourcing.refresh()
		}
		return
	}
	w.polled.Store(&lister{list: list, guest: guest, graphics: graphics, limaVersion: env.LimaVersion})
	w.showView(w.loading.content)
	w.refresh()
	// Read ahead, so that the dialog of a new instance opens filled.
	w.readTemplates()
	w.startWatch(env)
	if !w.polling {
		w.polling = true
		w.dispatch.poll(w.ctx, w.pollCycle)
	}
}

// pollCycle lists the instances once, away from the interface goroutine, so that
// changes made outside the application appear on their own (FR-044).
func (w *Window) pollCycle(ctx context.Context) {
	backend := w.polled.Load()
	// A listing already running makes this cycle unnecessary.
	if backend == nil || !w.listings.TryLock() {
		return
	}
	failed := w.store.Snapshot().Err != nil
	inventory.Refresh(ctx, w.store, backend.list)
	w.listings.Unlock()
	// The window is closing, which interrupted the listing.
	if ctx.Err() != nil {
		return
	}

	// A failure is logged once, not at every cycle.
	if err := w.store.Snapshot().Err; err != nil && !failed {
		w.logger.Warn("listing failed", "error", err)
	}
	w.dispatch.onUI(func() {
		// While Lima is being checked, another view is on screen.
		if w.ready.Visible() {
			w.reconcile()
			w.render()
			w.askGuests()
			w.rediscoverIfLost()
		}
	})
}

// startWatch follows the events of Lima 2.1.0 or later for the current
// environment. Older versions have no watch command.
func (w *Window) startWatch(env environment.Environment) {
	w.stopWatch()
	if w.services.NewWatcher == nil {
		return
	}
	if ok, err := lima.AtLeast(env.LimaVersion, lima.WatchMinimumVersion); err != nil || !ok {
		return
	}
	watch := w.services.NewWatcher(env)
	if watch == nil {
		return
	}
	ctx, cancel := context.WithCancel(w.ctx)
	w.watchCancel = cancel
	phases, ports := w.phases, w.ports
	// A replaced watch may still deliver an event after being cancelled; it
	// must not mix into the phases or ports of the next one.
	apply := func(event lima.Event) {
		if ctx.Err() != nil {
			return
		}
		phases.Apply(event)
		if ports.Apply(event) {
			w.dispatch.onUI(func() {
				if w.ready.Visible() && w.listing.selected == event.Instance {
					w.refreshSelection()
				}
			})
		}
	}
	w.dispatch.background(func() {
		if err := watch(ctx, apply); err != nil {
			w.logger.Warn("watch ended", "error", err)
		}
	})
}

func (w *Window) stopWatch() {
	if w.watchCancel != nil {
		w.watchCancel()
		w.watchCancel = nil
	}
	w.phases.Reset()
	w.ports.Reset()
}

// reconcile aligns the recognized operations with what Lima reports.
func (w *Window) reconcile() {
	snapshot := w.store.Snapshot()
	w.tracker.Reconcile(w.phases, snapshot.Instances, snapshot.Loaded && snapshot.Err == nil)
}

// rediscoverIfLost repeats the discovery when limactl can no longer be run.
func (w *Window) rediscoverIfLost() {
	if !w.busy && w.rediscovery.Needed(w.store.Snapshot().Err) {
		w.logger.Info("limactl cannot be run, checking the environment again")
		w.discover()
	}
}

// copyFromCLI is what to do when a terminal or a viewer cannot be opened.
const copyFromCLI = "Copy the command from CLI and run it in your terminal"

// askGuests asks, away from the interface goroutine, the running guests that are
// not yet known for their system. Listings are never delayed by it.
func (w *Window) askGuests() {
	backend := w.polled.Load()
	if backend == nil || (backend.guest == nil && backend.graphics == nil) || !w.asking.CompareAndSwap(false, true) {
		return
	}
	systems, graphics := w.guestTargets(backend)
	if len(systems) == 0 && len(graphics) == 0 {
		w.asking.Store(false)
		return
	}

	w.run(func(ctx context.Context) func() {
		defer w.asking.Store(false)
		w.askSystems(ctx, backend, systems)
		w.askGraphics(ctx, backend, graphics)
		return func() {
			if w.ready.Visible() {
				w.render()
			}
		}
	})
}

// guestTargets returns the guests to ask for their system and for their graphics
// device.
func (w *Window) guestTargets(backend *lister) (systems, graphics []string) {
	snapshot := w.store.Snapshot()
	if snapshot.Err != nil {
		return nil, nil
	}
	if backend.guest != nil {
		systems = w.guests.Targets(snapshot.Instances, backend.limaVersion, w.tracker.Active)
	}
	if backend.graphics != nil {
		graphics = w.guests.GraphicsTargets(snapshot.Instances, backend.limaVersion, w.tracker.Active)
	}
	return systems, graphics
}

func (w *Window) askSystems(ctx context.Context, backend *lister, names []string) {
	for _, name := range names {
		system, err := backend.guest(ctx, name)
		if err != nil {
			w.logger.Debug("guest system unavailable", "instance", name, "error", err)
		}
		w.guests.Record(name, system, err)
	}
}

func (w *Window) askGraphics(ctx context.Context, backend *lister, names []string) {
	for _, name := range names {
		has, err := backend.graphics(ctx, name)
		if err != nil {
			w.logger.Debug("guest graphics unavailable", "instance", name, "error", err)
		}
		w.guests.RecordGraphics(name, has, err)
	}
}

// system is the guest operating system to show: what the guest reported, or the
// type known by Lima.
func (w *Window) system(instance lima.Instance) string {
	if name := w.guests.Name(instance.Name); name != "" && instance.State == lima.StateRunning {
		return name
	}
	return instance.OS
}

// showInventory displays what the store holds.
func (w *Window) showInventory() {
	if err := w.store.Snapshot().Err; err != nil {
		w.logger.Warn("listing failed", "error", err)
	}
	w.render()
	w.showView(w.ready)
}

// render updates the instances and operations without changing the current view.
func (w *Window) render() {
	snapshot := w.store.Snapshot()
	// A failed listing proves nothing about the instances.
	if snapshot.Err == nil {
		w.guests.Observe(snapshot.Instances)
	}
	w.activity.show(w.tracker.History(), w.dispatch.now())

	selected := w.listing.selected
	if snapshot.Err == nil && snapshot.Loaded {
		w.snapshotStatus.keepStopped(snapshot.Instances)
	}
	w.listing.show(snapshot.Instances)
	setVisible(w.listing.widget, snapshot.Loaded && len(snapshot.Instances) > 0)
	setVisible(w.empty, snapshot.Loaded && len(snapshot.Instances) == 0 && !snapshot.Outdated)
	// Without any successful listing there is nothing to show but the failure.
	setVisible(w.failure.content, !snapshot.Loaded)
	setVisible(w.banner.content, snapshot.Outdated)
	if snapshot.Err != nil {
		message := listingProblem(snapshot.Err)
		w.failure.message.SetText(message)
		w.banner.message.SetText(message)
	} else {
		w.banner.message.SetText(outdatedMessage)
	}
	w.listArea.Refresh()
	if selected != "" && w.listing.selected == "" && snapshot.Err == nil {
		w.selectionLost(selected)
	}
	prevName, _, prevGen, prevGuest, prevDisk := w.monitor.InstanceTarget()
	_, _, _, _, prevProcs := w.monitor.InstanceHostTarget()
	w.monitor.ObserveInstances(snapshot.Instances, snapshot.Err == nil && snapshot.Loaded, w.isInstanceStarting)
	newName, _, newGen, newGuest, newDisk := w.monitor.InstanceTarget()
	_, _, _, _, newProcs := w.monitor.InstanceHostTarget()
	if newName != prevName || newGen != prevGen || newGuest != prevGuest || newDisk != prevDisk || newProcs != prevProcs {
		w.details.showMonitoring(w.monitor.InstanceSnapshot())
		w.restartInstanceMonitor()
	}
	if w.charting != nil {
		w.reconcileOpenChart(snapshot.Instances, snapshot.Err == nil && snapshot.Loaded)
	}
	if w.resourcing != nil {
		w.resourcing.refresh()
	}
}

// selectionLost handles a selected instance that no longer exists. Unless the
// application is deleting or renaming it, the user is told (FR-045).
func (w *Window) selectionLost(name string) {
	operation, found := w.tracker.Operation(name)
	removedHere := found && (operation.Action == lima.ActionDelete || operation.Action == lima.ActionRename) &&
		(operation.Active() || operation.State == inventory.StateSucceeded)
	if !removedHere {
		w.notice.show(warningIcon(), "Instance "+name+" no longer exists")
	}
	w.focusList()
}

// focusList moves the focus to the list, without taking it from a dialog.
func (w *Window) focusList() {
	canvas := w.window.Canvas()
	switch {
	case canvas.Overlays().Top() != nil:
	case len(w.listing.instances) == 0:
		canvas.Unfocus()
	default:
		canvas.Focus(w.listing.widget)
	}
}

// observedState looks up what Lima reports about an instance.
func observedState(instances []lima.Instance) func(name string) (lima.State, bool) {
	return func(name string) (lima.State, bool) {
		for _, instance := range instances {
			if instance.Name == name {
				return instance.State, true
			}
		}
		return "", false
	}
}

// showSelection fills the details panel; instance is nil without a selection.
func (w *Window) showSelection(instance *lima.Instance) {
	prevName, _, prevGen, prevGuest, prevDisk := w.monitor.InstanceTarget()
	_, _, _, _, prevProcs := w.monitor.InstanceHostTarget()
	starting := instance != nil && w.isInstanceStarting(instance.Name)
	w.monitor.SelectInstance(instance, starting)
	newName, _, newGen, newGuest, newDisk := w.monitor.InstanceTarget()
	_, _, _, _, newProcs := w.monitor.InstanceHostTarget()
	if newName != prevName || newGen != prevGen || newGuest != prevGuest || newDisk != prevDisk || newProcs != prevProcs {
		w.restartInstanceMonitor()
	}
	if instance == nil {
		w.details.show(nil, false, networkFacts{})
		w.details.showMonitoring(w.monitor.InstanceSnapshot())
		w.actions.show(nil, nil)
		return
	}
	shown := *instance
	shown.OS = w.system(*instance)
	warnings := diskWarnings(*instance, w.store.Snapshot().Instances, w.env.LimaVersion)
	facts := w.networkFacts(*instance)
	warnings = append(warnings, networkNotes(*instance, facts.modes, w.env.HostOS, w.env.LimaVersion)...)
	warnings = append(warnings, portExposureNotes(*instance, facts.ports)...)
	w.details.show(&shown, w.noGraphics(*instance), facts, warnings...)
	w.details.showMonitoring(w.monitor.InstanceSnapshot())
	w.actions.show(instance, func(action lima.Action) inventory.Availability {
		return w.check(*instance, action)
	})
	w.showSnapshotCount(*instance)
	w.details.relayout()
}

func (w *Window) isInstanceStarting(name string) bool {
	action := w.tracker.ActiveAction(name)
	if action == lima.ActionStart || action == lima.ActionRestart {
		return true
	}
	phase, hasPhase := w.phases.Get(name)
	return hasPhase && phase.State == inventory.PhaseBooting
}

// noGraphics reports a running guest with an active display that has no
// graphics device, so that the display shows text only.
func (w *Window) noGraphics(instance lima.Instance) bool {
	has, known := w.guests.Graphics(instance.Name)
	return known && !has && instance.State == lima.StateRunning && instance.DisplayActive
}

func (w *Window) check(instance lima.Instance, action lima.Action) inventory.Availability {
	availability := inventory.CheckAction(w.env, instance, w.tracker.ActiveAction(instance.Name), action)
	// Only the computer knows whether the viewer is installed.
	if action == lima.ActionDisplay && availability.Allowed && !w.viewerInstalled() {
		return inventory.Availability{Reason: inventory.ViewerMissingReason}
	}
	return availability
}

func (w *Window) viewerInstalled() bool {
	return w.services.HasViewer != nil && w.services.HasViewer()
}

func (w *Window) rowState(instance lima.Instance) rowState {
	state := rowState{allowed: map[lima.Action]bool{}, system: w.system(instance)}
	for _, action := range lifecycleActions {
		state.allowed[action] = w.check(instance, action).Allowed
	}
	if operation, ok := w.tracker.Operation(instance.Name); ok && operation.Active() {
		state.progress = progressText(operation, w.dispatch.now())
	}
	return state
}

// request starts an action chosen by the user, asking for confirmation if it
// interrupts or deletes an instance.
func (w *Window) request(action lima.Action, name string, opener fyne.Focusable) {
	perform := func() { w.perform(action, name) }
	switch action {
	case lima.ActionStart, lima.ActionProtect:
		perform()
	case lima.ActionShell:
		w.openShell(name)
	case lima.ActionConsole:
		w.openConsole(name)
	case lima.ActionDisplay:
		w.openDisplay(name)
	case lima.ActionDelete:
		confirmDelete(w.window, name, opener, perform)
	default:
		starting := w.tracker.ActiveAction(name) == lima.ActionStart
		confirmAction(w.window, action, name, starting, opener, perform)
	}
}

func (w *Window) openShell(name string) {
	open, env := w.services.OpenShell, w.env
	if w.list == nil || open == nil {
		return
	}
	w.launch(inventory.Request{
		Env: env, Action: lima.ActionShell, Name: name, List: w.list,
		Run: func(ctx context.Context, _ lima.Action, target string, _ lima.ProgressFunc) (lima.Diagnostic, error) {
			err := open(ctx, env, target)
			if err != nil {
				err = &lima.Error{
					Cause: err.Error(), Err: err, Retryable: true,
					SuggestedAction: copyFromCLI,
				}
			}
			return lima.Diagnostic{}, err
		},
	})
}

func (w *Window) openConsole(name string) {
	open, env := w.services.OpenConsole, w.env
	if w.list == nil || open == nil {
		return
	}
	var current lima.Instance
	w.launch(inventory.Request{
		Env: env, Action: lima.ActionConsole, Name: name, List: w.list,
		Recheck: func(instance lima.Instance) error {
			current = instance
			return nil
		},
		Run: func(ctx context.Context, _ lima.Action, _ string, _ lima.ProgressFunc) (lima.Diagnostic, error) {
			err := open(ctx, env, current)
			if err != nil {
				err = &lima.Error{
					Cause: err.Error(), Err: err, Retryable: true,
					SuggestedAction: copyFromCLI,
				}
			}
			return lima.Diagnostic{}, err
		},
	})
}

// openDisplay shows the graphical display of a running instance in the viewer.
func (w *Window) openDisplay(name string) {
	open, env := w.services.OpenDisplay, w.env
	if w.list == nil || open == nil || !w.viewerInstalled() {
		return
	}
	var current lima.Instance
	w.launch(inventory.Request{
		Env: env, Action: lima.ActionDisplay, Name: name, List: w.list,
		Recheck: func(instance lima.Instance) error {
			current = instance
			return nil
		},
		Run: func(ctx context.Context, _ lima.Action, _ string, _ lima.ProgressFunc) (lima.Diagnostic, error) {
			err := open(ctx, env, current)
			if err != nil {
				err = &lima.Error{
					Cause: err.Error(), Err: err, Retryable: true,
					SuggestedAction: copyFromCLI,
				}
			}
			return lima.Diagnostic{}, err
		},
	})
}

// perform runs an operation. The tracker checks the action again before running.
func (w *Window) perform(action lima.Action, name string) {
	if w.list == nil || w.act == nil {
		return
	}
	w.launch(inventory.Request{Env: w.env, Action: action, Name: name, List: w.list, Run: w.act})
}

// launch hands an operation to the tracker and runs it away from the interface.
func (w *Window) launch(request inventory.Request) {
	name := request.Name
	execute, err := w.tracker.Start(request)
	if err != nil {
		w.logger.Warn("operation refused", "instance", name, "error", err)
		return
	}
	w.logger.Info("operation requested",
		operationAttributes(request.Target, request.Action, name, request.TargetName, request.Snapshot)...)
	// The operation may change the system that runs in the instance.
	onInstance := request.Target == "" || request.Target == inventory.TargetInstance
	if onInstance && request.Action != lima.ActionProtect && request.Action != lima.ActionUnprotect &&
		request.Action != lima.ActionShell && request.Action != lima.ActionConsole &&
		request.Action != lima.ActionDisplay {
		w.guests.Forget(name)
		if request.Action == lima.ActionRestart {
			w.monitor.NotifyInstanceRestart(name)
		}
	}
	// So may the system kept for the name that the operation gives away.
	if request.TargetName != "" {
		w.guests.Forget(request.TargetName)
	}
	w.render()
	w.scheduleTick()
	ctx := w.ctx
	w.dispatch.detached(func() { execute(ctx) })
}

// operationAttributes names an operation in the log, including the new name of
// a rename or a clone and the snapshot of a snapshot action.
func operationAttributes(kind inventory.TargetType, action lima.Action, name, target, snapshot string) []any {
	switch kind {
	case inventory.TargetDisk:
		return []any{"type", "disk", "action", string(action), "disk", name}
	case inventory.TargetNetwork:
		return []any{"type", "network", "action", string(action), "network", name}
	}
	attributes := []any{"type", "instance", "action", string(action), "instance", name}
	if target != "" {
		attributes = append(attributes, "target", target)
	}
	if snapshot != "" {
		attributes = append(attributes, "snapshot", snapshot)
	}
	return attributes
}

// operationChanged is called by the tracker away from the interface goroutine.
func (w *Window) operationChanged(operation inventory.Operation) {
	if result := operation.Result; result != nil {
		attributes := operationAttributes(
			operation.Type(), operation.Action, operation.InstanceName, operation.TargetName, operation.Snapshot)
		w.logger.Info("operation finished",
			append(attributes, "state", string(operation.State), "result", result.Message)...)
	}
	if w.ctx.Err() == nil {
		w.dispatch.onUI(func() {
			w.showOperation(operation)
			w.scheduleTick()
		})
	}
}

// showOperation displays a change of an operation. Deletion results appear in
// the Activity panel instead of a redundant top banner.
func (w *Window) showOperation(operation inventory.Operation) {
	// A disk or a network is not an instance: nothing below applies to what
	// shares its name.
	if operation.Type() != inventory.TargetInstance {
		w.showResourceOperation(operation)
		return
	}
	succeeded := operation.State == inventory.StateSucceeded
	deleted := operation.Action == lima.ActionDelete && succeeded
	renamed := operation.Action == lima.ActionRename && succeeded
	cloned := operation.Action == lima.ActionClone && succeeded
	if renamed || cloned {
		w.followToTarget(operation)
	}
	// Whatever its outcome, an operation may have changed the snapshots.
	if operation.Result != nil && isSnapshotAction(operation.Action) {
		w.snapshotStatus.forget(operation.InstanceName)
	}
	w.showOutcome(operation)
	// Only after rendering, which needs to know who removed or renamed the instance.
	if deleted || renamed {
		w.tracker.Forget(operation.InstanceName)
	}
	// "limactl watch" does not follow instances renamed or copied while it
	// runs, and its phases would describe the previous owners of the names:
	// start it again, so that its history is read from the new directories.
	if renamed || cloned {
		w.startWatch(w.env)
	}
	w.continueCreation(operation)
}

// showResourceOperation shows a change of an operation on a disk or a network.
func (w *Window) showResourceOperation(operation inventory.Operation) {
	// A change of the networks may change what is said about the selection.
	if operation.Type() == inventory.TargetNetwork && operation.Result != nil {
		w.networkStatus.forget()
	}
	w.showOutcome(operation)
}

// followToTarget moves the selection to the new name of an instance, or to its
// copy.
func (w *Window) followToTarget(operation inventory.Operation) {
	if operation.TargetName != "" && (w.listing.selected == operation.InstanceName || w.listing.selected == "") {
		w.listing.selected = operation.TargetName
	}
}

// showOutcome draws the operations again. Anything but success deserves
// attention (FR-015).
func (w *Window) showOutcome(operation inventory.Operation) {
	w.render()
	if operation.Result != nil && operation.State != inventory.StateSucceeded {
		w.activity.reveal()
	}
}

// scheduleTick refreshes the elapsed times every second while operations run.
func (w *Window) scheduleTick() {
	if w.ticking || w.tracker.ActiveCount() == 0 {
		return
	}
	w.ticking = true
	w.dispatch.schedule(time.Second, func() {
		w.ticking = false
		if w.ctx.Err() == nil {
			w.render()
			w.scheduleTick()
		}
	})
}

func (w *Window) openSettings() {
	if operation, ok := w.tracker.LastFailure(); ok {
		w.showSettings(&operation, w.bar.settings)
		return
	}
	w.showSettings(nil, w.bar.settings)
}

func (w *Window) openDisks() {
	w.showDisks(w.bar.disks)
}

func (w *Window) openNetworks() {
	w.showNetworks(w.bar.networks)
}

func (w *Window) openResources() {
	w.showResources(w.bar.resources)
}

func (w *Window) openHelp() {
	w.showHelp(w.bar.help)
}

func (w *Window) showLoading(message string) {
	w.loading.message.SetText(message)
	w.showView(w.loading.content)
}

// showView displays one of the main views and hides the others.
func (w *Window) showView(view fyne.CanvasObject) {
	for _, other := range []fyne.CanvasObject{w.loading.content, w.setup.content, w.ready} {
		setVisible(other, other == view)
	}
	if view == w.loading.content {
		w.loading.activity.Start()
	} else {
		w.loading.activity.Stop()
	}
}

func (w *Window) setBusy(busy bool) {
	w.busy = busy
	w.setup.setChecking(busy)
	for _, button := range []interface {
		Enable()
		Disable()
	}{w.bar.refresh, w.failure.retry, w.banner.retry} {
		if busy {
			button.Disable()
		} else {
			button.Enable()
		}
	}
}

func setVisible(object fyne.CanvasObject, visible bool) {
	if visible {
		object.Show()
	} else {
		object.Hide()
	}
}
