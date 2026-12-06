package lima

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestListDecodesAccessFieldsWithoutPrivateKey(t *testing.T) {
	line := `{"name":"dev","status":"Running","dir":"/home/ana/.lima/dev","vmType":"qemu","arch":"x86_64",` +
		`"hostname":"lima-dev","sshAddress":"127.0.0.1","sshLocalPort":44585,` +
		`"sshConfigFile":"/home/ana/.lima/dev/ssh.config","IdentityFile":["/home/ana/.lima/_config/user"],` +
		`"config":{"os":"Linux","user":{"name":"ana"},"ssh":{"loadDotSSHPubKeys":true}}}`
	instances, err := listWith(t, []byte(line+"\n"))
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	got := instances[0].Access
	want := Access{
		User:              "ana",
		Hostname:          "lima-dev",
		SSHAddress:        "127.0.0.1",
		SSHLocalPort:      44585,
		SSHConfigFile:     "/home/ana/.lima/dev/ssh.config",
		LoadDotSSHPubKeys: true,
		Known:             true,
	}
	if got != want {
		t.Errorf("Access = %+v, want %+v", got, want)
	}
}

func TestListOutOfRangePortIsIgnored(t *testing.T) {
	line := `{"name":"dev","status":"Running","vmType":"qemu","sshAddress":"127.0.0.1","sshLocalPort":70000,"config":{"os":"Linux"}}`
	instances, err := listWith(t, []byte(line+"\n"))
	if err != nil || len(instances) != 1 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	if instances[0].Access.SSHLocalPort != 0 {
		t.Errorf("SSHLocalPort = %d, want 0", instances[0].Access.SSHLocalPort)
	}
}

func TestSSHCommand(t *testing.T) {
	cfg, err := filepath.Abs("user/.lima/dev/ssh.config")
	if err != nil {
		t.Fatal(err)
	}
	inst := Instance{
		Name: "dev",
		Access: Access{
			Hostname:      "lima-dev",
			SSHConfigFile: cfg,
		},
	}
	got, ok := SSHCommand(inst)
	if !ok || got != "ssh -F "+cfg+" lima-dev" {
		t.Errorf("SSHCommand() = (%q, %t)", got, ok)
	}

	spaced, err := filepath.Abs("o'neil dir/dev/ssh.config")
	if err != nil {
		t.Fatal(err)
	}
	got, ok = SSHCommand(Instance{
		Name:   "dev",
		Access: Access{Hostname: "lima-dev", SSHConfigFile: spaced},
	})
	if !ok || !strings.Contains(got, "ssh -F '") {
		t.Errorf("quoted SSHCommand() = (%q, %t)", got, ok)
	}

	for name, bad := range map[string]Instance{
		"missing hostname": {Name: "dev", Access: Access{SSHConfigFile: cfg}},
		"flag hostname":    {Name: "dev", Access: Access{Hostname: "-oProxyCommand=x", SSHConfigFile: cfg}},
		"relative config":  {Name: "dev", Access: Access{Hostname: "lima-dev", SSHConfigFile: "ssh.config"}},
		"newline config":   {Name: "dev", Access: Access{Hostname: "lima-dev", SSHConfigFile: "/tmp/a\nb/ssh.config"}},
		"unsafe name":      {Name: "bad name", Access: Access{Hostname: "lima-dev", SSHConfigFile: cfg}},
	} {
		if cmd, ok := SSHCommand(bad); ok || cmd != "" {
			t.Errorf("%s: got (%q, %t)", name, cmd, ok)
		}
	}
}
