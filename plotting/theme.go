package plotting

import (
	"strings"

	"github.com/golang/freetype/truetype"

	"github.com/moira-alert/moira"
	"github.com/moira-alert/moira/plotting/fonts"
	"github.com/moira-alert/moira/plotting/themes/dark"
	"github.com/moira-alert/moira/plotting/themes/light"
	"github.com/moira-alert/moira/plotting/themes/palette"
)

const (
	darkPlotTheme  = "dark"
	lightPlotTheme = "light"
)

// getPlotTheme returns plot theme with an optional custom curve palette.
func getPlotTheme(plotTheme string, curveColors []string) (moira.PlotTheme, error) {
	// TODO: rewrite light theme
	var err error

	var theme moira.PlotTheme

	themeFont, err := getDefaultFont()
	if err != nil {
		return nil, err
	}

	switch plotTheme {
	case darkPlotTheme:
		theme, err = dark.NewThemeWithPalette(themeFont, curveColors)
		if err != nil {
			return nil, err
		}
	case lightPlotTheme:
		fallthrough
	default:
		theme, err = light.NewThemeWithPalette(themeFont, curveColors)
		if err != nil {
			return nil, err
		}
	}

	return theme, nil
}

// ParsePalette parses a comma-separated list of hex curve colors.
func ParsePalette(rawPalette string) ([]string, error) {
	if strings.TrimSpace(rawPalette) == "" {
		return nil, nil
	}

	return palette.Normalize(strings.Split(rawPalette, ","))
}

// getDefaultFont returns default font.
func getDefaultFont() (*truetype.Font, error) {
	ttf, err := truetype.Parse(fonts.DejaVuSans)
	if err != nil {
		return nil, err
	}

	return ttf, nil
}
