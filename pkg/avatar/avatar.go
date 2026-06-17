// Package avatar is the public API for the avatar generator library.
package avatar

import (
	_ "embed"

	"github.com/romankurnosov34/avatargen/pkg/config"
	"github.com/romankurnosov34/avatargen/pkg/generator"
)

//go:embed assets/font.ttf
var embeddedFont []byte

//go:embed assets/colors.json
var embeddedColors []byte

type Generator = generator.Generator
type Result = generator.Result

// NewDefault creates a Generator using embedded assets and default config.
func NewDefault() (*Generator, error) {
	return generator.New(config.Config{}, embeddedFont, embeddedColors)
}

// New creates a Generator with custom config. ColorsPath/FontPath override
// the embedded assets if set.
func New(cfg config.Config) (*Generator, error) {
	return generator.New(cfg, embeddedFont, embeddedColors)
}
