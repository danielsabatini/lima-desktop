package lima

// Error describes a failure in a way the user can act on (constitution,
// principle V).
type Error struct {
	// Context says what failed, for example "list instances".
	Context string
	// Cause is the known reason, in words suitable for the user.
	Cause string
	// Retryable reports whether trying again may give a different result.
	Retryable bool
	// SuggestedAction tells the user what to do; it may be empty.
	SuggestedAction string
	// Err is the underlying error, kept for errors.Is and errors.As.
	Err error
}

// Error implements the error interface.
func (e *Error) Error() string {
	return e.Context + ": " + e.Cause
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error {
	return e.Err
}
