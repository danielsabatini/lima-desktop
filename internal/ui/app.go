package ui

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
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
	// LogFile is the path of the log, or "" if it is unavailable.
	LogFile string
	// Warnings describes application features that are not working.
	Warnings []string
	// Logger may be nil.
	Logger *slog.Logger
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
	}
}
