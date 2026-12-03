package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

// executeDisk performs an operation on a disk: it checks the action against new
// listings, runs it and waits until a listing shows the result. Nothing that
// changes the disk runs unless every listing needed to prove it safe succeeded.
func (t *Tracker) executeDisk(ctx context.Context, id uint64, request Request) {
	what := strings.ToLower(string(request.Action)) + " disk " + request.Name
	if err := t.checkDisk(ctx, request); err != nil {
		t.finish(id, StateDiscarded, failure(what, err, lima.Diagnostic{}))
		return
	}

	t.advance(id, StateRunning)
	diagnostic, err := request.Run(ctx, request.Action, request.Name, t.reporter(id))
	if err != nil {
		t.finish(id, StateFailed, failure(what, err, diagnostic))
		return
	}
	t.advance(id, StateConfirming)
	t.confirm(ctx, id, request, what, diagnostic)
}

// checkDisk validates the request against the current disks and, for the
// actions that depend on who uses the disk, the current instances.
func (t *Tracker) checkDisk(ctx context.Context, request Request) error {
	if request.Disks == nil {
		return errors.New("the disks cannot be listed")
	}
	disks, err := request.Disks(ctx)
	if err != nil {
		return err
	}
	disk, found := findDisk(disks, request.Name)

	if request.Action == lima.ActionCreate {
		switch {
		case request.Env.Readiness != environment.Ready:
			return &lima.Error{Context: "create disk " + request.Name, Cause: "Lima is not ready"}
		case lima.ValidateName(request.Name) != nil:
			return errors.New("the disk name is not valid")
		case found:
			return errors.New("a disk with this name already exists")
		}
		return nil
	}
	if !found {
		return errors.New("the disk no longer exists")
	}

	var view DiskView
	if request.Action == lima.ActionDelete || request.Action == lima.ActionDiskUnlock {
		instances, err := t.observeAll(ctx, request)
		if err != nil {
			return err
		}
		view = DiskView{
			Instances: instances, InstancesKnown: true,
			InstanceActive: disk.Locked() && t.Active(disk.Instance),
		}
	}
	if availability := CheckDiskAction(request.Env, disk, view, request.Action); !availability.Allowed {
		return errors.New(availability.Reason)
	}
	if request.Action == lima.ActionDiskResize && int64(request.DiskSizeGiB)<<30 <= disk.Size {
		return errors.New("the disk size changed; reopen Disks to review the current size")
	}
	return nil
}

func findDisk(disks []lima.Disk, name string) (lima.Disk, bool) {
	index := slices.IndexFunc(disks, func(d lima.Disk) bool { return d.Name == name })
	if index < 0 {
		return lima.Disk{}, false
	}
	return disks[index], true
}

// diskConfirmed reports whether a new listing shows what the action produces.
func diskConfirmed(ctx context.Context, request Request) (bool, error) {
	disks, err := request.Disks(ctx)
	if err != nil {
		return false, err
	}
	disk, found := findDisk(disks, request.Name)
	switch request.Action {
	case lima.ActionCreate:
		return found, nil
	case lima.ActionDelete:
		return !found, nil
	case lima.ActionDiskResize:
		return found && disk.Size >= int64(request.DiskSizeGiB)<<30, nil
	default:
		return found && !disk.Locked(), nil
	}
}

func unconfirmedDiskMessage(action lima.Action, err error) string {
	switch {
	case err != nil:
		return "Completed, but the state could not be confirmed"
	case action == lima.ActionCreate:
		return "Completed, but Lima does not list the disk"
	case action == lima.ActionDelete:
		return "Completed, but Lima still lists the disk"
	case action == lima.ActionDiskResize:
		return "Completed, but Lima reports a different size"
	default:
		return "Completed, but the disk is still locked"
	}
}

// requireDisks verifies against new listings that the disks an edit attaches
// still exist and are still free for the instance.
func requireDisks(ctx context.Context, request Request, instances []lima.Instance) error {
	if request.Disks == nil {
		return errors.New("the disks cannot be listed")
	}
	disks, err := request.Disks(ctx)
	if err != nil {
		return err
	}
	for _, name := range request.RequireDisks {
		if _, found := findDisk(disks, name); !found {
			return errors.New("the disk " + name + " no longer exists")
		}
		reason := AttachBlock(name, request.Name, instances, true, request.Env.LimaVersion)
		if reason != "" {
			return errors.New("the disk " + name + " cannot be attached: " + reason)
		}
	}
	return nil
}
