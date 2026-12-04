package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// notAvailable is shown for unknown values, which are never shown as zero (FR-015).
const notAvailable = "Not available"

const bytesPerGiB = 1 << 30

// FormatError builds the single message format of the interface:
// "<what failed>: <cause>. <suggested action>."
// The suggested action may be empty.
func FormatError(what, cause, action string) string {
	message := what + ": " + strings.TrimSuffix(cause, ".") + "."
	if action != "" {
		message += " " + strings.TrimSuffix(action, ".") + "."
	}
	return message
}

// FormatGiB formats a size in bytes; nil means unknown.
func FormatGiB(size *int64) string {
	if size == nil || *size < 0 {
		return notAvailable
	}
	return fmt.Sprintf("%.1f GiB", float64(*size)/bytesPerGiB)
}

// FormatCPUs formats a number of processors; nil means unknown.
func FormatCPUs(count *int) string {
	if count == nil || *count < 0 {
		return notAvailable
	}
	return strconv.Itoa(*count)
}

// FormatElapsed formats a duration as "mm:ss", or "h:mm:ss" from one hour on.
func FormatElapsed(elapsed time.Duration) string {
	total := int(max(0, elapsed) / time.Second)
	hours, minutes, seconds := total/3600, total/60%60, total%60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// FormatDiskSize formats the size of a Lima disk in the largest unit that keeps
// it above one, with at most one decimal. Disks made by the command line may
// have sizes that are not whole GiB.
func FormatDiskSize(size int64) string {
	const kib, mib = int64(1) << 10, int64(1) << 20
	switch {
	case size < 0:
		return notAvailable
	case size >= bytesPerGiB:
		return trimDecimal(float64(size)/bytesPerGiB) + " GiB"
	case size >= mib:
		return trimDecimal(float64(size)/float64(mib)) + " MiB"
	case size >= kib:
		return trimDecimal(float64(size)/float64(kib)) + " KiB"
	default:
		return strconv.FormatInt(size, 10) + " B"
	}
}

func trimDecimal(value float64) string {
	return strings.TrimSuffix(fmt.Sprintf("%.1f", value), ".0")
}

// FormatIECBytes formats a byte count in the largest IEC unit (up to TiB) that
// keeps it at least one, with at most one decimal place.
func FormatIECBytes(size uint64) string {
	const kib, mib, gib, tib = uint64(1) << 10, uint64(1) << 20, uint64(1) << 30, uint64(1) << 40
	switch {
	case size >= tib:
		return trimDecimal(float64(size)/float64(tib)) + " TiB"
	case size >= gib:
		return trimDecimal(float64(size)/float64(gib)) + " GiB"
	case size >= mib:
		return trimDecimal(float64(size)/float64(mib)) + " MiB"
	case size >= kib:
		return trimDecimal(float64(size)/float64(kib)) + " KiB"
	default:
		return strconv.FormatUint(size, 10) + " B"
	}
}

// FormatPercent formats a percentage in [0, 100] with one decimal place,
// returning Not available for negative or non-finite values.
func FormatPercent(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return notAvailable
	}
	if value > 100 {
		value = 100
	}
	return fmt.Sprintf("%.1f%%", value)
}

// FormatUptime formats a guest uptime duration in days, hours and minutes.
func FormatUptime(d time.Duration) string {
	if d < 0 {
		return notAvailable
	}
	totalMinutes := int(d / time.Minute)
	if totalMinutes < 1 {
		return "< 1m"
	}
	days := totalMinutes / (24 * 60)
	hours := (totalMinutes / 60) % 24
	minutes := totalMinutes % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}

// FormatByteRate formats a storage throughput in IEC bytes per second (B/s to GiB/s).
func FormatByteRate(bytesPerSec float64) string {
	if math.IsNaN(bytesPerSec) || math.IsInf(bytesPerSec, 0) || bytesPerSec < 0 {
		return notAvailable
	}
	const kib, mib, gib = float64(1 << 10), float64(1 << 20), float64(1 << 30)
	switch {
	case bytesPerSec >= gib:
		return trimDecimal(bytesPerSec/gib) + " GiB/s"
	case bytesPerSec >= mib:
		return trimDecimal(bytesPerSec/mib) + " MiB/s"
	case bytesPerSec >= kib:
		return trimDecimal(bytesPerSec/kib) + " KiB/s"
	default:
		return trimDecimal(bytesPerSec) + " B/s"
	}
}

// FormatBitRate formats a network throughput in SI decimal bits per second (bps to Gbps).
func FormatBitRate(bitsPerSec float64) string {
	if math.IsNaN(bitsPerSec) || math.IsInf(bitsPerSec, 0) || bitsPerSec < 0 {
		return notAvailable
	}
	const kbps, mbps, gbps = 1e3, 1e6, 1e9
	switch {
	case bitsPerSec >= gbps:
		return trimDecimal(bitsPerSec/gbps) + " Gbps"
	case bitsPerSec >= mbps:
		return trimDecimal(bitsPerSec/mbps) + " Mbps"
	case bitsPerSec >= kbps:
		return trimDecimal(bitsPerSec/kbps) + " kbps"
	default:
		return trimDecimal(bitsPerSec) + " bps"
	}
}
