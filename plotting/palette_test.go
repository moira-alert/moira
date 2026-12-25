package plotting

import (
	"testing"
	"time"

	"github.com/moira-alert/go-chart/drawing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePalette(t *testing.T) {
	t.Run("empty string returns nil", func(t *testing.T) {
		result, err := ParsePalette("  ")
		require.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("parses comma-separated colors", func(t *testing.T) {
		result, err := ParsePalette(" #ff0000, 00ff00 ")
		require.NoError(t, err)
		assert.Equal(t, []string{"ff0000", "00ff00"}, result)
	})

	t.Run("returns error for invalid color", func(t *testing.T) {
		_, err := ParsePalette("ff0000,red")
		require.Error(t, err)
	})
}

func TestGetPlotTemplateWithPalette(t *testing.T) {
	location, err := time.LoadLocation("UTC")
	require.NoError(t, err)

	plotTemplate, err := GetPlotTemplateWithPalette("light", []string{"ff0000"}, location)
	require.NoError(t, err)

	curveStyle, _ := plotTemplate.theme.GetSerieStyles(0)
	assert.Equal(t, drawing.Color{R: 255, G: 0, B: 0, A: 90}, curveStyle.StrokeColor)
}

func TestGetPlotTemplateWithInvalidPalette(t *testing.T) {
	location, err := time.LoadLocation("UTC")
	require.NoError(t, err)

	_, err = GetPlotTemplateWithPalette("light", []string{"invalid"}, location)
	require.Error(t, err)
}
