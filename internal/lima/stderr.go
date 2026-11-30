package lima

import (
	"bytes"
	"encoding/json"
)

// logLine is the part of a limactl log message that the application reads.
type logLine struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

// StderrMessages extracts the relevant messages from the standard error of
// limactl run with --log-format=json: warnings, errors and fatal messages, plus
// any line that is not a log message, such as a crash report.
//
// The result is not redacted; pass it to Redactor.Lines before using it.
func StderrMessages(stderr []byte) []string {
	var messages []string
	for line := range bytes.Lines(stderr) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		var entry logLine
		if err := json.Unmarshal(line, &entry); err != nil || entry.Level == "" {
			messages = append(messages, string(line))
			continue
		}
		switch entry.Level {
		case "warning", "error", "fatal":
			messages = append(messages, entry.Msg)
		}
	}
	return messages
}
