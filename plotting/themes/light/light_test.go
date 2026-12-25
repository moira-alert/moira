package light_test

import (
	"testing"

	"github.com/golang/freetype/truetype"
	"github.com/moira-alert/go-chart/drawing"
	"github.com/moira-alert/moira/plotting/fonts"
	"github.com/moira-alert/moira/plotting/themes/light"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getTestFont(t *testing.T) *truetype.Font {
	t.Helper()

	font, err := truetype.Parse(fonts.DejaVuSans)
	require.NoError(t, err)

	return font
}

func TestNewThemeWithPalette(t *testing.T) {
	font := getTestFont(t)

	t.Run("uses custom palette and wraps around", func(t *testing.T) {
		theme, err := light.NewThemeWithPalette(font, []string{"#ff0000", "00ff00"})
		require.NoError(t, err)

		curveStyle, _ := theme.GetSerieStyles(0)
		assert.Equal(t, drawing.Color{R: 255, G: 0, B: 0, A: 90}, curveStyle.StrokeColor)

		curveStyle, _ = theme.GetSerieStyles(1)
		assert.Equal(t, drawing.Color{R: 0, G: 255, B: 0, A: 90}, curveStyle.StrokeColor)

		curveStyle, _ = theme.GetSerieStyles(2)
		assert.Equal(t, drawing.Color{R: 255, G: 0, B: 0, A: 90}, curveStyle.StrokeColor)
	})

	t.Run("uses default palette when empty", func(t *testing.T) {
		theme, err := light.NewTheme(font)
		require.NoError(t, err)

		curveStyle, _ := theme.GetSerieStyles(0)
		assert.Equal(t, drawing.Color{R: 0x89, G: 0xda, B: 0x59, A: 90}, curveStyle.StrokeColor)
	})

	t.Run("returns error for invalid palette", func(t *testing.T) {
		_, err := light.NewThemeWithPalette(font, []string{"not-a-color"})
		require.Error(t, err)
	})
}
