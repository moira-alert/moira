// Package palette provides shared curve color palette helpers for plot themes.
package palette

import (
	"fmt"
	"regexp"
	"strings"
)

// defaultPalette is the default plot curve color palette.
var defaultPalette = []string{ //nolint:gochecknoglobals
	`89da59`, `90afc5`, `375e97`, `ffbb00`, `5bc8ac`, `4cb5f5`, `6ab187`, `ec96a4`,
	`f0810f`, `f9a603`, `a1be95`, `e2dfa2`, `ebdf00`, `5b7065`, `eb8a3e`, `217ca3`,
}

var hexColorPattern = regexp.MustCompile(`^#?(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// DefaultPalette returns a copy of the default plot curve color palette.
func DefaultPalette() []string {
	return append([]string(nil), defaultPalette...)
}

// Normalize validates curve colors and removes leading '#' characters.
// An empty palette returns nil so callers can fall back to theme defaults.
func Normalize(colors []string) ([]string, error) {
	if len(colors) == 0 {
		return nil, nil
	}

	normalized := make([]string, len(colors))

	for ind, color := range colors {
		normalizedColor := strings.TrimSpace(color)
		if !hexColorPattern.MatchString(normalizedColor) {
			return nil, fmt.Errorf("invalid palette color %q at index %d: expected hex color like 89da59 or #89da59", color, ind)
		}

		normalized[ind] = strings.TrimPrefix(normalizedColor, "#")
	}

	return normalized, nil
}

// Resolve validates curve colors and falls back to the default palette when none are provided.
func Resolve(colors []string) ([]string, error) {
	normalized, err := Normalize(colors)
	if err != nil {
		return nil, err
	}

	if len(normalized) == 0 {
		return DefaultPalette(), nil
	}

	return normalized, nil
}
