package ui

import (
	"encoding/hex"
	"image/color"
	"math"
	"os"
	"regexp"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// contractFile holds the approved colours.
const contractFile = "../../specs/002-visual-identity/contracts/visual.md"

var variants = map[string]fyne.ThemeVariant{"light": theme.VariantLight, "dark": theme.VariantDark}

// parseColor reads "#rrggbb" or "#rrggbbaa".
func parseColor(t *testing.T, text string) color.NRGBA {
	t.Helper()
	if len(text) == len("#rrggbb") {
		text += "ff"
	}
	channels, err := hex.DecodeString(text[1:])
	if err != nil || len(channels) != 4 {
		t.Fatalf("invalid color %q: %v", text, err)
	}
	return color.NRGBA{R: channels[0], G: channels[1], B: channels[2], A: channels[3]}
}

func TestThemeFollowsTheContract(t *testing.T) {
	content, err := os.ReadFile(contractFile)
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile("(?m)^\\| `(\\w+)` \\| `(#[0-9a-f]{6,8})` \\| `(#[0-9a-f]{6,8})` \\|")
	rows := row.FindAllStringSubmatch(string(content), -1)
	if len(rows) != len(themeColors) {
		t.Errorf("the contract has %d colors and the test knows %d", len(rows), len(themeColors))
	}

	brand := newTheme(themeSystem)
	for _, match := range rows {
		name, found := themeColors[match[1]]
		if !found {
			t.Errorf("unknown color %q", match[1])
			continue
		}
		for variant, text := range map[string]string{"light": match[2], "dark": match[3]} {
			got := color.NRGBAModel.Convert(brand.Color(name, variants[variant]))
			if want := parseColor(t, text); got != want {
				t.Errorf("%s %s = %v, want %s", variant, match[1], got, text)
			}
		}
	}
}

// themeColors maps the names of the contract to the toolkit.
var themeColors = map[string]fyne.ThemeColorName{
	"Background": theme.ColorNameBackground, "Foreground": theme.ColorNameForeground,
	"Button": theme.ColorNameButton, "DisabledButton": theme.ColorNameDisabledButton,
	"Disabled": theme.ColorNameDisabled, "Primary": theme.ColorNamePrimary,
	"ForegroundOnPrimary": theme.ColorNameForegroundOnPrimary, "Selection": theme.ColorNameSelection,
	"Success": theme.ColorNameSuccess, "Warning": theme.ColorNameWarning, "Error": theme.ColorNameError,
	"ForegroundOnError":   theme.ColorNameForegroundOnError,
	"ForegroundOnSuccess": theme.ColorNameForegroundOnSuccess,
	"ForegroundOnWarning": theme.ColorNameForegroundOnWarning,
	"Restart":             colorRestart,
	"ForegroundOnRestart": colorForegroundOnRestart, "Focus": theme.ColorNameFocus,
	"Hyperlink": theme.ColorNameHyperlink, "InputBorder": theme.ColorNameInputBorder,
	"PlaceHolder": theme.ColorNamePlaceHolder, "Separator": theme.ColorNameSeparator,
	"OverlayBackground": theme.ColorNameOverlayBackground, "MenuBackground": theme.ColorNameMenuBackground,
	"InputBackground": theme.ColorNameInputBackground, "Hover": theme.ColorNameHover,
}

// over draws a translucent color on an opaque one, as the toolkit does.
func over(base, top color.NRGBA) color.NRGBA {
	alpha := float64(top.A) / 255
	mix := func(b, t uint8) uint8 { return uint8(math.Round(float64(t)*alpha + float64(b)*(1-alpha))) }
	return color.NRGBA{R: mix(base.R, top.R), G: mix(base.G, top.G), B: mix(base.B, top.B), A: 255}
}

// contrast is the ratio defined by WCAG 2.1.
func contrast(a, b color.NRGBA) float64 {
	luminance := func(c color.NRGBA) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	light, dark := luminance(a), luminance(b)
	if light < dark {
		light, dark = dark, light
	}
	return (light + 0.05) / (dark + 0.05)
}

// pair lists colors that are drawn over each other. A name ending in focused is
// the color as the toolkit draws it with the focus.
type pair struct {
	foregrounds, backgrounds []string
	minimum                  float64
}

const focused = " focused"

// contrastPairs follows the table "Contrast Pairs" of the contract.
var contrastPairs = []pair{
	{
		foregrounds: []string{"Foreground"},
		backgrounds: []string{
			"Background", "Button", "Selection", "OverlayBackground", "InputBackground",
			"Button" + focused, "InputBackground" + focused,
		},
		minimum: 4.5,
	},
	{[]string{"ForegroundOnPrimary"}, []string{"Primary", "Primary" + focused}, 4.5},
	{[]string{"ForegroundOnError"}, []string{"Error", "Error" + focused}, 4.5},
	{[]string{"ForegroundOnSuccess"}, []string{"Success"}, 4.5},
	{[]string{"ForegroundOnWarning"}, []string{"Warning"}, 4.5},
	{[]string{"ForegroundOnRestart"}, []string{"Restart"}, 4.5},
	{[]string{"Hyperlink", "Error", "Warning"}, []string{"Background", "OverlayBackground"}, 4.5},
	{[]string{"Disabled"}, []string{"Background", "OverlayBackground"}, 3},
	{[]string{"Success", "Warning", "Disabled"}, []string{"Selection"}, 3},
	{[]string{"Primary", "InputBorder"}, []string{"Background", "OverlayBackground"}, 3},
	{[]string{"Button" + focused, "Primary" + focused, "Error" + focused}, []string{"Background", "OverlayBackground"}, 3},
	// The outline of a link; dialogs have no links.
	{[]string{"Background" + focused}, []string{"Background"}, 3},
}

func TestThemeContrast(t *testing.T) {
	brand := newTheme(themeSystem)
	for variantName, variant := range variants {
		for _, p := range contrastPairs {
			assertContrast(t, variantName, drawnColor(brand, variant), p)
		}
	}
}

func TestDialogSurfaceContrast(t *testing.T) {
	brand := newTheme(themeSystem)
	pairs := map[fyne.ThemeColorName]fyne.ThemeColorName{
		colorSurfaceTint:         theme.ColorNameForeground,
		theme.ColorNameSelection: theme.ColorNamePrimary,
		colorSuccessSurface:      theme.ColorNameSuccess,
		colorWarningSurface:      theme.ColorNameWarning,
		colorDangerSurface:       theme.ColorNameError,
	}
	for name, variant := range variants {
		for surface, foreground := range pairs {
			bg := color.NRGBAModel.Convert(brand.Color(surface, variant)).(color.NRGBA)
			fg := color.NRGBAModel.Convert(brand.Color(foreground, variant)).(color.NRGBA)
			if ratio := contrast(bg, fg); ratio < 4.5 {
				t.Errorf("%s %s contrast = %.2f, want at least 4.5", name, surface, ratio)
			}
		}
	}
}

// drawnColor returns how a named color of the contract appears on screen.
func drawnColor(brand fyne.Theme, variant fyne.ThemeVariant) func(string) color.NRGBA {
	lookup := func(name fyne.ThemeColorName) color.NRGBA {
		c, _ := color.NRGBAModel.Convert(brand.Color(name, variant)).(color.NRGBA)
		return c
	}
	return func(name string) color.NRGBA {
		base, isFocused := strings.CutSuffix(name, focused)
		if isFocused {
			return over(lookup(themeColors[base]), lookup(theme.ColorNameFocus))
		}
		return lookup(themeColors[base])
	}
}

func assertContrast(t *testing.T, variant string, colorOf func(string) color.NRGBA, p pair) {
	t.Helper()
	for _, foreground := range p.foregrounds {
		for _, background := range p.backgrounds {
			if got := contrast(colorOf(foreground), colorOf(background)); got < p.minimum {
				t.Errorf("%s: %s on %s = %.2f, want %.1f", variant, foreground, background, got, p.minimum)
			}
		}
	}
}

// Everything the theme does not define comes from the default one.
func TestThemeKeepsTheRestOfTheDefault(t *testing.T) {
	test.NewTempApp(t)
	brand, base := newTheme(themeSystem), theme.DefaultTheme()

	if brand.Color(theme.ColorNameShadow, theme.VariantDark) != base.Color(theme.ColorNameShadow, theme.VariantDark) {
		t.Error("the shadow color changed")
	}
	if brand.Size(theme.SizeNameText) != base.Size(theme.SizeNameText) {
		t.Error("the text size changed")
	}
	if brand.Font(fyne.TextStyle{Bold: true}) != base.Font(fyne.TextStyle{Bold: true}) {
		t.Error("the font changed")
	}
	if got, want := brand.Size(sizeDetailText), base.Size(theme.SizeNameText)-3; got != want {
		t.Errorf("sizeDetailText = %v, want %v", got, want)
	}
	if got, want := brand.Size(sizeDetailCaption), base.Size(theme.SizeNameCaptionText)-2; got != want {
		t.Errorf("sizeDetailCaption = %v, want %v", got, want)
	}
}

func TestWindowAppliesTheTheme(t *testing.T) {
	openWindow(t, runningAndStopped())

	if _, ok := fyne.CurrentApp().Settings().Theme().(brandTheme); !ok {
		t.Errorf("theme = %T", fyne.CurrentApp().Settings().Theme())
	}
}

// In the light variant a thin line needs more contrast to be seen.
func TestLightBordersAreVisible(t *testing.T) {
	colorOf := drawnColor(newTheme(themeSystem), theme.VariantLight)

	if got := contrast(colorOf("Separator"), colorOf("Background")); got < 2 {
		t.Errorf("border contrast = %.2f, want at least 2", got)
	}
}
