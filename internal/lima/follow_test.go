package lima

import (
	"slices"
	"strings"
	"testing"
)

func TestLineReader(t *testing.T) {
	var lines []string
	reader := lineReader{onLine: func(line []byte) { lines = append(lines, string(line)) }}
	long := strings.Repeat("x", maxLineBytes)

	for _, chunk := range []string{"one\ntw", "o\r\nthr", "ee\n", long, long, "\nlast\n", "unfinished"} {
		reader.split([]byte(chunk))
	}

	if want := []string{"one", "two", "three", "last"}; !slices.Equal(lines, want) {
		t.Errorf("lines = %q, want %q", lines, want)
	}
}
