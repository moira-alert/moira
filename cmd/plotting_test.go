package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlottingConfigGetPalette(t *testing.T) {
	t.Run("empty config returns nil palette", func(t *testing.T) {
		palette, err := PlottingConfig{}.GetPalette()
		require.NoError(t, err)
		assert.Nil(t, palette)
	})

	t.Run("normalizes configured palette", func(t *testing.T) {
		palette, err := PlottingConfig{Palette: []string{"#ff0000", "00ff00"}}.GetPalette()
		require.NoError(t, err)
		assert.Equal(t, []string{"ff0000", "00ff00"}, palette)
	})

	t.Run("validates configured palette", func(t *testing.T) {
		require.NoError(t, PlottingConfig{Palette: []string{"ff0000"}}.Validate())
		require.Error(t, PlottingConfig{Palette: []string{"red"}}.Validate())
	})
}
