package lima

import (
	"context"
	"slices"
	"testing"
)

// A lifecycle command follows its output only when someone asks for it.
func TestClientReportsProgress(t *testing.T) {
	runner := &fakeRunner{}
	var got []string
	report := func(step Step) { got = append(got, step.Text) }
	client := Client{Runner: runner}

	if _, err := client.Do(context.Background(), ActionStart, "dev", report); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Create(context.Background(), validRequest(), report); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(context.Background(), ActionStop, "dev", nil); err != nil {
		t.Fatal(err)
	}

	for _, command := range runner.commands[:2] {
		command.OnStderrLine([]byte(`{"level":"info","msg":"Resize instance dev's disk"}`))
	}
	if want := []string{"Preparing the disk", "Preparing the disk"}; !slices.Equal(got, want) {
		t.Errorf("steps = %q", got)
	}
	if runner.commands[2].OnStderrLine != nil {
		t.Error("the output is followed without a receiver")
	}
}
