package ui

import (
	"context"
	"strconv"

	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	snapshotsReading     = "Reading…"
	snapshotsNone        = "None"
	snapshotsUnavailable = "Unavailable"
)

// snapshotCount is what is known about the snapshots of a stopped instance.
type snapshotCount struct {
	// generation tells the readings of a name apart: only the latest is kept.
	generation uint64
	reading    bool
	failed     bool
	count      int
}

// text is what the details panel shows.
func (c snapshotCount) text() string {
	switch {
	case c.reading:
		return snapshotsReading
	case c.failed:
		return snapshotsUnavailable
	case c.count == 0:
		return snapshotsNone
	default:
		return strconv.Itoa(c.count)
	}
}

// snapshotState owns the counts of the window. It is used on the interface
// goroutine only.
type snapshotState struct {
	counts map[string]snapshotCount
	// last is the instance selected when the counts were last shown.
	last string
	// generations numbers the readings.
	generations uint64
}

// forget drops what is known about an instance, so that it is read again.
func (s *snapshotState) forget(name string) {
	delete(s.counts, name)
}

// keepStopped drops the counts of instances that are gone or no longer stopped.
func (s *snapshotState) keepStopped(instances []lima.Instance) {
	for name := range s.counts {
		stopped := false
		for _, instance := range instances {
			if instance.Name == name && instance.State == lima.StateStopped {
				stopped = true
				break
			}
		}
		if !stopped {
			delete(s.counts, name)
		}
	}
}

// showSnapshotCount shows the snapshots of the selected instance and starts the
// reading that is missing. It runs at every update of the selection, and reads
// only when nothing is known: the automatic updates of the list never read.
func (w *Window) showSnapshotCount(instance lima.Instance) {
	state := &w.snapshotStatus
	if state.counts == nil {
		state.counts = map[string]snapshotCount{}
	}
	// Selecting an instance, even again, reads its snapshots anew.
	if state.last != instance.Name {
		state.last = instance.Name
		state.forget(instance.Name)
	}
	if instance.State != lima.StateStopped {
		w.details.showSnapshots(snapshotsHidden)
		w.highlightSnapshots(false)
		return
	}
	if _, known := state.counts[instance.Name]; !known {
		w.readSnapshotCount(instance.Name)
	}
	count := state.counts[instance.Name]
	w.details.showSnapshots(count.text())
	w.highlightSnapshots(!count.reading && !count.failed && count.count > 0)
}

// readSnapshotCount reads the snapshots away from the interface.
func (w *Window) readSnapshotCount(name string) {
	list := w.creator.snapshots.List
	if list == nil || w.list == nil {
		return
	}
	state := &w.snapshotStatus
	state.generations++
	generation := state.generations
	state.counts[name] = snapshotCount{generation: generation, reading: true}
	w.run(func(ctx context.Context) func() {
		tags, err := list(ctx, name)
		return func() { w.snapshotCountRead(name, generation, len(tags), err) }
	})
}

// snapshotCountRead stores a reading, unless a newer one replaced it or the
// instance is no longer stopped.
func (w *Window) snapshotCountRead(name string, generation uint64, count int, err error) {
	state := &w.snapshotStatus
	if current, ok := state.counts[name]; !ok || current.generation != generation {
		return
	}
	state.counts[name] = snapshotCount{generation: generation, count: count, failed: err != nil}
	w.refreshSnapshotCount(name)
}

// setSnapshotCount stores the snapshots that the dialog listed.
func (w *Window) setSnapshotCount(name string, count int, err error) {
	state := &w.snapshotStatus
	if state.counts == nil {
		return
	}
	if _, stopped := state.counts[name]; !stopped {
		return
	}
	state.generations++
	state.counts[name] = snapshotCount{generation: state.generations, count: count, failed: err != nil}
	w.refreshSnapshotCount(name)
}

// refreshSnapshotCount shows again what is known when name is the selection.
func (w *Window) refreshSnapshotCount(name string) {
	for i := range w.listing.instances {
		if instance := w.listing.instances[i]; instance.Name == name && w.listing.selected == name {
			w.showSnapshotCount(instance)
		}
	}
}

// highlightSnapshots gives the button the colour of the main action while the
// instance has snapshots.
func (w *Window) highlightSnapshots(on bool) {
	importance := widget.MediumImportance
	if on {
		importance = widget.HighImportance
	}
	if button := w.actions.snapshots; button.Importance != importance {
		button.Importance = importance
		button.Refresh()
	}
}
