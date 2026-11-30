package inventory

import (
	"context"
	"sync"
	"time"

	"lima-desktop/internal/lima"
)

// guestRetry is the wait before a guest that did not answer is asked again, for
// example because it is still booting.
const guestRetry = 10 * time.Second

// GuestFunc asks a guest for its system, normally lima.Client.GuestOS.
type GuestFunc func(ctx context.Context, name string) (string, error)

type guest struct {
	name        string
	nextAttempt time.Time
}

// Guests remembers, in memory, the system of the running instances. It is safe
// for concurrent use.
type Guests struct {
	now func() time.Time

	// mu protects known.
	mu    sync.Mutex
	known map[string]guest
}

// NewGuests returns an empty memory. now may be nil to use the system clock.
func NewGuests(now func() time.Time) *Guests {
	if now == nil {
		now = time.Now
	}
	return &Guests{now: now, known: map[string]guest{}}
}

// Targets returns the instances whose guest should be asked now: running Linux
// instances that can be managed, have no operation and are not yet known.
func (g *Guests) Targets(instances []lima.Instance, limaVersion string, busy func(name string) bool) []string {
	g.mu.Lock()
	defer g.mu.Unlock()

	var targets []string
	for _, instance := range instances {
		if instance.State != lima.StateRunning || instance.OS != "Linux" ||
			lima.ValidateName(instance.Name) != nil || instance.RequiresNewerLima(limaVersion) ||
			busy(instance.Name) {
			continue
		}
		if entry := g.known[instance.Name]; entry.name == "" && !g.now().Before(entry.nextAttempt) {
			targets = append(targets, instance.Name)
		}
	}
	return targets
}

// Record keeps the answer of a guest, or delays the next attempt after a failure.
func (g *Guests) Record(name, system string, err error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if err != nil {
		g.known[name] = guest{nextAttempt: g.now().Add(guestRetry)}
		return
	}
	g.known[name] = guest{name: system}
}

// Observe forgets the instances that are no longer running.
func (g *Guests) Observe(instances []lima.Instance) {
	running := map[string]bool{}
	for _, instance := range instances {
		running[instance.Name] = instance.State == lima.StateRunning
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	for name := range g.known {
		if !running[name] {
			delete(g.known, name)
		}
	}
}

// Forget discards what is known about an instance, for example before it is
// restarted.
func (g *Guests) Forget(name string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.known, name)
}

// Name returns the system of an instance, or "" if it is unknown.
func (g *Guests) Name(name string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.known[name].name
}
