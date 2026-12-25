package palette

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalize(t *testing.T) {
	t.Run("empty palette returns nil", func(t *testing.T) {
		result, err := Normalize(nil)
		require.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("normalizes valid colors", func(t *testing.T) {
		result, err := Normalize([]string{" #FF0000 ", "00ff00", "abc", "#123456"})
		require.NoError(t, err)
		assert.Equal(t, []string{"FF0000", "00ff00", "abc", "123456"}, result)
	})

	t.Run("default palette returns a copy", func(t *testing.T) {
		first := DefaultPalette()
		first[0] = "000000"

		require.Equal(t, "89da59", DefaultPalette()[0])
	})

	t.Run("returns error for invalid colors", func(t *testing.T) {
		invalidPalettes := [][]string{
			{"red"},
			{"#12"},
			{""},
			{"#gggggg"},
			{"12345"},
			{"1234567"},
		}

		for _, palette := range invalidPalettes {
			_, err := Normalize(palette)
			require.Error(t, err)
		}
	})
}
