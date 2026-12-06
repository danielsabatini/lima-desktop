package lima

// Diagnostic is technical information about a command, safe to show: everything
// in it is redacted.
type Diagnostic struct {
	ExitCode int
	// Messages holds the warnings and errors printed by limactl.
	Messages []string
	// InstanceErrors holds what Lima reports about the instance itself.
	InstanceErrors []string
}

// NewDiagnostic builds a diagnostic from the result of a command.
func NewDiagnostic(result Result, redactor Redactor) Diagnostic {
	return Diagnostic{
		ExitCode: result.ExitCode,
		Messages: redactor.Lines(StderrMessages(result.Stderr)),
	}
}

// WithInstance adds the message and errors of an instance, which Client.List has
// already redacted.
func (d Diagnostic) WithInstance(instance Instance) Diagnostic {
	var details []string
	if instance.Message != "" {
		details = append(details, instance.Message)
	}
	d.InstanceErrors = append(details, instance.Errors...)
	return d
}
