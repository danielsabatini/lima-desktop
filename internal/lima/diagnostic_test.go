package lima

import (
	"slices"
	"testing"
)

func TestNewDiagnostic(t *testing.T) {
	result := Result{ExitCode: 2, Stderr: []byte(`{"level":"info","msg":"ignored"}
{"level":"warning","msg":"slow"}
{"level":"error","msg":"key /home/ana/.lima/_config/user"}
`)}

	got := NewDiagnostic(result, NewRedactor("/home/ana", ""))

	if got.ExitCode != 2 || !slices.Equal(got.Messages, []string{"slow", "key [redacted]"}) {
		t.Errorf("NewDiagnostic() = %+v", got)
	}
}

func TestDiagnosticWithInstance(t *testing.T) {
	instance := Instance{Message: "driver stopped", Errors: []string{"no pid"}}

	got := Diagnostic{ExitCode: 1}.WithInstance(instance)

	if !slices.Equal(got.InstanceErrors, []string{"driver stopped", "no pid"}) {
		t.Errorf("InstanceErrors = %q", got.InstanceErrors)
	}
	if empty := (Diagnostic{}).WithInstance(Instance{}); len(empty.InstanceErrors) != 0 {
		t.Errorf("InstanceErrors = %q", empty.InstanceErrors)
	}
}
