package lima

import (
	"context"
	"slices"
	"testing"
)

func TestClientProtectionArguments(t *testing.T) {
	for action, verb := range map[Action]string{ActionProtect: "protect", ActionUnprotect: "unprotect"} {
		runner := &fakeRunner{}

		if _, err := (Client{Runner: runner}).Do(context.Background(), action, "dev", nil); err != nil {
			t.Fatalf("Do(%s) = %v", action, err)
		}

		if command := runner.commands[0]; !slices.Equal(command.Args, []string{verb, "--", "dev"}) || !command.Detached {
			t.Errorf("command = %+v", command)
		}
		if got, ok := CLICommand(action, "dev"); !ok || got != "limactl "+verb+" dev" {
			t.Errorf("CLICommand(%s) = (%q, %t)", action, got, ok)
		}
	}
}
