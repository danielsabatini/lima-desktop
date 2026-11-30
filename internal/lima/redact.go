package lima

import (
	"regexp"
	"strings"
)

const (
	redactedMarker = "[redacted]"
	// maxDiagnosticLines is the number of lines kept in a diagnostic.
	maxDiagnosticLines = 50
)

var (
	// configPathPattern matches any path that goes through the "_config"
	// directory of Lima, which holds the SSH identity.
	configPathPattern = regexp.MustCompile(`[^\s"'=]*[/\\]_config(?:[/\\][^\s"':,]*)?`)
	// urlCredentialsPattern matches the user and password part of a URL.
	urlCredentialsPattern = regexp.MustCompile(`(://)[^/\s"'@]+@`)
	// secretPattern matches assignments such as API_TOKEN=value.
	secretPattern = regexp.MustCompile(`(?i)([\w.-]*(?:token|password|passwd|secret|api_?key)[\w.-]*\s*[=:]\s*)[^\s"',]+`)
)

// Redactor removes sensitive information from text produced by limactl before it
// is shown or logged (FR-037).
type Redactor struct {
	limaConfigDir *strings.Replacer
	homePattern   *regexp.Regexp
}

// NewRedactor builds a Redactor. Both arguments may be empty if unknown.
func NewRedactor(homeDir, limaHome string) Redactor {
	var redactor Redactor
	if limaHome != "" {
		// Shorten the known directory first, so that spaces in it cannot split
		// the path matched by configPathPattern.
		redactor.limaConfigDir = strings.NewReplacer(
			limaHome+"/_config", "/_config",
			limaHome+`\_config`, `\_config`,
		)
	}
	// A root home directory would match every path.
	if trimmed := strings.TrimRight(homeDir, `/\`); trimmed != "" {
		// The group after the directory prevents /home/ana from matching /home/anabel.
		redactor.homePattern = regexp.MustCompile(regexp.QuoteMeta(trimmed) + `($|[/\\\s"':,)\]])`)
	}
	return redactor
}

// Redact returns text without sensitive information.
func (r Redactor) Redact(text string) string {
	if r.limaConfigDir != nil {
		text = r.limaConfigDir.Replace(text)
	}
	text = configPathPattern.ReplaceAllLiteralString(text, redactedMarker)
	text = urlCredentialsPattern.ReplaceAllString(text, "${1}"+redactedMarker+"@")
	text = secretPattern.ReplaceAllString(text, "${1}"+redactedMarker)
	if r.homePattern != nil {
		text = r.homePattern.ReplaceAllString(text, "~${1}")
	}
	return text
}

// Lines redacts a diagnostic and keeps only its last lines.
func (r Redactor) Lines(lines []string) []string {
	lines = lines[max(0, len(lines)-maxDiagnosticLines):]
	redacted := make([]string, len(lines))
	for i, line := range lines {
		redacted[i] = r.Redact(line)
	}
	return redacted
}
