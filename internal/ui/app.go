package ui

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/buildinfo"
	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

// Services gives the interface access to the rest of the application.
type Services struct {
	// Discover inspects the environment.
	Discover func(ctx context.Context) environment.Environment
	// NewLister returns how to list the instances of a ready environment.
	NewLister func(environment.Environment) inventory.ListFunc
	// NewActions returns how to act on the instances of a ready environment.
	NewActions func(environment.Environment) inventory.RunFunc
	// NewGuestOS returns how to ask a guest for its system.
	NewGuestOS func(environment.Environment) inventory.GuestFunc
	// NewWatcher returns how to observe instance events.
	NewWatcher func(environment.Environment) WatchFunc
	// NewTemplates returns how to list the templates the computer can run.
	NewTemplates func(environment.Environment) TemplatesFunc
	// NewCreator returns how to create an instance.
	NewCreator func(environment.Environment) CreateFunc
	// NewEditor returns how to edit an instance.
	NewEditor func(environment.Environment) EditFunc
	// NewCloner returns how to copy an instance.
	NewCloner func(environment.Environment) CloneFunc
	// NewSnapshots returns how to list and change snapshots.
	NewSnapshots func(environment.Environment) Snapshots
	// NewDisks returns how to list and change the disks of Lima.
	NewDisks func(environment.Environment) Disks
	// NewNetworks returns how to list and change the networks of Lima.
	NewNetworks func(environment.Environment) Networks
	// NewGuestAddresses returns how to ask a running guest for its addresses.
	NewGuestAddresses func(environment.Environment) GuestAddressesFunc
	// OpenShell hands an interactive session to the host terminal.
	OpenShell func(context.Context, environment.Environment, string) error
	// OpenConsole hands a QEMU serial console session to the host terminal.
	OpenConsole func(context.Context, environment.Environment, lima.Instance) error
	// HasViewer reports whether the viewer of the graphical display is installed.
	HasViewer func() bool
	// OpenDisplay shows the graphical display of a running instance in the
	// viewer. The password never reaches the interface.
	OpenDisplay func(context.Context, environment.Environment, lima.Instance) error
	// NewGuestGraphics returns how to ask a guest whether it has a graphics device.
	NewGuestGraphics func(environment.Environment) GuestGraphicsFunc
	// HostResources measures the computer; it may block.
	HostResources func(environment.Environment) inventory.HostResources
	// ReadHostMetrics reads live CPU, memory and Lima storage usage of the host.
	ReadHostMetrics func(context.Context, environment.Environment) (inventory.HostSample, error)
	// ReadHostProcesses attributes host CPU and memory consumption to running instances.
	ReadHostProcesses func(context.Context, environment.Environment, []inventory.HostProcessTarget) (inventory.HostProcessSnapshot, error)
	// NewGuestMetrics returns how to read live metrics from a running Linux guest.
	NewGuestMetrics func(environment.Environment) GuestMetricsFunc
	// DirSize measures what a directory occupies; it may block. ok is false if
	// it is unknown.
	DirSize func(dir string) (size uint64, ok bool)
	// AllocatedDirSize measures real disk blocks occupied by an instance directory.
	AllocatedDirSize func(dir string) (size uint64, ok bool)
	// InspectFile checks readability and size off the UI goroutine.
	InspectFile func(path string) (size int64, problem string)
	// Home is the home folder of the user, or "" if unknown.
	Home string
	// BuildInfo holds version metadata embedded at build time.
	BuildInfo buildinfo.Info
	// LogFile is the path of the log, or "" if it is unavailable.
	LogFile string
	// Warnings describes application features that are not working.
	Warnings []string
	// Logger may be nil.
	Logger *slog.Logger
}

// GuestAddressesFunc asks a running guest for its IPv4 addresses, normally
// lima.Client.GuestAddresses.
type GuestAddressesFunc func(ctx context.Context, name string) ([]lima.GuestAddress, error)

// GuestGraphicsFunc asks a guest whether it has a graphics device, normally
// lima.Client.GuestGraphics.
type GuestGraphicsFunc func(ctx context.Context, name string) (bool, error)

