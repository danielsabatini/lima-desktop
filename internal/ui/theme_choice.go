package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// themeChoice is the theme chosen by the user, as stored in the preferences.
type themeChoice string

const (
	themeSystem themeChoice = "system"
	themeLight  themeChoice = "light"
	themeDark   themeChoice = "dark"

	// themePreference is the only value the application stores (FR-023).
	themePreference = "theme"
)

// themeChoices are offered in this order.
var themeChoices = []struct {
	choice themeChoice
	label  string
}{
	{themeSystem, "System theme"},
	{themeLight, "Light theme"},
	{themeDark, "Dark theme"},
}

// variant returns the variant to draw, given the one of the system.
func (c themeChoice) variant(system fyne.ThemeVariant) fyne.ThemeVariant {
	switch c {
	case themeLight:
		return theme.VariantLight
	case themeDark:
		return theme.VariantDark
	default:
		return system
	}
}

// applyTheme applies the stored choice and returns the control that changes it.
func applyTheme(app fyne.App) *widget.Select {
	// The stored value is external input: anything unknown follows the system.
	stored := themeChoice(app.Preferences().String(themePreference))
	current := themeChoices[0]
	labels := make([]string, 0, len(themeChoices))
	for _, option := range themeChoices {
		labels = append(labels, option.label)
		if option.choice == stored {
			current = option
		}
	}
	app.Settings().SetTheme(newTheme(current.choice))

	// Built without widget.NewSelect, which looks up a translated place holder,
	// while every text of the application is in English.
	// The width follows the place holder, so it is the longest label; it is never
	// shown, because an option is always selected.
	selector := &widget.Select{Options: labels, PlaceHolder: themeChoices[0].label}
	selector.ExtendBaseWidget(selector)
	selector.SetSelected(current.label)
	selector.OnChanged = func(label string) {
		for _, option := range themeChoices {
			if option.label == label {
				app.Preferences().SetString(themePreference, string(option.choice))
				app.Settings().SetTheme(newTheme(option.choice))
			}
		}
	}
	return selector
}
