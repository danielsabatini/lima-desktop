package ui

import (
	"encoding/binary"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const (
	colorSurfaceTint    fyne.ThemeColorName = "surfaceTint"
	colorSuccessSurface fyne.ThemeColorName = "successSurface"
	colorWarningSurface fyne.ThemeColorName = "warningSurface"
	colorDangerSurface  fyne.ThemeColorName = "dangerSurface"
	// colorRestart and colorForegroundOnRestart distinguish Restart (yellow)
	// from Stop (amber) in the top action bar.
	colorRestart             fyne.ThemeColorName = "restart"
	colorForegroundOnRestart fyne.ThemeColorName = "foregroundOnRestart"
	// sizeDetailText is 11pt (3pt smaller than default body text) and
	// sizeDetailCaption is 9pt (2pt smaller than default caption text) so
	// fields fit cleanly inside the 3-column details tabs at 800x600.
	sizeDetailText    fyne.ThemeSizeName = "detailText"
	sizeDetailCaption fyne.ThemeSizeName = "detailCaption"
	// sizeTileCaption is 10pt and sizeTileValue 16pt, for the four tiles of the
	// details.
	sizeTileCaption fyne.ThemeSizeName = "tileCaption"
	sizeTileValue   fyne.ThemeSizeName = "tileValue"
)

// brandTheme gives the application its own colors, in the light and dark
// variants chosen by the system. Fonts, icons, sizes and the remaining colors
// are those of the default theme.
//
// The colors are the ones approved in specs/002-visual-identity/contracts, and a
// test keeps both equal and checks their contrast.
type brandTheme struct {
	fyne.Theme
	// choice may replace the variant of the system.
	choice themeChoice
}

func newTheme(choice themeChoice) fyne.Theme {
	return brandTheme{Theme: theme.DefaultTheme(), choice: choice}
}

// Color returns a color of the theme.
func (b brandTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	variant = b.choice.variant(variant)
	light, dark, found := brandColor(name)
	switch {
	case !found:
		return b.Theme.Color(name, variant)
	case variant == theme.VariantDark:
		return rgba(dark)
	default:
		return rgba(light)
	}
}

// Size returns a size of the theme.
func (b brandTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case sizeDetailText:
		return b.Theme.Size(theme.SizeNameText) - 3
	case sizeDetailCaption:
		return b.Theme.Size(theme.SizeNameCaptionText) - 2
	case sizeTileCaption:
		return b.Theme.Size(theme.SizeNameCaptionText) - 1
	case sizeTileValue:
		return b.Theme.Size(theme.SizeNameSubHeadingText) - 2
	default:
		return b.Theme.Size(name)
	}
}

// rgba reads a color written as 0xRRGGBBAA.
func rgba(value uint32) color.NRGBA {
	var channels [4]byte
	binary.BigEndian.PutUint32(channels[:], value)
	return color.NRGBA{R: channels[0], G: channels[1], B: channels[2], A: channels[3]}
}

// brandColor returns the light and dark values of a color defined by the theme.
func brandColor(name fyne.ThemeColorName) (light, dark uint32, found bool) {
	switch name {
	case colorSurfaceTint:
		return 0xf3f6eeff, 0x161b11ff, true
	case colorSuccessSurface:
		return 0xe1f2f0ff, 0x102a27ff, true
	case colorWarningSurface:
		return 0xfff6e8ff, 0x2a2214ff, true
	case colorDangerSurface:
		return 0xfdecebff, 0x2e1513ff, true
	case theme.ColorNameBackground:
		return 0xfbfcf9ff, 0x14180fff, true
	case theme.ColorNameForeground:
		return 0x1a2016ff, 0xeef2e8ff, true
	case theme.ColorNameButton:
		return 0xd3dfbdff, 0x394529ff, true
	// Unavailable buttons are only text, to differ from the available ones.
	case theme.ColorNameDisabledButton:
		return 0x00000000, 0x00000000, true
	// Disabled labels, field borders and place holders share a readable grey.
	case theme.ColorNameDisabled, theme.ColorNameInputBorder, theme.ColorNamePlaceHolder:
		return 0x656c5cff, 0x8b937fff, true
	// The lime green of the brand, only used in highlights.
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return 0x47660fff, 0xb4dc4aff, true
	case theme.ColorNameForegroundOnPrimary:
		return 0xffffffff, 0x16200aff, true
	case theme.ColorNameSelection:
		return 0xe0efbcff, 0x30430fff, true
	// A blue green, so that success is not mistaken for the brand.
	case theme.ColorNameSuccess:
		return 0x00736aff, 0x4fd0c0ff, true
	case theme.ColorNameWarning:
		return 0x8f5300ff, 0xf0ac3cff, true
	case theme.ColorNameError:
		return 0xb3261eff, 0xff8a80ff, true
	case theme.ColorNameForegroundOnError:
		return 0xffffffff, 0x2a0705ff, true
	case theme.ColorNameForegroundOnSuccess:
		return 0xffffffff, 0x06211dff, true
	case theme.ColorNameForegroundOnWarning:
		return 0xffffffff, 0x261700ff, true
	case colorRestart:
		return 0xe8c547ff, 0xf2dd6eff, true
	case colorForegroundOnRestart:
		return 0x1a2016ff, 0x1a2016ff, true
	// Translucent: the toolkit draws it over the color of the focused control.
	case theme.ColorNameFocus:
		return 0x67850dd9, 0x378a0ecc, true
	case theme.ColorNameSeparator:
		return 0xa3ad93ff, 0x333b2aff, true
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground, theme.ColorNameInputBackground:
		return 0xffffffff, 0x1b2115ff, true
	case theme.ColorNameHover:
		return 0x1a201612, 0xffffff14, true
	default:
		return 0, 0, false
	}
}
