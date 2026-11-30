package inventory

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	"lima-desktop/internal/lima"
)

// outdatedAfter is how long a successful listing stays current.
const outdatedAfter = 10 * time.Second

// Outcome tells whether an observation succeeded.
type Outcome string

// Possible values of Outcome.
const (
	OutcomeSucceeded Outcome = "Succeeded"
	OutcomeFailed    Outcome = "Failed"
)

// Presence tells whether an instance exists.
type Presence string

// Possible values of Presence. A failed observation leads to PresenceUnknown,
// never to PresenceAbsent.
const (
	PresencePresent Presence = "Present"
	PresenceAbsent  Presence = "Absent"
	PresenceUnknown Presence = "Unknown"
)

// Observation is the result of one listing.
type Observation struct {
	// Sequence grows with each listing started.
	Sequence  uint64
	StartedAt time.Time
	Instances []lima.Instance
	Err       error
}

// Outcome derives from Err.
func (o Observation) Outcome() Outcome {
	if o.Err != nil {
		return OutcomeFailed
	}
	return OutcomeSucceeded
}

// Snapshot is a consistent copy of the store.
type Snapshot struct {
	// Instances are sorted by name, ignoring case.
	Instances []lima.Instance
	// Loaded reports that at least one listing succeeded, so an empty Instances
	// really means that there are none.
	Loaded bool
	// Err is the failure of the latest listing applied.
	Err error
	// Outdated reports that Instances may no longer match Lima.
	Outdated bool
}

// Store holds the observed inventory. It is safe for concurrent use.
type Store struct {
	now func() time.Time

	// mu protects the fields below.
	mu          sync.Mutex
	started     uint64
	applied     uint64
	instances   []lima.Instance
	loaded      bool
	lastSuccess time.Time
	err         error
}

// NewStore returns an empty store. now may be nil to use the system clock.
func NewStore(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now}
}

// Begin registers the start of a listing and returns its observation, to be
// completed with the result and given to Apply.
func (s *Store) Begin() Observation {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started++
	return Observation{Sequence: s.started, StartedAt: s.now()}
}

// Apply records an observation. A result older than one already applied is
// discarded and Apply returns false.
func (s *Store) Apply(observation Observation) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if observation.Sequence <= s.applied {
		return false
	}
	s.applied = observation.Sequence
	s.err = observation.Err
	if observation.Outcome() == OutcomeFailed {
		// The previous inventory is kept.
		return true
	}
	s.instances = slices.Clone(observation.Instances)
	slices.SortFunc(s.instances, compareByName)
	s.loaded = true
	s.lastSuccess = s.now()
	return true
}

func compareByName(a, b lima.Instance) int {
	return cmp.Or(
		cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
		cmp.Compare(a.Name, b.Name),
	)
}

// Snapshot returns the current inventory.
func (s *Store) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	return Snapshot{
		Instances: slices.Clone(s.instances),
		Loaded:    s.loaded,
		Err:       s.err,
		Outdated:  s.loaded && (s.err != nil || s.now().Sub(s.lastSuccess) >= outdatedAfter),
	}
}

// Presence tells whether the named instance exists, according to the latest
// observation.
func (s *Store) Presence(name string) Presence {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.loaded || s.err != nil {
		return PresenceUnknown
	}
	if slices.ContainsFunc(s.instances, func(i lima.Instance) bool { return i.Name == name }) {
		return PresencePresent
	}
	return PresenceAbsent
}
