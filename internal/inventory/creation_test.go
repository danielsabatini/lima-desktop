package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestCreationSpaceWarning(t *testing.T) {
	host := HostResources{FreeDiskGiB: 102}
	if warning := CreationSpaceWarning(100, 2<<30, host); warning != "" {
		t.Errorf("unexpected warning: %q", warning)
	}
	if warning := CreationSpaceWarning(100, 2<<30+1, host); warning !=
		"The disk (100 GiB) and the copy of the image (3 GiB) are larger than the free space (102 GiB)." {
		t.Errorf("warning = %q", warning)
	}
	if warning := CreationSpaceWarning(110, 0, host); warning != DiskWarning(110, host) {
		t.Errorf("no-image warning = %q", warning)
	}
	if warning := CreationSpaceWarning(100, 10<<30, HostResources{FreeDiskGiB: UnknownDisk}); warning != "" {
		t.Errorf("unknown disk warning = %q", warning)
	}
}

// creation requests the creation of an instance that run adds to Lima.
func (f *fakeLima) creation(name string, run func() error) Request {
	return Request{
		Env:    environment.Environment{Readiness: environment.Ready, LimaVersion: "v2.3.0"},
		Action: lima.ActionCreate, Name: name, List: f.list,
		Run: func(context.Context, lima.Action, string, lima.ProgressFunc) (lima.Diagnostic, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.ran = append(f.ran, "Create "+name)
			return lima.Diagnostic{}, run()
		},
	}
}

func (f *fakeLima) add(name string, state lima.State) {
	f.instances = append(f.instances, lima.Instance{Name: name, State: state})
}

func perform(t *testing.T, h *harness, request Request) Operation {
	t.Helper()
	execute, err := h.tracker.Start(request)
	if err != nil {
		t.Fatal(err)
	}
	execute(context.Background())
	operation, _ := h.tracker.Operation(request.Name)
	return operation
}

func TestCreationSucceedsWhenLimaListsTheInstance(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()
	request := fake.creation("new", func() error { fake.add("new", lima.StateStopped); return nil })

	operation := perform(t, h, request)

	if operation.State != StateSucceeded || !slices.Equal(fake.ran, []string{"Create new"}) {
		t.Errorf("operation = %+v, ran = %v", operation, fake.ran)
	}
}

func TestCreationIsNotAssumedFromTheExitCode(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()

	operation := perform(t, h, fake.creation("new", func() error { return nil }))

	if operation.State != StateUnconfirmed || !strings.Contains(operation.Result.Message, "does not report") {
		t.Errorf("operation = %+v %+v", operation, operation.Result)
	}
}

func TestCreationRefusesAnExistingName(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()

	operation := perform(t, h, fake.creation("dev", func() error { return nil }))

	if operation.State != StateDiscarded || len(fake.ran) != 0 ||
		!strings.Contains(operation.Result.Cause, "already exists") {
		t.Errorf("operation = %+v %+v, ran = %v", operation, operation.Result, fake.ran)
	}
}

func TestCreationNeedsAReadyEnvironmentAndAListing(t *testing.T) {
	for name, change := range map[string]func(*fakeLima, *Request){
		"not ready":      func(_ *fakeLima, r *Request) { r.Env.Readiness = environment.LimaMissing },
		"failed listing": func(f *fakeLima, _ *Request) { f.listErr = errDown },
	} {
		t.Run(name, func(t *testing.T) {
			fake, h := newFakeLima(lima.StateStopped), newHarness()
			request := fake.creation("new", func() error { return nil })
			change(fake, &request)

			if operation := perform(t, h, request); operation.State != StateDiscarded || len(fake.ran) != 0 {
				t.Errorf("operation = %+v, ran = %v", operation, fake.ran)
			}
		})
	}
}

func TestCreationFailureExplainsWhatIsLeft(t *testing.T) {
	failure := &lima.Error{Context: "create instance new", Cause: "download failed", SuggestedAction: "Check"}
	exists := &lima.Error{
		Context: "create instance new", Cause: `instance "new" already exists`, SuggestedAction: "Check",
	}
	for name, test := range map[string]struct {
		left    lima.State
		err     error
		suggest string
	}{
		"nothing":            {"", failure, "Check"},
		"stopped instance":   {lima.StateStopped, failure, "Delete the incomplete instance new before trying again"},
		"broken instance":    {lima.StateBroken, failure, "Remove the incomplete instance with: limactl delete --force new"},
		"someone else's one": {lima.StateStopped, exists, "Check"},
	} {
		t.Run(name, func(t *testing.T) {
			fake, h := newFakeLima(lima.StateStopped), newHarness()
			request := fake.creation("new", func() error {
				if test.left != "" {
					fake.add("new", test.left)
				}
				return test.err
			})

			operation := perform(t, h, request)

			if operation.State != StateFailed || operation.Result.SuggestedAction != test.suggest {
				t.Errorf("operation = %+v %+v", operation, operation.Result)
			}
		})
	}
}

