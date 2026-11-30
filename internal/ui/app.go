package ui

import (
	"context"
	"log/slog"
	"sync"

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
	// Warnings describes application features that are not working.
	Warnings []string
	// Logger may be nil.
	Logger *slog.Logger
}

// dispatcher decides where work runs. Tests replace it to run everything on one
// goroutine, in a known order.
type dispatcher struct {
	// background runs slow work away from the interface.
	background func(work func())
	// onUI applies the result on the interface goroutine.
	onUI func(update func())
}

// goroutines runs work on goroutines that can be waited for.
func goroutines(group *sync.WaitGroup) dispatcher {
	return dispatcher{
		background: func(work func()) { group.Go(work) },
		onUI:       fyne.Do,
	}
}
