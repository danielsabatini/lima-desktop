package inventory

import (
	"errors"
	"slices"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

// fakeClock is a time source moved by the test.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) advance(d time.Duration) { c.now = c.now.Add(d) }

func newTestStore() (*Store, *fakeClock) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	return NewStore(clock.Now), clock
}

func instances(names ...string) []lima.Instance {
	list := make([]lima.Instance, len(names))
	for i, name := range names {
		list[i] = lima.Instance{Name: name, State: lima.StateStopped}
	}
	return list
}

func names(list []lima.Instance) []string {
	result := make([]string, len(list))
	for i, instance := range list {
		result[i] = instance.Name
	}
	return result
}

func succeed(store *Store, list ...string) bool {
	observation := store.Begin()
	observation.Instances = instances(list...)
	return store.Apply(observation)
}

func fail(store *Store, err error) bool {
	observation := store.Begin()
	observation.Err = err
	return store.Apply(observation)
}

func TestStoreBeforeAnyObservation(t *testing.T) {
	store, _ := newTestStore()

	snapshot := store.Snapshot()

	if snapshot.Loaded || snapshot.Outdated || snapshot.Err != nil || len(snapshot.Instances) != 0 {
		t.Errorf("Snapshot() = %+v", snapshot)
	}
	if got := store.Presence("a"); got != PresenceUnknown {
		t.Errorf("Presence() = %q", got)
	}
}

func TestStoreSequenceGrows(t *testing.T) {
	store, clock := newTestStore()

	first, second := store.Begin(), store.Begin()

	if first.Sequence >= second.Sequence || !first.StartedAt.Equal(clock.now) {
		t.Errorf("Begin() = %+v then %+v", first, second)
	}
}

func TestStoreSortsByNameIgnoringCase(t *testing.T) {
	store, _ := newTestStore()

	succeed(store, "beta", "Alpha", "alpha", "Charlie")

	got := names(store.Snapshot().Instances)
	if want := []string{"Alpha", "alpha", "beta", "Charlie"}; !slices.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestStoreDiscardsObsoleteResults(t *testing.T) {
	store, _ := newTestStore()
	older := store.Begin()
	newer := store.Begin()
	newer.Instances = instances("new")
	older.Instances = instances("old")

	if !store.Apply(newer) {
		t.Fatal("Apply(newer) = false")
	}
	if store.Apply(older) {
		t.Error("Apply(older) = true, want it discarded")
	}
	if store.Apply(newer) {
		t.Error("Apply() accepted the same observation twice")
	}
	if got := names(store.Snapshot().Instances); !slices.Equal(got, []string{"new"}) {
		t.Errorf("names = %v", got)
	}

	// An obsolete failure must not mark fresh data as outdated either.
	stale := Observation{Sequence: older.Sequence, Err: errors.New("late")}
	if store.Apply(stale) || store.Snapshot().Err != nil {
		t.Error("an obsolete failure was applied")
	}
}

func TestStoreFailureKeepsTheInventory(t *testing.T) {
	store, _ := newTestStore()
	succeed(store, "a")
	failure := errors.New("boom")

	fail(store, failure)

	snapshot := store.Snapshot()
	if !snapshot.Loaded || !snapshot.Outdated || !errors.Is(snapshot.Err, failure) {
		t.Errorf("Snapshot() = %+v", snapshot)
	}
	if got := names(snapshot.Instances); !slices.Equal(got, []string{"a"}) {
		t.Errorf("names = %v, want the previous inventory", got)
	}
	// A failed observation never proves that an instance is gone.
	for _, name := range []string{"a", "b"} {
		if got := store.Presence(name); got != PresenceUnknown {
			t.Errorf("Presence(%q) = %q, want Unknown", name, got)
		}
	}

	succeed(store, "b")
	if store.Presence("a") != PresenceAbsent || store.Presence("b") != PresencePresent {
		t.Error("presence was not recovered after a success")
	}
	if recovered := store.Snapshot(); recovered.Outdated || recovered.Err != nil {
		t.Errorf("Snapshot() = %+v", recovered)
	}
}

func TestStoreFailureWithoutDataIsNotAnEmptyInventory(t *testing.T) {
	store, _ := newTestStore()

	fail(store, errors.New("boom"))

	snapshot := store.Snapshot()
	if snapshot.Loaded || snapshot.Outdated || snapshot.Err == nil {
		t.Errorf("Snapshot() = %+v", snapshot)
	}
}

func TestStoreBecomesOutdated(t *testing.T) {
	store, clock := newTestStore()
	succeed(store, "a")

	clock.advance(10*time.Second - time.Millisecond)
	if store.Snapshot().Outdated {
		t.Error("Outdated before 10 seconds")
	}
	clock.advance(time.Millisecond)
	if !store.Snapshot().Outdated {
		t.Error("not Outdated after 10 seconds")
	}
}

func TestStoreReturnsCopies(t *testing.T) {
	store, _ := newTestStore()
	original := instances("a", "b")
	observation := store.Begin()
	observation.Instances = original
	store.Apply(observation)

	original[0].Name = "changed"
	store.Snapshot().Instances[1].Name = "changed"

	if got := names(store.Snapshot().Instances); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("names = %v", got)
	}
}

func TestObservationOutcome(t *testing.T) {
	if (Observation{}).Outcome() != OutcomeSucceeded {
		t.Error("Outcome() of a success")
	}
	if (Observation{Err: errors.New("x")}).Outcome() != OutcomeFailed {
		t.Error("Outcome() of a failure")
	}
}
