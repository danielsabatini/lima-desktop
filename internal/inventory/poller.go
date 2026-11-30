package inventory

import (
	"context"
	"time"
)

// PollInterval is the time between two automatic listings. With the duration of
// a listing it keeps external changes visible within 5 seconds (SC-006).
const PollInterval = 2 * time.Second

// Poll runs cycle at each tick until ctx is cancelled. Cycles never overlap: a
// tick that arrives during one is discarded.
func Poll(ctx context.Context, ticks <-chan time.Time, cycle func(context.Context)) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
		}
		cycle(ctx)
		select {
		case <-ticks:
		default:
		}
	}
}
