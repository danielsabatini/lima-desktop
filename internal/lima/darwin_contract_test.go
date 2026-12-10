package lima

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The fixtures in testdata/darwin are real outputs of limactl on macOS arm64
// (Lima 2.0.0 and 2.3.0, official archives), anonymized: the home folder, the
// guest user and the installation paths are generic. They hold one instance of
// each driver, created from an empty local image and never started.
var darwinContractVersions = []string{"v2.0.0", "v2.3.0"}

func darwinFixture(t *testing.T, version, name string) []byte {
	t.Helper()
	//nolint:gosec // G304: the parts of the path are constants of the tests.
	data, err := os.ReadFile(filepath.Join("testdata", "darwin", version, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestClientInfoDarwinContract(t *testing.T) {
	for _, version := range darwinContractVersions {
		t.Run(version, func(t *testing.T) {
			runner := &fakeRunner{result: Result{Stdout: darwinFixture(t, version, "info.json")}}

			info, err := Client{Runner: runner}.Info(context.Background())
			if err != nil {
				t.Fatalf("Info() error = %v", err)
			}

			// vz is the default driver on macOS; QEMU and krunkit are offered by
			// the same installation, and nothing here depends on QEMU being installed.
			want := Info{
				Version: version, LimaHome: "/Users/user/.lima", VMTypes: []string{"qemu", "vz", "krunkit"},
				HostOS: "darwin", HostArch: "aarch64",
			}
			if !reflect.DeepEqual(info, want) {
				t.Errorf("Info() = %+v, want %+v", info, want)
			}
			assertQuery(t, runner)
		})
	}
}

func TestClientListDarwinContract(t *testing.T) {
	for _, version := range darwinContractVersions {
		t.Run(version, func(t *testing.T) {
			instances, err := listWith(t, darwinFixture(t, version, "list.jsonl"))
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if len(instances) != 2 {
				t.Fatalf("instances = %d, want 2", len(instances))
			}

			byDriver := map[string]Instance{}
			for _, instance := range instances {
				byDriver[instance.VMType] = instance
			}
			for driver, name := range map[string]string{"vz": "vz-vm", "qemu": "qemu-vm"} {
				got, ok := byDriver[driver]
				if !ok {
					t.Fatalf("no instance with driver %q: %+v", driver, instances)
				}
				assertDarwinInstance(t, got, name, driver)
			}
		})
	}
}

// assertDarwinInstance checks an instance of the macOS fixtures.
func assertDarwinInstance(t *testing.T, got Instance, name, driver string) {
	t.Helper()
	if got.Name != name || got.State != StateStopped || got.Arch != "aarch64" || got.OS != "Linux" {
		t.Errorf("%s = %+v", driver, got)
	}
	if got.Dir != "/Users/user/.lima/"+name {
		t.Errorf("%s dir = %q", driver, got.Dir)
	}
	// Lima reports no graphical display unless the configuration asks for one.
	if got.Display != "none" || got.DisplayActive {
		t.Errorf("%s display = %q (active %t), want none", driver, got.Display, got.DisplayActive)
	}
	// Only QEMU has a serial socket; a stopped instance has none either way.
	if got.SerialConsole {
		t.Errorf("%s reports a serial console while stopped", driver)
	}
	resources := got.Resources
	if resources.CPUs == nil || *resources.CPUs != 1 || resources.Memory == nil || *resources.Memory != 512<<20 ||
		resources.Disk == nil || *resources.Disk != 1<<30 {
		t.Errorf("%s resources = %+v", driver, resources)
	}
	if !got.Access.Known || got.Access.User != "user" || got.Access.SSHAddress != "127.0.0.1" {
		t.Errorf("%s access = %+v", driver, got.Access)
	}
	if got.Protected || !got.MountsKnown {
		t.Errorf("%s = %+v", driver, got)
	}
	// Nothing outside the fixtures' anonymization may reach the application.
	if dump := strings.ToLower(got.Dir + got.Access.User + got.Access.SSHConfigFile); strings.Contains(dump, "dsfreitas") {
		t.Errorf("personal data decoded: %s", dump)
	}
}
