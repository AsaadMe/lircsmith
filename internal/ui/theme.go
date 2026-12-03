package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// TVTheme provides a refined, minimalistic dark theme with comfortable spacing.
type TVTheme struct{}

var _ fyne.Theme = (*TVTheme)(nil)

func (t *TVTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 18, G: 22, B: 31, A: 255} // #12161F
	case theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return color.NRGBA{R: 27, G: 33, B: 46, A: 255} // #1B212E
	case theme.ColorNameButton:
		return color.NRGBA{R: 38, G: 47, B: 64, A: 255} // #262F40
	case theme.ColorNameHover:
		return color.NRGBA{R: 49, G: 60, B: 82, A: 255} // #313C52
	case theme.ColorNameSeparator:
		return color.NRGBA{R: 42, G: 50, B: 66, A: 255} // #2A3242
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 56, G: 189, B: 248, A: 255} // #38BDF8
	case theme.ColorNameForeground:
		return color.NRGBA{R: 226, G: 232, B: 240, A: 255} // #E2E8F0
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 148, G: 163, B: 184, A: 255} // #94A3B8
	case theme.ColorNameSuccess:
		return color.NRGBA{R: 34, G: 197, B: 94, A: 255} // #22C55E
	case theme.ColorNameWarning:
		return color.NRGBA{R: 245, G: 158, B: 11, A: 255} // #F59E0B
	case theme.ColorNameError:
		return color.NRGBA{R: 239, G: 68, B: 68, A: 255} // #EF4444
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (t *TVTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *TVTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *TVTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 18
	case theme.SizeNameSubHeadingText:
		return 21
	case theme.SizeNameHeadingText:
		return 26
	case theme.SizeNameCaptionText:
		return 15
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 10
	default:
		return theme.DefaultTheme().Size(name)
	}
}
