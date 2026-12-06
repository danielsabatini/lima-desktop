package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"

	"lima-desktop/internal/lima"
)

const invalidSnapshotName = "Use letters and numbers, separated by single dots, hyphens or underscores, " +
	"with at least one letter (64 at most)."

// SnapshotListFunc returns the snapshot names of one instance, normally from
// lima.Client.Snapshots.
type SnapshotListFunc func(ctx context.Context) ([]string, error)

// CheckSnapshotName explains why a name cannot be used for a new snapshot, or
// returns "" if it can. An empty name is not explained, since nothing was typed
// yet.
func CheckSnapshotName(typed string, existing []string) string {
	name := strings.TrimSpace(typed)
	switch {
	case name == "":
		return ""
	case lima.ValidateSnapshotName(name) != nil:
		return invalidSnapshotName
	case slices.Contains(existing, name):
		return "A snapshot named " + name + " already exists."
	default:
		return ""
	}
}

// SnapshotAmbiguous reports a snapshot that must not be applied or deleted,
// because Lima could act on another one.
func SnapshotAmbiguous(tag string, tags []string) bool {
	return !lima.SnapshotAddressable(tag) || countName(tags, tag) > 1
}

func countName(tags []string, name string) int {
	count := 0
	for _, tag := range tags {
		if tag == name {
			count++
		}
	}
	return count
}

func isSnapshotChange(action lima.Action) bool {
	return action == lima.ActionSnapshotCreate || action == lima.ActionSnapshotApply ||
		action == lima.ActionSnapshotDelete
}

// checkSnapshot verifies against a new listing that the snapshot to be created
// is free, or that exactly one has the name to be applied or deleted.
func checkSnapshot(ctx context.Context, request Request) error {
	tags, err := request.Snapshots(ctx)
	if err != nil {
		return err
	}
	switch count := countName(tags, request.Snapshot); {
	case request.Action == lima.ActionSnapshotCreate && count > 0:
		return errors.New("a snapshot with this name already exists")
	case request.Action == lima.ActionSnapshotCreate:
		return nil
	case count == 0:
		return errors.New("the snapshot no longer exists")
	case count > 1:
		return errors.New("more than one snapshot has this name")
	default:
		return nil
	}
}

// snapshotConfirmed reports whether a new listing shows the snapshot as created
// or deleted.
func snapshotConfirmed(ctx context.Context, request Request) (bool, error) {
	tags, err := request.Snapshots(ctx)
	if err != nil {
		return false, err
	}
	return slices.Contains(tags, request.Snapshot) == (request.Action == lima.ActionSnapshotCreate), nil
}
