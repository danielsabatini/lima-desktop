package ui

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"lima-desktop/internal/inventory"
)

const (
	hostMonitoringPrefKey      = "monitoring.host"
	instanceMonitoringPrefKey  = "monitoring.instance"
	intervalMonitoringPrefKey  = "monitoring.interval_seconds"
	retentionMonitoringPrefKey = "monitoring.retention_minutes"

	monitoringPrefEnabled  = "enabled"
	monitoringPrefDisabled = "disabled"

	defaultIntervalSeconds  = 5
	defaultRetentionMinutes = 15
)

// MonitoringPreferences stores whether periodic host and instance monitoring
// are enabled plus collection interval and retention settings.
type MonitoringPreferences struct {
	HostEnabled      bool
	InstanceEnabled  bool
	IntervalSeconds  int
	RetentionMinutes int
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

// ParseMonitoringRetention validates a retention window string in minutes (5..60).
func ParseMonitoringRetention(raw string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, inventory.ValidateHistoryRetention(0)
	}
	if err := inventory.ValidateHistoryRetention(v); err != nil {
		return 0, err
	}
	return v, nil
}

func loadMonitoringPreferences(prefs fyne.Preferences) MonitoringPreferences {
	out := MonitoringPreferences{
		IntervalSeconds:  defaultIntervalSeconds,
		RetentionMinutes: defaultRetentionMinutes,
	}
	if prefs == nil {
		return out
	}
	out.HostEnabled = parseMonitoringPref(prefs.String(hostMonitoringPrefKey))
	out.InstanceEnabled = parseMonitoringPref(prefs.String(instanceMonitoringPrefKey))
	if interval, err := ParseMonitoringInterval(prefs.String(intervalMonitoringPrefKey)); err == nil {
		out.IntervalSeconds = interval
	}
	if retention, err := ParseMonitoringRetention(prefs.String(retentionMonitoringPrefKey)); err == nil {
		out.RetentionMinutes = retention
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

func saveMonitoringTimingPrefs(prefs fyne.Preferences, intervalSeconds, retentionMinutes int) {
	if prefs == nil {
		return
	}
	if inventory.ValidateCollectionInterval(intervalSeconds) == nil {
		prefs.SetString(intervalMonitoringPrefKey, strconv.Itoa(intervalSeconds))
	}
	if inventory.ValidateHistoryRetention(retentionMinutes) == nil {
		prefs.SetString(retentionMonitoringPrefKey, strconv.Itoa(retentionMinutes))
	}
}
