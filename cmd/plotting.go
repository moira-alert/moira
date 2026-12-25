package cmd

import (
	"github.com/moira-alert/moira/plotting/themes/palette"
)

// PlottingConfig defines plotting settings shared by Moira services.
type PlottingConfig struct {
	// Palette overrides the default curve colors. Colors are hex strings with or without a leading '#'.
	Palette []string `yaml:"palette"`
}

// GetPalette returns normalized curve colors. A nil palette means theme defaults should be used.
func (config PlottingConfig) GetPalette() ([]string, error) {
	return palette.Normalize(config.Palette)
}

// Validate checks that the configured palette contains valid hex colors.
func (config PlottingConfig) Validate() error {
	_, err := config.GetPalette()

	return err
}
