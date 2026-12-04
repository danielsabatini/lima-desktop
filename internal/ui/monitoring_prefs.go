package ui

import "fyne.io/fyne/v2"

const (
	hostMonitoringPrefKey     = "monitoring.host"
	instanceMonitoringPrefKey = "monitoring.instance"

	monitoringPrefEnabled  = "enabled"
	monitoringPrefDisabled = "disabled"
)

// MonitoringPreferences stores whether periodic host and instance monitoring
// are enabled. Both default to false and reject unknown stored values.
type MonitoringPreferences struct {
	HostEnabled     bool
	InstanceEnabled bool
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

func loadMonitoringPreferences(prefs fyne.Preferences) MonitoringPreferences {
	if prefs == nil {
		return MonitoringPreferences{}
	}
	return MonitoringPreferences{
		HostEnabled:     parseMonitoringPref(prefs.String(hostMonitoringPrefKey)),
		InstanceEnabled: parseMonitoringPref(prefs.String(instanceMonitoringPrefKey)),
	}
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
