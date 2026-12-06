package ui

import (
	"math"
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

func TestFormatDiskSize(t *testing.T) {
	const mib, gib = int64(1) << 20, int64(1) << 30
	for size, want := range map[int64]string{
		-1: notAvailable, 0: "0 B", 512: "512 B", mib: "1 MiB", 512 * mib: "512 MiB", 1023 * mib: "1023 MiB",
		gib: "1 GiB", 2 * gib: "2 GiB", 3 * gib / 2: "1.5 GiB", 20 * gib: "20 GiB", 20*gib + gib/10: "20.1 GiB",
	} {
		if got := FormatDiskSize(size); got != want {
			t.Errorf("FormatDiskSize(%d) = %q, want %q", size, got, want)
		}
	}
}

func TestFormatIECBytes(t *testing.T) {
	const kib, mib, gib, tib = uint64(1) << 10, uint64(1) << 20, uint64(1) << 30, uint64(1) << 40
	for size, want := range map[uint64]string{
		0:               "0 B",
		512:             "512 B",
		kib:             "1 KiB",
		3 * kib / 2:     "1.5 KiB",
		mib:             "1 MiB",
		512 * mib:       "512 MiB",
		gib:             "1 GiB",
		3 * gib / 2:     "1.5 GiB",
		20*gib + gib/10: "20.1 GiB",
		tib:             "1 TiB",
		2*tib + 512*gib: "2.5 TiB",
	} {
		if got := FormatIECBytes(size); got != want {
			t.Errorf("FormatIECBytes(%d) = %q, want %q", size, got, want)
		}
	}
}

func TestFormatPercent(t *testing.T) {
	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{name: "zero", value: 0, want: "0.0%"},
		{name: "fractional", value: 24.54, want: "24.5%"},
		{name: "full", value: 100, want: "100.0%"},
		{name: "above hundred clamped", value: 102.3, want: "100.0%"},
		{name: "negative", value: -0.1, want: notAvailable},
		{name: "nan", value: math.NaN(), want: notAvailable},
		{name: "inf", value: math.Inf(1), want: notAvailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatPercent(tt.value); got != tt.want {
				t.Errorf("FormatPercent(%v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestFormatUptime(t *testing.T) {
	tests := []struct {
		duration time.Duration
		want     string
	}{
		{duration: -time.Second, want: notAvailable},
		{duration: 0, want: "< 1m"},
		{duration: 59 * time.Second, want: "< 1m"},
		{duration: time.Minute, want: "1m"},
		{duration: 45 * time.Minute, want: "45m"},
		{duration: time.Hour + 5*time.Minute, want: "1h 5m"},
		{duration: 23*time.Hour + 59*time.Minute, want: "23h 59m"},
		{duration: 2*24*time.Hour + 4*time.Hour + 15*time.Minute, want: "2d 4h 15m"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := FormatUptime(tt.duration); got != tt.want {
				t.Errorf("FormatUptime(%v) = %q, want %q", tt.duration, got, tt.want)
			}
		})
	}
}

func TestFormatByteRate(t *testing.T) {
	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{name: "zero", value: 0, want: "0 B/s"},
		{name: "bytes", value: 512, want: "512 B/s"},
		{name: "kib", value: 1536, want: "1.5 KiB/s"},
		{name: "mib", value: 2 << 20, want: "2 MiB/s"},
		{name: "gib", value: 3 << 30, want: "3 GiB/s"},
		{name: "negative", value: -1, want: notAvailable},
		{name: "nan", value: math.NaN(), want: notAvailable},
		{name: "inf", value: math.Inf(1), want: notAvailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatByteRate(tt.value); got != tt.want {
				t.Errorf("FormatByteRate(%v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestFormatBitRate(t *testing.T) {
	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{name: "zero", value: 0, want: "0 bps"},
		{name: "bps", value: 850, want: "850 bps"},
		{name: "kbps", value: 1500, want: "1.5 kbps"},
		{name: "mbps", value: 12_500_000, want: "12.5 Mbps"},
		{name: "gbps", value: 2_000_000_000, want: "2 Gbps"},
		{name: "negative", value: -5, want: notAvailable},
		{name: "nan", value: math.NaN(), want: notAvailable},
		{name: "inf", value: math.Inf(-1), want: notAvailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatBitRate(tt.value); got != tt.want {
				t.Errorf("FormatBitRate(%v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
