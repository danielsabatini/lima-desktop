package ui

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/inventory"
)

const (
	hostMonitoringPrefKey     = "monitoring.host"
	instanceMonitoringPrefKey = "monitoring.instance"
	intervalMonitoringPrefKey = "monitoring.interval_seconds"

	monitoringPrefEnabled  = "enabled"
	monitoringPrefDisabled = "disabled"

	defaultIntervalSeconds = 5
)

// MonitoringPreferences stores whether periodic host and instance monitoring
// are enabled and the collection interval.
type MonitoringPreferences struct {
	HostEnabled     bool
	InstanceEnabled bool
	IntervalSeconds int
}

func parseMonitoringPref(raw string) bool {
	return raw == monitoringPrefEnabled
}

func formatMonitoringPref(enabled bool) string {
	if enabled {
		return monitoringPrefEnabled
	}
	return monitoringPrefDisabled
}

// ParseMonitoringInterval validates an interval string in seconds (2..60).
func ParseMonitoringInterval(raw string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, inventory.ValidateCollectionInterval(0)
	}
	if err := inventory.ValidateCollectionInterval(v); err != nil {
		return 0, err
	}
	return v, nil
}

func loadMonitoringPreferences(prefs fyne.Preferences) MonitoringPreferences {
	out := MonitoringPreferences{IntervalSeconds: defaultIntervalSeconds}
	if prefs == nil {
		return out
	}
	out.HostEnabled = parseMonitoringPref(prefs.String(hostMonitoringPrefKey))
	out.InstanceEnabled = parseMonitoringPref(prefs.String(instanceMonitoringPrefKey))
	if interval, err := ParseMonitoringInterval(prefs.String(intervalMonitoringPrefKey)); err == nil {
		out.IntervalSeconds = interval
	}
	return out
}

func saveHostMonitoringPref(prefs fyne.Preferences, enabled bool) {
	if prefs == nil {
		return
	}
	prefs.SetString(hostMonitoringPrefKey, formatMonitoringPref(enabled))
}

func saveInstanceMonitoringPref(prefs fyne.Preferences, enabled bool) {
	if prefs == nil {
		return
	}
	prefs.SetString(instanceMonitoringPrefKey, formatMonitoringPref(enabled))
}

func saveMonitoringIntervalPref(prefs fyne.Preferences, intervalSeconds int) {
	if prefs == nil || inventory.ValidateCollectionInterval(intervalSeconds) != nil {
		return
	}
	prefs.SetString(intervalMonitoringPrefKey, strconv.Itoa(intervalSeconds))
}