func TestCreationHoldsTheNameButNotOthers(t *testing.T) {
	fake, h := newFakeLima(lima.StateStopped), newHarness()
	if _, err := h.tracker.Start(fake.creation("one", nil)); err != nil {
		t.Fatal(err)
	}

	if _, err := h.tracker.Start(fake.creation("one", nil)); !errors.Is(err, ErrOperationInProgress) {
		t.Errorf("second operation: %v", err)
	}
	if _, err := h.tracker.Start(fake.creation("two", nil)); err != nil {
		t.Errorf("another name: %v", err)
	}
}

func TestCreationMayTakeLonger(t *testing.T) {
	operation := Operation{Action: lima.ActionCreate, State: StateRunning}
	if operation.SlowThreshold() != 10*time.Minute {
		t.Errorf("SlowThreshold() = %v", operation.SlowThreshold())
	}
}

func TestHostResourcesFromTheComputer(t *testing.T) {
	got := NewHostResources(8, 31<<30+900<<20, true, 144<<30+1, true)
	if want := (HostResources{CPUs: 8, MemoryGiB: 31, FreeDiskGiB: 144}); got != want {
		t.Errorf("NewHostResources() = %+v, want %+v", got, want)
	}
	unknown := NewHostResources(0, 0, false, 0, false)
	if want := (HostResources{FreeDiskGiB: UnknownDisk}); unknown != want {
		t.Errorf("NewHostResources() = %+v, want %+v", unknown, want)
	}
}

func TestDefaultsRespectTheComputer(t *testing.T) {
	for name, test := range map[string]struct {
		host         HostResources
		cpus, memory int
	}{
		"large":   {HostResources{CPUs: 8, MemoryGiB: 31}, 4, 4},
		"small":   {HostResources{CPUs: 2, MemoryGiB: 4}, 2, 2},
		"tiny":    {HostResources{CPUs: 1, MemoryGiB: 1}, 1, 1},
		"unknown": {HostResources{}, 4, 4},
	} {
		got := Defaults(test.host)
		want := lima.CreateRequest{Template: "default", CPUs: test.cpus, MemoryGiB: test.memory, DiskGiB: 100}
		if got != want {
			t.Errorf("%s: Defaults() = %+v, want %+v", name, got, want)
		}
	}
}

func TestCheckName(t *testing.T) {
	instances := []lima.Instance{{Name: "dev"}}
	for name, test := range map[string]struct {
		name   string
		active bool
		want   string
	}{
		"free":      {"web", false, ""},
		"empty":     {"", false, ""},
		"invalid":   {"a b", false, "Use letters and numbers"},
		"existing":  {"dev", false, "An instance named dev already exists."},
		"busy name": {"web", true, "Another operation is in progress for this name."},
	} {
		got := CheckName(test.name, instances, test.active)
		if (test.want == "") != (got == "") || !strings.Contains(got, test.want) {
			t.Errorf("%s: CheckName() = %q, want %q", name, got, test.want)
		}
	}
}

func TestParseResources(t *testing.T) {
	host := HostResources{CPUs: 8, MemoryGiB: 31, FreeDiskGiB: 144}
	for name, test := range map[string]struct {
		cpus, memory, disk string
		host               HostResources
		problems           []string
	}{
		"limits":      {"8", "31", "5", host, nil},
		"minimum":     {"1", "1", "100000", host, nil},
		"unknown":     {"64", "512", "10", HostResources{}, nil},
		"above":       {"9", "32", "4", host, []string{"CPUs must be a whole number from 1 to 8.", "Memory must be a whole number of GiB from 1 to 31.", "Disk must be a whole number of GiB, 5 or more."}},
		"not numbers": {"0", "1.5", "", host, []string{"CPUs must", "Memory must", "Disk must"}},
		"unknown low": {"0", "x", "100001", HostResources{}, []string{"CPUs must be a whole number, 1 or more.", "Memory must be a whole number of GiB, 1 or more.", "Disk must"}},
	} {
		request, problems := ParseResources(test.cpus, test.memory, test.disk, test.host)
		if len(problems) != len(test.problems) {
			t.Errorf("%s: problems = %q", name, problems)
			continue
		}
		for i := range problems {
			if !strings.Contains(problems[i], test.problems[i]) {
				t.Errorf("%s: problem = %q, want %q", name, problems[i], test.problems[i])
			}
		}
		if test.problems == nil && (request.CPUs == 0 || request.MemoryGiB == 0 || request.DiskGiB == 0) {
			t.Errorf("%s: request = %+v", name, request)
		}
	}
}

func TestDiskWarning(t *testing.T) {
	if got := DiskWarning(145, HostResources{FreeDiskGiB: 144}); got != "The disk is larger than the free space (144 GiB)." {
		t.Errorf("DiskWarning() = %q", got)
	}
	for _, host := range []HostResources{{FreeDiskGiB: 145}, {FreeDiskGiB: UnknownDisk}} {
		if got := DiskWarning(145, host); got != "" {
			t.Errorf("DiskWarning(%+v) = %q", host, got)
		}
	}
}
