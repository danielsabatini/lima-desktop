package inventory

import (
	"context"
	"strings"
	"testing"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

func TestDiskNameRisky(t *testing.T) {
	eleven, twelve := strings.Repeat("a", 11), strings.Repeat("a", 12)
	for _, version := range []string{"2.0.0", "v2.2.1", "2.3.0-beta.0", "", "garbage"} {
		if DiskNameRisky(eleven, version) || !DiskNameRisky(twelve, version) {
			t.Errorf("version %q: 11 = %t, 12 = %t", version,
				DiskNameRisky(eleven, version), DiskNameRisky(twelve, version))
		}
	}
	for _, version := range []string{"2.3.0", "v2.3.0", "2.4.1"} {
		if DiskNameRisky(strings.Repeat("a", 76), version) {
			t.Errorf("version %q refuses a long name", version)
		}
	}
}

func TestCheckDiskNameLimitsOldLima(t *testing.T) {
	long := "longdiskname1"
	if got := CheckDiskName(long, nil, "2.0.0"); got != longDiskName {
		t.Errorf("2.0.0: %q", got)
	}
	if got := CheckDiskName(long, nil, "2.3.0"); got != "" {
		t.Errorf("2.3.0: %q", got)
	}
}

func knownInstance(name string, disks ...string) lima.Instance {
	return lima.Instance{
		Name: name, State: lima.StateStopped, AdditionalDisksKnown: true, AdditionalDisks: attached(disks...),
	}
}

func TestAttachBlock(t *testing.T) {
	free := []lima.Instance{knownInstance("vm", "mine"), knownInstance("other")}
	taken := []lima.Instance{knownInstance("vm"), knownInstance("b", "data"), knownInstance("a", "data")}
	unknown := []lima.Instance{knownInstance("vm"), {Name: "broken", State: lima.StateBroken}}
	for name, test := range map[string]struct {
		disk      string
		instances []lima.Instance
		known     bool
		version   string
		want      string
	}{
		"free":                 {"data", free, true, "2.3.0", ""},
		"attached elsewhere":   {"data", taken, true, "2.3.0", "attached to a, b"},
		"own disk is not else": {"mine", free, true, "2.3.0", ""},
		"unknown instance":     {"data", unknown, true, "2.3.0", "may be attached to broken"},
		"instances unread":     {"data", free, false, "2.3.0", "the instances could not be read"},
		"long name":            {"longdiskname1", free, true, "2.2.0", "name too long for Lima before 2.3.0"},
	} {
		if got := AttachBlock(test.disk, "vm", test.instances, test.known, test.version); got != test.want {
			t.Errorf("%s: %q, want %q", name, got, test.want)
		}
	}
}

func TestAttachedElsewhere(t *testing.T) {
	instances := []lima.Instance{knownInstance("vm", "data"), knownInstance("z", "data"), knownInstance("b", "data")}
	if got := AttachedElsewhere("data", "vm", instances); strings.Join(got, ",") != "b,z" {
		t.Errorf("AttachedElsewhere() = %v", got)
	}
}

func attachRequest(h *harness, fake *fakeLima, version string, disk string) Request {
	request := h.request(fake, lima.ActionEdit)
	request.Env = environment.Environment{Readiness: environment.Ready, LimaVersion: version}
	request.Disks = func(context.Context) ([]lima.Disk, error) { return []lima.Disk{{Name: disk}}, nil }
	request.RequireDisks = []string{disk}
	request.Confirm = func(lima.Instance, bool) bool { return true }
	return request
}

// The listing taken before the command decides, not what the dialog showed.
func TestAttachIsRevalidated(t *testing.T) {
	for name, test := range map[string]struct {
		other   lima.Instance
		version string
		disk    string
		want    string
	}{
		"taken meanwhile": {knownInstance("b", "data"), "2.3.0", "data", "attached to b"},
		"unknown":         {lima.Instance{Name: "b"}, "2.3.0", "data", "may be attached to b"},
		"long name":       {knownInstance("b"), "2.0.0", "longdiskname1", "too long"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness()
			fake := newFakeLima(lima.StateStopped)
			fake.instances = []lima.Instance{knownInstance("dev"), test.other}

			got := h.perform(t, attachRequest(h, fake, test.version, test.disk))

			if got.State != StateDiscarded || len(fake.ran) != 0 || !strings.Contains(got.Result.Message, test.want) {
				t.Errorf("state = %s, message = %q, ran = %v", got.State, got.Result.Message, fake.ran)
			}
		})
	}
}

// Two edits must not attach the same disk at the same time.
func TestTwoEditsCannotAttachTheSameDisk(t *testing.T) {
	h := newHarness()
	fake := newFakeLima(lima.StateStopped)
	fake.instances = []lima.Instance{knownInstance("dev"), knownInstance("b")}
	fake.effect = func(*lima.Instance, lima.Action) {}
	first := attachRequest(h, fake, "2.3.0", "data")
	if _, err := h.tracker.Start(first); err != nil {
		t.Fatal(err)
	}
	second := attachRequest(h, fake, "2.3.0", "data")
	second.Name = "b"
	execute, err := h.tracker.Start(second)
	if err != nil {
		t.Fatal(err)
	}
	execute(context.Background())

	got, _ := h.tracker.Operation("b")
	if got.State != StateDiscarded || len(fake.ran) != 0 ||
		!strings.Contains(got.Result.Message, "another operation is attaching") {
		t.Errorf("state = %s, message = %q, ran = %v", got.State, got.Result.Message, fake.ran)
	}
}

func TestCloneNeedsAnInstanceWithoutAdditionalDisks(t *testing.T) {
	for name, test := range map[string]struct {
		instance lima.Instance
		want     string
	}{
		"none":    {knownInstance("dev"), ""},
		"disks":   {knownInstance("dev", "data"), CloneDisksReason},
		"unknown": {lima.Instance{Name: "dev", State: lima.StateStopped}, CloneDisksUnknownReason},
	} {
		old := environment.Environment{Readiness: environment.Ready, LimaVersion: "v2.2.1"}
		got := CheckAction(old, test.instance, "", lima.ActionClone)
		if got.Reason != test.want || got.Allowed != (test.want == "") {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
