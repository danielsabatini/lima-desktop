package inventory

import (
	"context"

	"lima-desktop/internal/lima"
)

// ListFunc lists the instances of Lima, normally lima.Client.List.
type ListFunc func(ctx context.Context) ([]lima.Instance, error)

// Refresh performs one listing and applies it to the store. It reports whether
// the result was applied, which is false if a newer one arrived first.
func Refresh(ctx context.Context, store *Store, list ListFunc) bool {
	observation := store.Begin()
	observation.Instances, observation.Err = list(ctx)
	return store.Apply(observation)
}
