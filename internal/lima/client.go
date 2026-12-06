package lima

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// queryTimeout limits the commands that only read information.
const queryTimeout = 15 * time.Second

// Client reads information from Lima through a Runner.
type Client struct {
	Runner Runner
	// Redactor cleans every text that comes from Lima and may be shown.
	Redactor Redactor
}

// query runs a read only command and returns its standard output.
func (c Client) query(ctx context.Context, what string, limit int, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	result, err := c.Runner.Run(ctx, Command{Args: args, StdoutLimit: limit})
	if err != nil {
		return nil, queryError(what, c.cause(result, err), err)
	}
	return result.Stdout, nil
}

// cause explains a failed command in words suitable for the user.
func (c Client) cause(result Result, err error) string {
	var exitErr *ExitError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "limactl did not answer in time"
	case errors.Is(err, ErrOutputTooLarge):
		return "limactl returned too much output"
	case errors.As(err, &exitErr):
		if messages := c.Redactor.Lines(StderrMessages(result.Stderr)); len(messages) > 0 {
			return messages[len(messages)-1]
		}
		return fmt.Sprintf("limactl exited with code %d", exitErr.Code)
	default:
		return "limactl could not be executed"
	}
}

func queryError(what, cause string, err error) *Error {
	return &Error{
		Context:         what,
		Cause:           cause,
		Retryable:       true,
		SuggestedAction: "Try again",
		Err:             err,
	}
}

// unreadableOutput reports output that does not follow the expected format.
func unreadableOutput(what string, err error) *Error {
	return queryError(what, "limactl returned output that could not be read", err)
}
