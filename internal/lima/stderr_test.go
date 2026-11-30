package lima

import (
	"slices"
	"testing"
)

func TestStderrMessages(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "empty"},
		{
			name: "keeps warnings, errors and fatal messages",
			input: `{"level":"debug","msg":"d"}
{"level":"info","msg":"i"}
{"level":"warning","msg":"w"}
{"level":"error","msg":"e"}
{"level":"fatal","msg":"f"}
`,
			want: []string{"w", "e", "f"},
		},
		{name: "keeps text that is not JSON", input: "panic: boom\n\n  \n", want: []string{"panic: boom"}},
		{name: "keeps JSON that is not a log message", input: `{"other":1}`, want: []string{`{"other":1}`}},
		{name: "handles Windows line endings", input: "{\"level\":\"error\",\"msg\":\"e\"}\r\n", want: []string{"e"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StderrMessages([]byte(tt.input)); !slices.Equal(got, tt.want) {
				t.Errorf("StderrMessages() = %q, want %q", got, tt.want)
			}
		})
	}
}
