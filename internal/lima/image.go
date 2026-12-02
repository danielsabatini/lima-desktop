package lima

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var imageArchPattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// IsLocalLocation follows Lima's distinction between local and remote images.
func IsLocalLocation(location string) bool {
	return location != "" && (!strings.Contains(location, "://") || strings.HasPrefix(location, "file://"))
}

// ImagePathProblem expands ~/ using home and checks the path without accessing
// the file. Only literals understood by both supported Lima versions are allowed.
func ImagePathProblem(text, home string) (path, problem string) {
	if text == "" {
		return "", "Choose the installation image to create the instance."
	}
	if relative, ok := strings.CutPrefix(text, "~/"); ok && filepath.IsAbs(home) {
		text = home + string(filepath.Separator) + relative
	}
	switch {
	case strings.Contains(text, "://"):
		return "", "Choose a file on this computer, not an address."
	case !filepath.IsAbs(text):
		return "", "Use the full path of the file."
	case !utf8.ValidString(text) || strings.ContainsFunc(text, unicode.IsControl):
		return "", "This path cannot be used. Rename the file or its folder."
	default:
		// Lima cleans local paths with filepath.Abs before opening them.
		return filepath.Clean(text), ""
	}
}

func imageExpression(arch, path string) string {
	// Lima fills missing image architectures from the template after --set.
	return `(.images[] | select(.arch == "` + arch + `" or .arch == null or .arch == "")).location = ` +
		imageLiteral(path)
}

func imageLiteral(path string) string {
	parts := strings.Split(path, `\`)
	for i, part := range parts {
		parts[i] = `"` + strings.ReplaceAll(part, `"`, `\"`) + `"`
	}
	if len(parts) == 1 {
		return parts[0]
	}
	// yq can interpret \\n as a backslash followed by a newline. Keep each
	// backslash out of its string parser by decoding a fixed literal instead.
	return "(" + strings.Join(parts, ` + ("XA==" | @base64d) + `) + ")"
}

// relativeImagePath shortens the home prefix before building the yq expression,
// so quoting and escaping never obscure that prefix or change the copied command.
func relativeImagePath(path, home string) string {
	home = strings.TrimRight(home, string(filepath.Separator))
	if home != "" {
		if relative, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
			return "~/" + relative
		}
	}
	return path
}
