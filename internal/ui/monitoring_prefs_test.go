package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestMonitoringPreferencesDefaultAndValidation(t *testing.T) {
	app := test.NewTempApp(t)
	prefs := app.Preferences()

	got := loadMonitoringPreferences(prefs)
	if got.HostEnabled || got.InstanceEnabled || got.IntervalSeconds != 5 || got.RetentionMinutes != 15 {
		t.Fatalf("default monitoring prefs = %+v, want disabled, 5s, 15m", got)
	}

	saveHostMonitoringPref(prefs, true)
	saveInstanceMonitoringPref(prefs, true)
	saveMonitoringTimingPrefs(prefs, 2, 30)
	got = loadMonitoringPreferences(prefs)
	if !got.HostEnabled || !got.InstanceEnabled || got.IntervalSeconds != 2 || got.RetentionMinutes != 30 {
		t.Fatalf("after saving = %+v", got)
	}

	saveHostMonitoringPref(prefs, false)
	got = loadMonitoringPreferences(prefs)
	if got.HostEnabled || !got.InstanceEnabled {
		t.Fatalf("after disabling host = %+v", got)
	}

	// Corrupted or out-of-range preference values safely fall back to defaults.
	prefs.SetString(hostMonitoringPrefKey, "invalid-value")
	prefs.SetString(instanceMonitoringPrefKey, "YES")
	prefs.SetString(intervalMonitoringPrefKey, "1")
	prefs.SetString(retentionMonitoringPrefKey, "999")
	got = loadMonitoringPreferences(prefs)
	if got.HostEnabled || got.InstanceEnabled || got.IntervalSeconds != 5 || got.RetentionMinutes != 15 {
		t.Fatalf("corrupted prefs = %+v, want fallback to defaults", got)
	}

	if v, err := ParseMonitoringInterval(" 10 "); err != nil || v != 10 {
		t.Errorf("ParseMonitoringInterval(10) = (%d, %v)", v, err)
	}
	if _, err := ParseMonitoringInterval("61"); err == nil {
		t.Error("expected error for interval > 60")
	}
	if v, err := ParseMonitoringRetention("60"); err != nil || v != 60 {
		t.Errorf("ParseMonitoringRetention(60) = (%d, %v)", v, err)
	}
	if _, err := ParseMonitoringRetention("4"); err == nil {
		t.Error("expected error for retention < 5")
	}
}
