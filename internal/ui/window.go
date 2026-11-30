package ui

import (
	"context"
	"log/slog"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
)

const (
	windowTitle  = "Lima Desktop"
	windowWidth  = 1024
	windowHeight = 640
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
	group  sync.WaitGroup

	store *inventory.Store
	env   environment.Environment
	// list is nil until the environment is ready.
	list inventory.ListFunc
	// busy prevents overlapping discoveries and listings.
	busy bool

	bar     *environmentBar
	loading *loadingView
	setup   *setupView
	ready   fyne.CanvasObject
	listing *instanceList
	empty   fyne.CanvasObject
	failure *problemView
	banner  *problemView
	details *detailsView
}

// NewWindow creates the main window. Call Start to begin, and Close after the
// application ends.
func NewWindow(app fyne.App, services Services) *Window {
	window := newWindow(app, services, dispatcher{})
	window.dispatch = goroutines(&window.group)
	return window
}

func newWindow(app fyne.App, services Services, dispatch dispatcher) *Window {
	logger := services.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	w := &Window{
		window:   app.NewWindow(windowTitle),
		services: services,
		dispatch: dispatch,
		logger:   logger,
		store:    inventory.NewStore(nil),
		loading:  newLoadingView(),
		details:  newDetailsView(),
		empty:    newEmptyView(),
	}
	w.ctx, w.cancel = context.WithCancel(context.Background())
	w.bar = newEnvironmentBar(w.refresh)
	w.setup = newSetupView(w.discover)
	w.listing = newInstanceList(w.details.show)
	w.failure = newProblemView("", w.refresh)
	w.banner = newProblemView("Outdated", w.refresh)

	listArea := container.NewBorder(w.banner.content, nil, nil, nil,
		container.NewStack(w.listing.widget, w.empty, w.failure.content))
	split := container.NewHSplit(listArea, w.details.content)
	split.SetOffset(listShare)
	w.ready = split

	views := container.NewStack(w.loading.content, w.setup.content, w.ready)
	w.window.SetContent(container.NewBorder(w.bar.content, nil, nil, nil, views))
	w.window.Resize(fyne.NewSize(windowWidth, windowHeight))
	// Ctrl+R, or Command+R on macOS.
	w.window.Canvas().AddShortcut(
		&desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: fyne.KeyModifierShortcutDefault},
		w.refreshShortcut)
	w.showView(w.loading.content)
	return w
}

// Start discovers the environment and loads the inventory.
func (w *Window) Start() {
	w.discover()
}

// ShowAndRun shows the window and runs the application until it is closed.
func (w *Window) ShowAndRun() {
	w.window.ShowAndRun()
}

// Close stops the background work and waits for it.
func (w *Window) Close() {
	w.cancel()
	w.group.Wait()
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
	w.setBusy(true)
	if !w.store.Snapshot().Loaded {
		w.showLoading(loadingMessage)
	}

	list, store := w.list, w.store
	w.run(func(ctx context.Context) func() {
		inventory.Refresh(ctx, store, list)
		return func() {
			w.setBusy(false)
			w.showInventory()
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

	discover, newLister := w.services.Discover, w.services.NewLister
	w.run(func(ctx context.Context) func() {
		env := discover(ctx)
		var list inventory.ListFunc
		if env.Readiness == environment.Ready {
			list = newLister(env)
		}
		return func() { w.showEnvironment(env, list) }
	})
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

func (w *Window) showEnvironment(env environment.Environment, list inventory.ListFunc) {
	w.env, w.list = env, list
	w.logger.Info("environment discovered", "readiness", string(env.Readiness), "lima", env.LimaVersion)
	w.setBusy(false)
	w.bar.show(env, w.services.Warnings)
	if list == nil {
		w.setup.show(env)
		w.showView(w.setup.content)
		return
	}
	w.showView(w.loading.content)
	w.refresh()
}

// showInventory displays what the store holds.
func (w *Window) showInventory() {
	snapshot := w.store.Snapshot()
	if snapshot.Err != nil {
		w.logger.Warn("listing failed", "error", snapshot.Err)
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
	}
	w.showView(w.ready)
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
