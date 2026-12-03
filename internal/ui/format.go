package ui

import (
	"fmt"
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
