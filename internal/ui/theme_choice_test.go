package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// assertVariant checks which background the application draws when the system
// asks for a variant.
func assertVariant(t *testing.T, system, want fyne.ThemeVariant) {
	t.Helper()
	got := fyne.CurrentApp().Settings().Theme().Color(theme.ColorNameBackground, system)
	if expected := newTheme(themeSystem).Color(theme.ColorNameBackground, want); got != expected {
		t.Errorf("system %v: background = %v, want %v", system, got, expected)
	}
}

func TestThemeFollowsTheSystemByDefault(t *testing.T) {
	window := openWindow(t, runningAndStopped())

	if got := window.bar.theme.selected; got != themeSystem {
		t.Errorf("selected = %q", got)
	}
	assertActiveThemeButton(t, window.bar.theme, themeSystem)
	assertVariant(t, theme.VariantLight, theme.VariantLight)
	assertVariant(t, theme.VariantDark, theme.VariantDark)
}

func TestChosenThemeIsAppliedAndRemembered(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	preferences := fyne.CurrentApp().Preferences()

	test.Tap(window.bar.theme.button(themeDark))
	assertActiveThemeButton(t, window.bar.theme, themeDark)
	assertVariant(t, theme.VariantLight, theme.VariantDark)

	// A second window of the same application is what reopening does.
	again := newWindow(fyne.CurrentApp(), (&fakeServices{env: readyEnvironment()}).services(),
		(&fakeServices{}).dispatcher())
	t.Cleanup(again.Close)
	if got := again.bar.theme.selected; got != themeDark {
		t.Errorf("selected after reopening = %q", got)
	}
	assertActiveThemeButton(t, again.bar.theme, themeDark)
	assertVariant(t, theme.VariantLight, theme.VariantDark)

	test.Tap(window.bar.theme.button(themeLight))
	assertActiveThemeButton(t, window.bar.theme, themeLight)
	assertVariant(t, theme.VariantDark, theme.VariantLight)
	if got := preferences.String(themePreference); got != "light" {
		t.Errorf("preference = %q", got)
	}

	test.Tap(window.bar.theme.button(themeSystem))
	assertActiveThemeButton(t, window.bar.theme, themeSystem)
	assertVariant(t, theme.VariantDark, theme.VariantDark)
	if got := preferences.String(themePreference); got != "system" {
		t.Errorf("preference = %q", got)
	}
}

// The stored value is external input.
func TestUnknownThemePreference(t *testing.T) {
	app := test.NewTempApp(t)
	app.Preferences().SetString(themePreference, "neon")
	fake := runningAndStopped()
	window := newWindow(app, fake.services(), fake.dispatcher())
	t.Cleanup(window.Close)

	if got := window.bar.theme.selected; got != themeSystem {
		t.Errorf("selected = %q", got)
	}
	assertVariant(t, theme.VariantDark, theme.VariantDark)
}

// Unavailable buttons have no fill, unlike the available ones (FR-021).
func TestUnavailableButtonsHaveNoFill(t *testing.T) {
	for name, variant := range variants {
		brand := newTheme(themeSystem)
		_, _, _, disabled := brand.Color(theme.ColorNameDisabledButton, variant).RGBA()
		_, _, _, available := brand.Color(theme.ColorNameButton, variant).RGBA()
		if disabled != 0 || available != 0xffff {
			t.Errorf("%s: alpha of unavailable = %d, of available = %d", name, disabled, available)
		}
	}
}

func assertActiveThemeButton(t *testing.T, switcher *themeSwitcher, want themeChoice) {
	t.Helper()
	for _, option := range themeChoices {
		got := switcher.button(option.choice).Importance
		expected := widget.LowImportance
		if option.choice == want {
			expected = widget.MediumImportance
		}
		if got != expected {
			t.Errorf("theme button %s importance = %v, want %v", option.choice, got, expected)
		}
	}
}
