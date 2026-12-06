package inventory

import (
	"context"
	"strconv"
	"testing"
	"time"

	"lima-desktop/internal/lima"
)

// reporting runs a start that reports steps, a second apart.
func reporting(t *testing.T, h *harness, fake *fakeLima, err error, steps ...lima.Step) Operation {
	t.Helper()
	request := h.request(fake, lima.ActionStart)
	request.Run = func(
		ctx context.Context, action lima.Action, name string, progress lima.ProgressFunc,
	) (lima.Diagnostic, error) {
		for _, step := range steps {
			progress(step)
			h.clock.advance(time.Second)
		}
		if err != nil {
			return lima.Diagnostic{}, err
		}
		return fake.run(ctx, action, name, nil)
	}
	return perform(t, h, request)
}

func TestStepsAreRecordedInOrder(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()

	operation := reporting(t, h, fake, nil,
		lima.Step{Key: "file image", Text: "Preparing"},
		lima.Step{Key: "file image", Text: "Downloading"},
		lima.Step{Key: "file image", Text: "Downloading"},
		lima.Step{Key: "boot", Text: "Booting"},
	)

	if len(operation.Steps) != 2 {
		t.Fatalf("steps = %+v", operation.Steps)
	}
	first, second := operation.Steps[0], operation.Steps[1]
	if first.Text != "Downloading" || first.FinishedAt.Sub(first.StartedAt) != 3*time.Second {
		t.Errorf("first = %+v", first)
	}
	if second.Text != "Booting" || !second.FinishedAt.Equal(operation.FinishedAt) {
		t.Errorf("second = %+v", second)
	}
	if history := h.tracker.History(); len(history) != 1 || len(history[0].Steps) != 2 {
		t.Errorf("history = %+v", history)
	}
}

func TestStepsOfAFailureAreKept(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()

	operation := reporting(t, h, fake, errDown, lima.Step{Key: "boot", Text: "Booting"})

	if operation.State != StateFailed || len(operation.Steps) != 1 || operation.Steps[0].FinishedAt.IsZero() {
		t.Errorf("operation = %+v", operation)
	}
}

func TestStepsAreLimited(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()
	var many []lima.Step
	for i := range stepLimit + 5 {
		many = append(many, lima.Step{Key: strconv.Itoa(i), Text: strconv.Itoa(i)})
	}

	operation := reporting(t, h, fake, nil, many...)

	if len(operation.Steps) != stepLimit || operation.Steps[0].Text != "5" {
		t.Errorf("steps = %d, first = %+v", len(operation.Steps), operation.Steps[0])
	}
}

func TestLateStepsAreIgnoredAndCopiesDoNotChange(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()
	var late lima.ProgressFunc
	var during Operation
	request := h.request(fake, lima.ActionStart)
	request.Run = func(
		ctx context.Context, action lima.Action, name string, progress lima.ProgressFunc,
	) (lima.Diagnostic, error) {
		late = progress
		progress(lima.Step{Key: "boot", Text: "Booting"})
		during, _ = h.tracker.Operation(name)
		progress(lima.Step{Key: "boot", Text: "Still booting"})
		return fake.run(ctx, action, name, nil)
	}
	perform(t, h, request)

	late(lima.Step{Key: "other", Text: "Late"})

	if during.Steps[0].Text != "Booting" {
		t.Errorf("a copy changed: %+v", during.Steps)
	}
	if operation, _ := h.tracker.Operation("dev"); len(operation.Steps) != 1 {
		t.Errorf("steps = %+v", operation.Steps)
	}
}
