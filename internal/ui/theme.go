package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// MacPGPTheme keeps Fyne's accessibility-aware metrics and fonts while using
// the dark graphite/orange visual language of the reference application.
type MacPGPTheme struct{}

var (
	accentColor  = color.NRGBA{R: 255, G: 149, B: 48, A: 255}
	successColor = color.NRGBA{R: 82, G: 199, B: 132, A: 255}
	warningColor = color.NRGBA{R: 255, G: 180, B: 80, A: 255}
)

func (MacPGPTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return accentColor
	case theme.ColorNameFocus:
		return color.NRGBA{R: 255, G: 149, B: 48, A: 170}
	case theme.ColorNameSelection:
		return color.NRGBA{R: 255, G: 149, B: 48, A: 28}
	case theme.ColorNameBackground:
		return color.NRGBA{R: 24, G: 24, B: 27, A: 255}
	case theme.ColorNameForeground:
		return color.NRGBA{R: 235, G: 235, B: 238, A: 255}
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 140, G: 140, B: 150, A: 255}
	case theme.ColorNameButton:
		return color.NRGBA{R: 46, G: 46, B: 52, A: 255}
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 17, G: 17, B: 20, A: 255}
	case theme.ColorNameInputBorder:
		return color.NRGBA{R: 62, G: 62, B: 70, A: 255}
	case theme.ColorNameHeaderBackground:
		return color.NRGBA{R: 19, G: 19, B: 22, A: 255}
	case theme.ColorNameMenuBackground:
		return color.NRGBA{R: 34, G: 34, B: 39, A: 255}
	case theme.ColorNameOverlayBackground:
		return color.NRGBA{R: 28, G: 28, B: 32, A: 255}
	case theme.ColorNameHover:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 14}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 10}
	case theme.ColorNameSeparator:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 24}
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 150}
	case theme.ColorNameSuccess:
		return successColor
	case theme.ColorNameWarning:
		return warningColor
	case theme.ColorNameHyperlink:
		return accentColor
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 70}
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (MacPGPTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (MacPGPTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (MacPGPTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 17
	case theme.SizeNameInputRadius:
		return 10
	case theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameScrollBar:
		return 10
	case theme.SizeNameScrollBarSmall:
		return 4
	}
	return theme.DefaultTheme().Size(name)
}
