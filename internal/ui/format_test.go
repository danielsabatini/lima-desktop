package ui

import (
	"testing"
	"time"
)

func TestFormatError(t *testing.T) {
	tests := []struct {
		name   string
		what   string
		cause  string
		action string
		want   string
	}{
		{
			name:   "with a suggested action",
			what:   "Could not start instance dev",
			cause:  "Lima reported that the instance is protected",
			action: "Unprotect it with the Lima CLI",
			want: "Could not start instance dev: Lima reported that the instance is protected. " +
				"Unprotect it with the Lima CLI.",
		},
		{name: "without an action", what: "Could not list", cause: "timeout", want: "Could not list: timeout."},
		{name: "does not double periods", what: "A", cause: "b.", action: "C.", want: "A: b. C."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatError(tt.what, tt.cause, tt.action); got != tt.want {
				t.Errorf("FormatError() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatGiB(t *testing.T) {
	bytes := func(n int64) *int64 { return &n }

	tests := []struct {
		name  string
		input *int64
		want  string
	}{
		{name: "unavailable", want: "Not available"},
		{name: "zero is a value", input: bytes(0), want: "0.0 GiB"},
		{name: "whole", input: bytes(8 << 30), want: "8.0 GiB"},
		{name: "one decimal", input: bytes(3 << 29), want: "1.5 GiB"},
		{name: "negative is not a size", input: bytes(-1), want: "Not available"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatGiB(tt.input); got != tt.want {
				t.Errorf("FormatGiB() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatCPUs(t *testing.T) {
	count := func(n int) *int { return &n }

	tests := []struct {
		name  string
		input *int
		want  string
	}{
		{name: "unavailable", want: "Not available"},
		{name: "zero is a value", input: count(0), want: "0"},
		{name: "number", input: count(4), want: "4"},
		{name: "negative is not a count", input: count(-1), want: "Not available"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatCPUs(tt.input); got != tt.want {
				t.Errorf("FormatCPUs() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatElapsed(t *testing.T) {
	tests := []struct {
		input time.Duration
		want  string
	}{
		{input: 0, want: "00:00"},
		{input: 65*time.Second + 900*time.Millisecond, want: "01:05"},
		{input: 59*time.Minute + 59*time.Second, want: "59:59"},
		{input: time.Hour, want: "1:00:00"},
		{input: 25*time.Hour + 2*time.Minute + 3*time.Second, want: "25:02:03"},
		{input: -time.Second, want: "00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := FormatElapsed(tt.input); got != tt.want {
				t.Errorf("FormatElapsed(%v) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
