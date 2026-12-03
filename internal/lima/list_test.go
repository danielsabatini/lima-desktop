package lima

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func listWith(t *testing.T, stdout []byte) ([]Instance, error) {
	t.Helper()
	runner := &fakeRunner{result: Result{Stdout: stdout}}
	client := Client{Runner: runner, Redactor: NewRedactor("/home/ana", "")}
	instances, err := client.List(context.Background())
	command := runner.commands[0]
	if !slices.Equal(command.Args, []string{"list", "--json"}) || command.StdoutLimit != 16<<20 {
		t.Errorf("command = %+v", command)
	}
	return instances, err
}

func TestClientListContract(t *testing.T) {
	for _, version := range contractVersions {
		t.Run(version, func(t *testing.T) {
			instances, err := listWith(t, fixture(t, version, "list.jsonl"))
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			assertStoppedInstance(t, instances[0])
			// Nothing sensitive from the configuration may reach the application.
			if dump := fmt.Sprintf("%+v", instances); strings.Contains(dump, "FIXTURE-SECRET") ||
				strings.Contains(dump, "_config") {
				t.Errorf("sensitive data decoded: %s", dump)
			}
		})
	}
}

// assertStoppedInstance checks the first instance of the fixtures.
func assertStoppedInstance(t *testing.T, got Instance) {
	t.Helper()
	// Resources and default SSH port differ between fixtures.
	resources := got.Resources
	got.Resources = Resources{}
	got.Access.SSHLocalPort = 0
	want := Instance{
		Name: "default", State: StateStopped, Dir: "/home/user/.lima/default",
		VMType: "qemu", Arch: "x86_64", OS: "Linux", MinimumLimaVersion: "2.0.0", MountsKnown: true,
		AdditionalDisksKnown: true,
		Access: Access{
			Hostname:      "lima-default",
			SSHAddress:    "127.0.0.1",
			SSHConfigFile: "/home/user/.lima/default/ssh.config",
			Known:         true,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("instance = %+v, want %+v", got, want)
	}
	if resources.CPUs == nil || resources.Memory == nil || resources.Disk == nil || *resources.Memory <= 0 {
		t.Errorf("resources = %+v", resources)
	}
}

func TestClientListProtectedInstance(t *testing.T) {
	instances, err := listWith(t, fixture(t, "v2.0.0", "list.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(instances) != 2 || !instances[1].Protected {
		t.Errorf("instances = %+v, want the second one protected", instances)
	}
}

func TestClientListWithoutInstances(t *testing.T) {
	for _, output := range []string{"", "\n  \n"} {
		instances, err := listWith(t, []byte(output))
		if err != nil || len(instances) != 0 {
			t.Errorf("List(%q) = (%v, %v)", output, instances, err)
		}
	}
}

// One bad line fails the whole listing, so no instance looks deleted.
func TestClientListRejectsInvalidOutput(t *testing.T) {
	for name, output := range map[string]string{
		"invalid line":         "{\"name\":\"a\"}\nnot json\n",
		"truncated line":       "{\"name\":\"a\"}\n{\"name\":",
		"line without a name":  `{"status":"Running"}`,
		"null line":            "null",
		"wrong type of memory": `{"name":"a","memory":"8GiB"}`,
	} {
		t.Run(name, func(t *testing.T) {
			instances, err := listWith(t, []byte(output))

			var structured *Error
			if !errors.As(err, &structured) || instances != nil {
				t.Errorf("List() = (%v, %v), want only an error", instances, err)
			}
		})
	}
}

func TestClientListUnavailableValuesDifferFromZero(t *testing.T) {
	instances, err := listWith(t, []byte(`{"name":"a","memory":null,"disk":0}`))
	if err != nil {
		t.Fatal(err)
	}
	resources := instances[0].Resources
	if resources.CPUs != nil || resources.Memory != nil {
		t.Errorf("resources = %+v, want CPUs and memory unavailable", resources)
	}
	if resources.Disk == nil || *resources.Disk != 0 {
		t.Errorf("disk = %v, want the reported zero", resources.Disk)
	}
}

func TestClientListRedactsErrorsAndMessage(t *testing.T) {
	instances, err := listWith(t, []byte(
		`{"name":"a","status":"Broken","message":"see /home/ana/x","errors":["key /home/ana/.lima/_config/user"]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := instances[0]
	if got.Message != "see ~/x" || !slices.Equal(got.Errors, []string{"key [redacted]"}) {
		t.Errorf("instance = %+v", got)
	}
	if got.State != StateBroken {
		t.Errorf("state = %q", got.State)
	}
}

func TestParseState(t *testing.T) {
	tests := []struct {
		status    string
		want      State
		anomalous bool
	}{
		{status: "Running", want: StateRunning},
		{status: "Stopped", want: StateStopped},
		{status: "Installing", want: StateInstalling},
		{status: "Broken", want: StateBroken, anomalous: true},
		{status: "Uninitialized", want: StateUninitialized, anomalous: true},
		{status: "", want: StateUnknown, anomalous: true},
		{status: "SomethingNew", want: StateUnknown, anomalous: true},
	}

	for _, tt := range tests {
		t.Run(string(tt.want)+" from "+tt.status, func(t *testing.T) {
			got := ParseState(tt.status)

			if got != tt.want || got.Anomalous() != tt.anomalous {
				t.Errorf("ParseState(%q) = %q (anomalous %t)", tt.status, got, got.Anomalous())
			}
		})
	}
}

func TestInstanceRequiresNewerLima(t *testing.T) {
	tests := []struct {
		minimum   string
		installed string
		want      bool
	}{
		{minimum: "", installed: "v2.0.0"},
		{minimum: "2.0.0", installed: "v2.0.0"},
		{minimum: "2.4.0", installed: "v2.3.0", want: true},
		{minimum: "not a version", installed: "v2.3.0", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.minimum+" on "+tt.installed, func(t *testing.T) {
			instance := Instance{MinimumLimaVersion: tt.minimum}

			if got := instance.RequiresNewerLima(tt.installed); got != tt.want {
				t.Errorf("RequiresNewerLima() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestClientListDecodesAdditionalDisks(t *testing.T) {
	// The short form of the YAML ("- name") is reported by Lima as an object.
	line := `{"name":"vm","status":"Stopped","config":{"os":"Linux","additionalDisks":[` +
		`{"name":"data1"},{"name":"data2","format":false,"fsType":"xfs","mountPoint":"/srv/data"},` +
		`{"name":"raw","mount":false},{"name":"on","mount":true}]}}` + "\n" +
		`{"name":"bare","status":"Stopped","config":{"os":"Linux"}}` + "\n" +
		`{"name":"unknown","status":"Broken"}` + "\n"
	instances, err := listWith(t, []byte(line))
	if err != nil {
		t.Fatal(err)
	}
	// "mount" is absent before Lima 2.3.0 and by default: the disk is mounted.
	want := []AdditionalDisk{
		{Name: "data1"}, {Name: "data2", MountPoint: "/srv/data"}, {Name: "raw", NotMounted: true}, {Name: "on"},
	}
	if !reflect.DeepEqual(instances[0].AdditionalDisks, want) || !instances[0].AdditionalDisksKnown {
		t.Errorf("disks = %+v", instances[0])
	}
	// No disks is different from a configuration that was not reported.
	if len(instances[1].AdditionalDisks) != 0 || !instances[1].AdditionalDisksKnown {
		t.Errorf("bare = %+v", instances[1])
	}
	if instances[2].AdditionalDisksKnown {
		t.Errorf("unknown = %+v", instances[2])
	}
}
