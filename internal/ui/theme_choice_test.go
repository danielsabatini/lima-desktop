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

	if got := window.bar.theme.Selected; got != "System theme" {
		t.Errorf("selected = %q", got)
	}
	assertVariant(t, theme.VariantLight, theme.VariantLight)
	assertVariant(t, theme.VariantDark, theme.VariantDark)
}

func TestChosenThemeIsAppliedAndRemembered(t *testing.T) {
	window := openWindow(t, runningAndStopped())
	preferences := fyne.CurrentApp().Preferences()

	window.bar.theme.SetSelected("Dark theme")
	assertVariant(t, theme.VariantLight, theme.VariantDark)

	// A second window of the same application is what reopening does.
	again := newWindow(fyne.CurrentApp(), (&fakeServices{env: readyEnvironment()}).services(),
		(&fakeServices{}).dispatcher())
	t.Cleanup(again.Close)
	if got := again.bar.theme.Selected; got != "Dark theme" {
		t.Errorf("selected after reopening = %q", got)
	}
	assertVariant(t, theme.VariantLight, theme.VariantDark)

	window.bar.theme.SetSelected("Light theme")
	assertVariant(t, theme.VariantDark, theme.VariantLight)
	if got := preferences.String(themePreference); got != "light" {
		t.Errorf("preference = %q", got)
	}
	window.bar.theme.SetSelected("System theme")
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

	if got := window.bar.theme.Selected; got != "System theme" {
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

// The selector is wide enough for every option, whatever was stored.
func TestThemeSelectorFitsEveryOption(t *testing.T) {
	widths := map[themeChoice]float32{}
	for _, option := range themeChoices {
		app := test.NewTempApp(t)
		app.Preferences().SetString(themePreference, string(option.choice))
		selector := applyTheme(app)
		for _, other := range themeChoices {
			selector.SetSelected(other.label)
			if width := selector.MinSize().Width; widths[option.choice] == 0 {
				widths[option.choice] = width
			} else if width != widths[option.choice] {
				t.Errorf("stored %s: width changes to %v with %s", option.choice, width, other.label)
			}
		}
	}
	if widths[themeDark] != widths[themeSystem] || widths[themeLight] != widths[themeSystem] {
		t.Errorf("widths = %v", widths)
	}
	longest := widget.NewLabel(themeChoices[0].label).MinSize().Width
	if widths[themeDark] <= longest {
		t.Errorf("width = %v, too narrow for %q (%v)", widths[themeDark], themeChoices[0].label, longest)
	}
}
