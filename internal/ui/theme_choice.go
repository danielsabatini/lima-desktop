package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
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

	topBarButtonSize = 30
)

// Original SVG icons for the three theme buttons.
const (
	themeSystemGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" fill-rule="evenodd" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 2a8 8 0 0 1 0 16V4z"/></svg>`
	themeLightGlyph  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M12 7a5 5 0 1 0 0 10 5 5 0 0 0 0-10zm-1-5h2v3h-2V2zm0 17h2v3h-2v-3zM2 11h3v2H2v-2zm17 0h3v2h-3v-2zM4.93 6.34l1.41-1.41 2.12 2.12-1.41 1.41-2.12-2.12zm10.61 10.61 1.41-1.41 2.12 2.12-1.41 1.41-2.12-2.12zM17.66 4.93l1.41 1.41-2.12 2.12-1.41-1.41 2.12-2.12zM7.05 15.54l1.41 1.41-2.12 2.12-1.41-1.41 2.12-2.12z"/></svg>`
	themeDarkGlyph   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M12.5 3a9 9 0 1 0 8.5 11.9A7 7 0 0 1 12.5 3z"/></svg>`
)

// themeChoices are offered in this order.
var themeChoices = []struct {
	choice themeChoice
	name   string
	glyph  string
}{
	{themeSystem, "theme-system.svg", themeSystemGlyph},
	{themeLight, "theme-light.svg", themeLightGlyph},
	{themeDark, "theme-dark.svg", themeDarkGlyph},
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

// themeSwitcher displays the System, Light and Dark icon buttons and highlights
// the active theme.
type themeSwitcher struct {
	selected themeChoice
	buttons  map[themeChoice]*widget.Button
	content  fyne.CanvasObject
}

func (s *themeSwitcher) button(choice themeChoice) *widget.Button {
	return s.buttons[choice]
}

func (s *themeSwitcher) highlight(choice themeChoice) {
	s.selected = choice
	for _, option := range themeChoices {
		button := s.buttons[option.choice]
		if option.choice == choice {
			button.Importance = widget.MediumImportance
		} else {
			button.Importance = widget.LowImportance
		}
		button.Refresh()
	}
}

// applyTheme applies the stored choice and returns the icon switcher that
// changes it.
func applyTheme(app fyne.App) *themeSwitcher {
	// The stored value is external input: anything unknown follows the system.
	stored := themeChoice(app.Preferences().String(themePreference))
	current := themeSystem
	for _, option := range themeChoices {
		if option.choice == stored {
			current = option.choice
		}
	}
	app.Settings().SetTheme(newTheme(current))

	switcher := &themeSwitcher{buttons: map[themeChoice]*widget.Button{}}
	row := container.New(fixedRow{size: fyne.NewSize(topBarButtonSize, topBarButtonSize)})
	for _, option := range themeChoices {
		choice := option.choice
		icon := theme.NewThemedResource(fyne.NewStaticResource(option.name, []byte(option.glyph)))
		button := widget.NewButtonWithIcon("", icon, func() {
			app.Preferences().SetString(themePreference, string(choice))
			app.Settings().SetTheme(newTheme(choice))
			switcher.highlight(choice)
		})
		switcher.buttons[choice] = button
		row.Add(button)
	}
	switcher.content = row
	switcher.highlight(current)
	return switcher
}
