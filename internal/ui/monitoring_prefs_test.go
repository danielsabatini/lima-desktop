package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestMonitoringPreferencesDefaultAndValidation(t *testing.T) {
	app := test.NewTempApp(t)
	prefs := app.Preferences()

	got := loadMonitoringPreferences(prefs)
	if got.HostEnabled || got.InstanceEnabled {
		t.Fatalf("default monitoring prefs = %+v, want both false", got)
	}

	saveHostMonitoringPref(prefs, true)
	saveInstanceMonitoringPref(prefs, true)
	got = loadMonitoringPreferences(prefs)
	if !got.HostEnabled || !got.InstanceEnabled {
		t.Fatalf("after enabling = %+v, want both true", got)
	}

	saveHostMonitoringPref(prefs, false)
	got = loadMonitoringPreferences(prefs)
	if got.HostEnabled || !got.InstanceEnabled {
		t.Fatalf("after disabling host = %+v", got)
	}

	// Corrupted or unknown preference values safely fall back to disabled.
	prefs.SetString(hostMonitoringPrefKey, "invalid-value")
	prefs.SetString(instanceMonitoringPrefKey, "YES")
	got = loadMonitoringPreferences(prefs)
	if got.HostEnabled || got.InstanceEnabled {
		t.Fatalf("corrupted prefs = %+v, want fallback to false", got)
	}
}