// GuestMetricsFunc reads resource metrics from a running Linux guest, normally
// lima.Client.GuestMetrics.
type GuestMetricsFunc func(ctx context.Context, name string) (lima.GuestMetricsSample, error)

// TemplatesFunc lists templates, normally lima.Client.Templates.
type TemplatesFunc func(ctx context.Context) ([]lima.Template, error)

// WatchFunc follows instance events, normally lima.Client.Watch.
type WatchFunc func(ctx context.Context, onEvent func(lima.Event)) error

// CreateFunc creates an instance, normally lima.Client.Create.
type CreateFunc func(
	ctx context.Context, request lima.CreateRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error)

// EditFunc changes the settings of a stopped instance, normally lima.Client.Edit.
type EditFunc func(
	ctx context.Context, request lima.EditRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error)

// CloneFunc copies a stopped instance, normally lima.Client.Clone.
type CloneFunc func(
	ctx context.Context, request lima.CloneRequest, progress lima.ProgressFunc,
) (lima.Diagnostic, error)

// Snapshots is how to list the snapshots of an instance and change them,
// normally lima.Client.Snapshots and lima.Client.Snapshot.
type Snapshots struct {
	List func(ctx context.Context, name string) ([]string, error)
	Run  func(
		ctx context.Context, request lima.SnapshotRequest, progress lima.ProgressFunc,
	) (lima.Diagnostic, error)
}

// Disks is how to list the disks of Lima and change them, normally
// lima.Client.Disks and lima.Client.Disk.
type Disks struct {
	List func(ctx context.Context) ([]lima.Disk, error)
	Run  func(ctx context.Context, request lima.DiskRequest, progress lima.ProgressFunc) (lima.Diagnostic, error)
}

// Networks is how to list the networks of Lima and change them, normally
// lima.Client.Networks and lima.Client.Network.
type Networks struct {
	List func(ctx context.Context) ([]lima.Network, error)
	Run  func(ctx context.Context, request lima.NetworkRequest, progress lima.ProgressFunc) (lima.Diagnostic, error)
}

// creator is what a ready environment offers to create, edit and copy instances
// and to manage their snapshots, disks and networks.
type creator struct {
	templates TemplatesFunc
	create    CreateFunc
	edit      EditFunc
	clone     CloneFunc
	snapshots Snapshots
	disks     Disks
	networks  Networks
	// guestAddresses asks a running guest for its addresses.
	guestAddresses GuestAddressesFunc
	host           func(environment.Environment) inventory.HostResources
}

// dispatcher decides where and when work runs. Tests replace it to run
// everything on one goroutine, in a known order.
type dispatcher struct {
	// background runs read only work away from the interface.
	background func(work func())
	// detached runs a lifecycle operation, which closing the window neither
	// interrupts nor waits for.
	detached func(work func())
	// onUI applies a result on the interface goroutine.
	onUI     func(update func())
	now      func() time.Time
	schedule scheduleFunc
	// poll calls cycle periodically until ctx is cancelled.
	poll func(ctx context.Context, cycle func(context.Context))
	// monitorPoll runs an initial monitoring cycle and repeats at interval until ctx is cancelled.
	monitorPoll func(ctx context.Context, interval time.Duration, cycle func(context.Context))
}

// goroutines runs work on goroutines; the read only ones can be waited for.
func goroutines(group *sync.WaitGroup) dispatcher {
	return dispatcher{
		background: func(work func()) { group.Go(work) },
		// This goroutine ends when limactl exits, or with the application, in
		// which case limactl keeps running on its own (FR-047).
		detached: func(work func()) { go work() },
		onUI:     fyne.Do,
		now:      time.Now,
		schedule: scheduleOnUI,
		poll: func(ctx context.Context, cycle func(context.Context)) {
			group.Go(func() {
				ticker := time.NewTicker(inventory.PollInterval)
				defer ticker.Stop()
				inventory.Poll(ctx, ticker.C, cycle)
			})
		},
		monitorPoll: func(ctx context.Context, interval time.Duration, cycle func(context.Context)) {
			group.Go(func() {
				cycle(ctx)
				if ctx.Err() != nil {
					return
				}
				ticker := time.NewTicker(interval)
				defer ticker.Stop()
				inventory.Poll(ctx, ticker.C, cycle)
			})
		},
	}
}
