package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

func TestClientEditArguments(t *testing.T) {
	for name, test := range map[string]struct {
		request EditRequest
		want    []string
		command string
	}{
		"resources only": {
			EditRequest{Name: "dev", CPUs: intPtr(4), MemoryGiB: intPtr(8), DiskGiB: intPtr(40)},
			[]string{"edit", "--cpus=4", "--memory=8", "--disk=40", "--", "dev"},
			"limactl edit --cpus=4 --memory=8 --disk=40 dev",
		},
		"enable home sharing": {
			EditRequest{Name: "dev", ShareHome: boolPtr(true), Home: "/home/ana"},
			[]string{"edit", "--mount-only=/home/ana", "--", "dev"},
			"limactl edit --mount-only=/home/ana dev",
		},
		"disable sharing": {
			EditRequest{Name: "dev", CPUs: intPtr(2), ShareHome: boolPtr(false)},
			[]string{"edit", "--cpus=2", "--mount-none", "--", "dev"},
			"limactl edit --cpus=2 --mount-none dev",
		},
		"display on": {
			EditRequest{Name: "dev", Display: "vnc"},
			[]string{"edit", "--set", `.video.display="vnc"`, "--", "dev"},
			`limactl edit --set '.video.display="vnc"' dev`,
		},
		"display on for vz": {
			EditRequest{Name: "dev", Display: "vz"},
			[]string{"edit", "--set", `.video.display="vz"`, "--", "dev"},
			`limactl edit --set '.video.display="vz"' dev`,
		},
		"display off with resources": {
			EditRequest{Name: "dev", CPUs: intPtr(2), Display: "none"},
			[]string{"edit", "--cpus=2", "--set", `.video.display="none"`, "--", "dev"},
			`limactl edit --cpus=2 --set '.video.display="none"' dev`,
		},
		"rename with display": {
			EditRequest{Name: "dev", NewName: "staging", Display: "vnc"},
			[]string{"rename", "--set", `.video.display="vnc"`, "--", "dev", "staging"},
			`limactl rename --set '.video.display="vnc"' dev staging`,
		},
		"attach disk": {
			EditRequest{Name: "dev", AttachDisks: []string{"data"}},
			[]string{"edit", "--set", `.additionalDisks = (.additionalDisks // []) + [{"name": "data"}]`, "--", "dev"},
			`limactl edit --set '.additionalDisks = (.additionalDisks // []) + [{"name": "data"}]' dev`,
		},
		"detach disk": {
			EditRequest{Name: "dev", DetachDisks: []string{"old"}},
			[]string{"edit", "--set", `del(.additionalDisks[] | select(. == "old" or .name == "old"))`, "--", "dev"},
			`limactl edit --set 'del(.additionalDisks[] | select(. == "old" or .name == "old"))' dev`,
		},
		"attach and detach with rename": {
			EditRequest{Name: "dev", NewName: "staging", AttachDisks: []string{"a", "b"}, DetachDisks: []string{"c"}},
			[]string{
				"rename",
				"--set", `.additionalDisks = (.additionalDisks // []) + [{"name": "a"}]`,
				"--set", `.additionalDisks = (.additionalDisks // []) + [{"name": "b"}]`,
				"--set", `del(.additionalDisks[] | select(. == "c" or .name == "c"))`,
				"--", "dev", "staging",
			},
			`limactl rename --set '.additionalDisks = (.additionalDisks // []) + [{"name": "a"}]'` +
				` --set '.additionalDisks = (.additionalDisks // []) + [{"name": "b"}]'` +
				` --set 'del(.additionalDisks[] | select(. == "c" or .name == "c"))' dev staging`,
		},
		"attach network": {
			EditRequest{Name: "dev", AttachNetworks: []string{"net1"}},
			[]string{"edit", "--set", `.networks = (.networks // []) + [{"lima": "net1"}]`, "--", "dev"},
			`limactl edit --set '.networks = (.networks // []) + [{"lima": "net1"}]' dev`,
		},
		"detach network": {
			EditRequest{Name: "dev", DetachNetworks: []string{"user-v2"}},
			[]string{"edit", "--set", `del(.networks[] | select(.lima == "user-v2"))`, "--", "dev"},
			`limactl edit --set 'del(.networks[] | select(.lima == "user-v2"))' dev`,
		},
		"disks and networks with rename": {
			EditRequest{
				Name: "dev", NewName: "staging", AttachDisks: []string{"same"},
				AttachNetworks: []string{"same"}, DetachNetworks: []string{"old"},
			},
			[]string{
				"rename",
				"--set", `.additionalDisks = (.additionalDisks // []) + [{"name": "same"}]`,
				"--set", `.networks = (.networks // []) + [{"lima": "same"}]`,
				"--set", `del(.networks[] | select(.lima == "old"))`,
				"--", "dev", "staging",
			},
			`limactl rename --set '.additionalDisks = (.additionalDisks // []) + [{"name": "same"}]'` +
				` --set '.networks = (.networks // []) + [{"lima": "same"}]'` +
				` --set 'del(.networks[] | select(.lima == "old"))' dev staging`,
		},
		"rename only": {
			EditRequest{Name: "dev", NewName: "staging"},
			[]string{"rename", "--", "dev", "staging"},
			"limactl rename dev staging",
		},
		"rename and resources": {
			EditRequest{Name: "dev", NewName: "staging", CPUs: intPtr(4), ShareHome: boolPtr(false)},
			[]string{"rename", "--cpus=4", "--mount-none", "--", "dev", "staging"},
			"limactl rename --cpus=4 --mount-none dev staging",
		},
	} {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}
			if _, err := (Client{Runner: runner}).Edit(context.Background(), test.request, nil); err != nil {
				t.Fatalf("Edit() = %v", err)
			}
			command := runner.commands[0]
			if !slices.Equal(command.Args, test.want) || !command.Detached || runner.deadline != 0 {
				t.Errorf("command = %+v, deadline = %v", command, runner.deadline)
			}
			if got, ok := EditCommand(test.request); !ok || got != test.command {
				t.Errorf("EditCommand() = (%q, %t), want %q", got, ok, test.command)
			}
		})
	}
}

