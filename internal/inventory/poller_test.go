package inventory

import (
	"context"
	"testing"
	"time"
)

func TestPollRunsOneCyclePerTick(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ticks := make(chan time.Time)
	cycles := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		Poll(ctx, ticks, func(ctx context.Context) {
			select {
			case cycles <- struct{}{}:
			case <-ctx.Done():
			}
		})
	}()

	// A tick offered right after a cycle may be discarded, so ticks are offered
	// until the expected number of cycles ran.
	for received := 0; received < 3; {
		select {
		case ticks <- time.Time{}:
		case <-cycles:
			received++
		case <-time.After(5 * time.Second):
			t.Fatalf("Poll() ran only %d cycles", received)
		}
	}
	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Poll() did not stop when the context was cancelled")
	}
}

// A tick that arrives while a cycle runs is dropped, so listings never pile up
// on a slow host.
func TestPollSkipsTicksDuringACycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	// Buffered like the channel of a time.Ticker.
	ticks := make(chan time.Time, 1)
	count := 0
	ticks <- time.Time{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		Poll(ctx, ticks, func(context.Context) {
			count++
			ticks <- time.Time{}
			if count == 3 {
				cancel()
			}
		})
	}()

	select {
	case <-done:
		t.Fatalf("Poll() ran %d cycles from ticks sent during a cycle", count)
	case <-time.After(200 * time.Millisecond):
	}
	if len(ticks) != 0 {
		t.Error("the tick sent during the cycle was not discarded")
	}
	cancel()
	<-done
	if count != 1 {
		t.Errorf("cycles = %d, want 1", count)
	}
}
