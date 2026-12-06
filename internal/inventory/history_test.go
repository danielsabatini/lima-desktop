package inventory

import (
	"fmt"
	"testing"

	"lima-desktop/internal/lima"
)

// historyNames lists the instances of the operations, in order.
func historyNames(history []Operation) []string {
	var result []string
	for _, operation := range history {
		result = append(result, operation.InstanceName)
	}
	return result
}

// start reserves an operation without performing it.
func start(t *testing.T, tracker *Tracker, name string) {
	t.Helper()
	request := Request{Env: readyEnv(), Action: lima.ActionStart, Name: name}
	if _, err := tracker.Start(request); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryIsNewestFirstWithUniqueNumbers(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	h.perform(t, h.request(fake, lima.ActionStart))
	h.perform(t, h.request(fake, lima.ActionStop))
	start(t, h.tracker, "other")

	history := h.tracker.History()

	if len(history) != 3 {
		t.Fatalf("history = %+v", history)
	}
	if history[0].InstanceName != "other" || history[0].State != StateRequested {
		t.Errorf("newest = %+v", history[0])
	}
	// Earlier operations on the same instance are kept, with their results.
	if history[1].Action != lima.ActionStop || history[2].Action != lima.ActionStart ||
		history[2].State != StateSucceeded || history[2].Result == nil {
		t.Errorf("history = %+v", history)
	}
	if history[0].ID <= history[1].ID || history[1].ID <= history[2].ID {
		t.Errorf("numbers = %d, %d, %d", history[0].ID, history[1].ID, history[2].ID)
	}
}

func TestHistoryFollowsTheState(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)

	h.perform(t, h.request(fake, lima.ActionStart))

	if got := h.tracker.History()[0]; got.State != StateSucceeded || got.FinishedAt.IsZero() {
		t.Errorf("history = %+v", got)
	}
}

// Deleting an instance forgets its latest operation, not the history.
func TestHistorySurvivesForget(t *testing.T) {
	h, fake := newHarness(), deletingLima()
	h.perform(t, h.request(fake, lima.ActionDelete))

	h.tracker.Forget("dev")

	if got := h.tracker.History(); len(got) != 1 {
		t.Errorf("history = %+v", got)
	}
}

// The oldest finished operations leave first, and active ones never do.
func TestHistoryLimit(t *testing.T) {
	h, fake := newHarness(), newFakeLima(lima.StateStopped)
	start(t, h.tracker, "active")
	for i := range 60 {
		request := h.request(fake, lima.ActionStart)
		request.Name = fmt.Sprintf("done-%02d", i)
		execute, err := h.tracker.Start(request)
		if err != nil {
			t.Fatal(err)
		}
		// The instance does not exist, so the operation ends at once.
		execute(t.Context())
	}

	history := h.tracker.History()

	if len(history) != historyLimit {
		t.Fatalf("items = %d, want %d", len(history), historyLimit)
	}
	got := historyNames(history)
	if got[0] != "done-59" || got[historyLimit-2] != "done-11" || got[historyLimit-1] != "active" {
		t.Errorf("history = %v", got)
	}
}

// With more active operations than the limit, none of them is removed.
func TestHistoryKeepsEveryActiveOperation(t *testing.T) {
	h := newHarness()
	for i := range historyLimit + 5 {
		start(t, h.tracker, fmt.Sprintf("active-%02d", i))
	}

	if got := len(h.tracker.History()); got != historyLimit+5 {
		t.Errorf("items = %d", got)
	}
}

// The caller cannot change what the tracker remembers.
func TestHistoryIsACopy(t *testing.T) {
	h := newHarness()
	start(t, h.tracker, "dev")

	h.tracker.History()[0].InstanceName = "changed"

	if got := h.tracker.History()[0].InstanceName; got != "dev" {
		t.Errorf("name = %q", got)
	}
}
