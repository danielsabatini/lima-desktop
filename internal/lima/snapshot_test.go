package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestValidateSnapshotName(t *testing.T) {
	for _, valid := range []string{"a", "before-upgrade", "v1.2_rc-3", "2026-12-01a", strings.Repeat("a", 64)} {
		if err := ValidateSnapshotName(valid); err != nil {
			t.Errorf("%q refused: %v", valid, err)
		}
	}
	for _, invalid := range []string{
		"", "123", "1.2", "2026-12-01", "two words", "-x", "x-", "a..b", "ação", "a/b",
		"a;reboot", strings.Repeat("a", 65),
	} {
		if ValidateSnapshotName(invalid) == nil {
			t.Errorf("%q accepted", invalid)
		}
	}
}

func TestSnapshotAddressable(t *testing.T) {
	for _, tag := range []string{"s1", "two words", "ação", "-x"} {
		if !SnapshotAddressable(tag) {
			t.Errorf("%q refused", tag)
		}
	}
	// Lima 2.0.0 takes a number for the identifier of another snapshot.
	for _, tag := range []string{"", "1", "042", "a\nb", "a\x00"} {
		if SnapshotAddressable(tag) {
			t.Errorf("%q accepted", tag)
		}
	}
}

func TestClientSnapshotArguments(t *testing.T) {
	for action, verb := range map[Action]string{
		ActionSnapshotCreate: "create", ActionSnapshotApply: "apply", ActionSnapshotDelete: "delete",
	} {
		runner := &fakeRunner{}
		request := SnapshotRequest{Name: "dev", Action: action, Tag: "s1"}
		if _, err := (Client{Runner: runner}).Snapshot(context.Background(), request, nil); err != nil {
			t.Fatalf("%s = %v", verb, err)
		}
		command := runner.commands[0]
		want := []string{"snapshot", verb, "--tag=s1", "--", "dev"}
		if !slices.Equal(command.Args, want) || !command.Detached || runner.deadline != 0 {
			t.Errorf("command = %+v, deadline = %v", command, runner.deadline)
		}
		if got, ok := SnapshotCommand(request); !ok || got != "limactl snapshot "+verb+" --tag=s1 dev" {
			t.Errorf("SnapshotCommand() = (%q, %t)", got, ok)
		}
	}
}

func TestSnapshotCommandQuotesTheName(t *testing.T) {
	request := SnapshotRequest{Name: "dev", Action: ActionSnapshotDelete, Tag: "o'neil; reboot"}
	got, ok := SnapshotCommand(request)
	if !ok || got != `limactl snapshot delete --tag='o'\''neil; reboot' dev` {
		t.Errorf("SnapshotCommand() = (%q, %t)", got, ok)
	}
}

func TestClientSnapshotRefusesUnsafeInput(t *testing.T) {
	for name, request := range map[string]SnapshotRequest{
		"flag instance":    {Name: "--force", Action: ActionSnapshotCreate, Tag: "s1"},
		"other action":     {Name: "dev", Action: ActionDelete, Tag: "s1"},
		"button action":    {Name: "dev", Action: ActionSnapshots, Tag: "s1"},
		"new invalid name": {Name: "dev", Action: ActionSnapshotCreate, Tag: "two words"},
		"new number":       {Name: "dev", Action: ActionSnapshotCreate, Tag: "7"},
		"apply number":     {Name: "dev", Action: ActionSnapshotApply, Tag: "7"},
		"delete empty":     {Name: "dev", Action: ActionSnapshotDelete},
	} {
		runner := &fakeRunner{}
		var structured *Error
		_, err := (Client{Runner: runner}).Snapshot(context.Background(), request, nil)
		if _, ok := SnapshotCommand(request); ok || !errors.As(err, &structured) || len(runner.commands) != 0 {
			t.Errorf("%s: accepted (%v)", name, err)
		}
	}
}

func TestClientSnapshotsReadsOneNameByLine(t *testing.T) {
	runner := &fakeRunner{result: Result{Stdout: []byte("s1\ntwo words\ns1\r\n\n")}}
	got, err := (Client{Runner: runner}).Snapshots(context.Background(), "dev")
	if err != nil || !slices.Equal(got, []string{"s1", "two words", "s1"}) {
		t.Fatalf("Snapshots() = (%q, %v)", got, err)
	}
	command := runner.commands[0]
	want := []string{"snapshot", "list", "--quiet", "--", "dev"}
	if !slices.Equal(command.Args, want) || command.Detached || runner.deadline == 0 {
		t.Errorf("command = %+v, deadline = %v", command, runner.deadline)
	}

	runner.result = Result{}
	if got, err := (Client{Runner: runner}).Snapshots(context.Background(), "dev"); err != nil || len(got) != 0 {
		t.Errorf("empty Snapshots() = (%q, %v)", got, err)
	}
}

func TestClientSnapshotsFailures(t *testing.T) {
	runner := &fakeRunner{
		result: Result{ExitCode: 1, Stderr: []byte(
			`{"level":"fatal","msg":"image type \"raw\" does not support snapshots"}` + "\n")},
		err: &ExitError{Code: 1},
	}
	var structured *Error
	_, err := (Client{Runner: runner}).Snapshots(context.Background(), "dev")
	if !errors.As(err, &structured) || structured.Cause != `image type "raw" does not support snapshots` {
		t.Errorf("Snapshots() = %v", err)
	}
	invalid := &fakeRunner{}
	if _, err := (Client{Runner: invalid}).Snapshots(context.Background(), "--force"); err == nil ||
		len(invalid.commands) != 0 {
		t.Error("an invalid instance name was listed")
	}
	failing := SnapshotRequest{Name: "dev", Action: ActionSnapshotApply, Tag: "s1"}
	if _, err := (Client{Runner: runner}).Snapshot(context.Background(), failing, nil); !errors.As(err, &structured) {
		t.Errorf("Snapshot() = %v", err)
	}
}

func TestSnapshotsAreNotActionsOnDo(t *testing.T) {
	runner := &fakeRunner{}
	for _, action := range []Action{ActionSnapshots, ActionSnapshotCreate, ActionSnapshotApply, ActionSnapshotDelete} {
		if _, err := (Client{Runner: runner}).Do(context.Background(), action, "dev", nil); err == nil {
			t.Errorf("Do() accepted %s", action)
		}
		if _, ok := CLICommand(action, "dev"); ok {
			t.Errorf("CLICommand() built %s", action)
		}
	}
	if len(runner.commands) != 0 {
		t.Errorf("executed %+v", runner.commands)
	}
}
