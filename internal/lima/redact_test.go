package lima

import (
	"fmt"
	"strings"
	"testing"
)

func TestRedactorRedact(t *testing.T) {
	redactor := NewRedactor("/home/ana", "/home/ana/.lima")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain text is kept", input: "instance is running", want: "instance is running"},
		{
			name:  "identity key",
			input: "open /home/ana/.lima/_config/user: permission denied",
			want:  "open [redacted]: permission denied",
		},
		{name: "configuration directory", input: `dir "/home/ana/.lima/_config"`, want: `dir "[redacted]"`},
		{name: "unknown Lima home", input: "reading /srv/other/_config/user.pub", want: "reading [redacted]"},
		{name: "Windows separators", input: `open C:\lima\_config\user failed`, want: "open [redacted] failed"},
		{name: "home directory", input: "dir /home/ana/.lima/dev", want: "dir ~/.lima/dev"},
		{name: "home directory alone", input: `home="/home/ana"`, want: `home="~"`},
		{name: "longer user name is not the home", input: "/home/anabel/file", want: "/home/anabel/file"},
		{ //nolint:gosec // G101: invented credential that the redaction must remove.
			name:  "credentials in a URL",
			input: "proxy http://ana:s3cret@proxy.local:3128 refused",
			want:  "proxy http://[redacted]@proxy.local:3128 refused",
		},
		{
			name:  "secret assignment",
			input: "env API_TOKEN=abc123 PASSWORD: hunter2 done",
			want:  "env API_TOKEN=[redacted] PASSWORD: [redacted] done",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redactor.Redact(tt.input); got != tt.want {
				t.Errorf("Redact(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestRedactorWithSpacesInLimaHome(t *testing.T) {
	redactor := NewRedactor("", "/data/my lima")

	got := redactor.Redact("open /data/my lima/_config/user failed")

	if want := "open [redacted] failed"; got != want {
		t.Errorf("Redact() = %q, want %q", got, want)
	}
}

func TestRedactorLines(t *testing.T) {
	var input []string
	for i := range 60 {
		input = append(input, fmt.Sprintf("line %d in /home/ana/x", i))
	}

	got := NewRedactor("/home/ana", "").Lines(input)

	if len(got) != 50 {
		t.Fatalf("len(Lines()) = %d, want 50", len(got))
	}
	if got[0] != "line 10 in ~/x" || !strings.HasPrefix(got[49], "line 59") {
		t.Errorf("Lines() kept %q to %q, want the last 50 lines redacted", got[0], got[49])
	}
}