func TestEditCommandQuotesHome(t *testing.T) {
	request := EditRequest{Name: "dev", ShareHome: boolPtr(true), Home: "/home/o'neil dir"}
	got, ok := EditCommand(request)
	if !ok || !strings.Contains(got, `--mount-only='/home/o'\''neil dir'`) {
		t.Errorf("EditCommand() = (%q, %t)", got, ok)
	}
}

func TestClientEditRefusesUnsafeOrEmptyInput(t *testing.T) {
	cases := map[string]EditRequest{
		"empty":         {Name: "dev"},
		"same name":     {Name: "dev", NewName: "dev"},
		"bad new name":  {Name: "dev", NewName: "--start"},
		"flag name":     {Name: "--force", CPUs: intPtr(2)},
		"zero cpu":      {Name: "dev", CPUs: intPtr(0)},
		"other display": {Name: "dev", Display: "gtk"},
		"display text":  {Name: "dev", Display: `vnc"; .x=1`},
		"zero mem":      {Name: "dev", MemoryGiB: intPtr(0)},
		"small disk":    {Name: "dev", DiskGiB: intPtr(MinimumDiskGiB - 1)},
		"huge disk":     {Name: "dev", DiskGiB: intPtr(MaximumDiskGiB + 1)},
		"bad home":      {Name: "dev", ShareHome: boolPtr(true), Home: "/home/ana:w"},
		"relative home": {Name: "dev", ShareHome: boolPtr(true), Home: "ana"},
		// The names are written into a yq expression: only valid names may enter.
		"attach injection":  {Name: "dev", AttachDisks: []string{`a"}] | .x = [{"y": "b`}},
		"detach flag":       {Name: "dev", DetachDisks: []string{"--force"}},
		"attach twice":      {Name: "dev", AttachDisks: []string{"a", "a"}},
		"network injection": {Name: "dev", AttachNetworks: []string{`a"}] | .x = [{"y": "b`}},
		"network flag":      {Name: "dev", DetachNetworks: []string{"--force"}},
		"network colon":     {Name: "dev", AttachNetworks: []string{"lima:a"}},
		"network twice":     {Name: "dev", AttachNetworks: []string{"a", "a"}},
		"network both ways": {Name: "dev", AttachNetworks: []string{"a"}, DetachNetworks: []string{"a"}},
		"attach and detach same": {
			Name: "dev", AttachDisks: []string{"a"}, DetachDisks: []string{"a"},
		},
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{}
			_, err := Client{Runner: runner}.Edit(context.Background(), request, nil)

			var structured *Error
			if !errors.As(err, &structured) || structured.Retryable || len(runner.commands) != 0 {
				t.Errorf("Edit() = %v, commands = %v", err, runner.commands)
			}
			if cmd, ok := EditCommand(request); ok {
				t.Errorf("EditCommand() = %q, want none", cmd)
			}
		})
	}
}

func TestClientEditFailure(t *testing.T) {
	runner := &fakeRunner{
		result: Result{ExitCode: 1, Stderr: []byte(`{"level":"fatal","msg":"cannot edit /home/ana/x"}`)},
		err:    &ExitError{Code: 1},
	}
	client := Client{Runner: runner, Redactor: NewRedactor("/home/ana", "")}

	diagnostic, err := client.Edit(context.Background(), EditRequest{Name: "dev", CPUs: intPtr(2)}, nil)

	var structured *Error
	if !errors.As(err, &structured) || structured.Context != "edit instance dev" ||
		structured.Cause != "cannot edit ~/x" || !structured.Retryable || diagnostic.ExitCode != 1 {
		t.Errorf("err = %+v, diagnostic = %+v", err, diagnostic)
	}
}

func TestEditIsNotAnActionOnDo(t *testing.T) {
	runner := &fakeRunner{}
	for _, action := range []Action{ActionEdit, ActionRename} {
		if _, err := (Client{Runner: runner}).Do(context.Background(), action, "dev", nil); err == nil {
			t.Errorf("Do() accepted %s", action)
		}
	}
}
