// Package config holds settings for the avatar generator, with defaults
// and validation applied at startup.
package config

import (
	"fmt"
	"math/rand"
)

// Config holds all settings for the avatar generator.
// Zero values are replaced with defaults by New().
type Config struct {
	Width    int
	Height   int
	FontSize float64

	// MaxChars: visible chars before "..." (default: 2).
	MaxChars int

	OutputDir string
	FileName  string

	// ColorsPath/FontPath: external file paths. Empty → embedded assets.
	ColorsPath string
	FontPath   string

	// RNG: optional, for deterministic tests. Nil → time-seeded.
	RNG *rand.Rand
}

// New returns cfg with defaults applied to zero fields.
func New(overrides Config) Config {
	cfg := overrides

	if cfg.Width <= 0 {
		cfg.Width = 300
	}
	if cfg.Height <= 0 {
		cfg.Height = 300
	}
	if cfg.FontSize <= 0 {
		cfg.FontSize = 45
	}
	if cfg.MaxChars <= 0 {
		cfg.MaxChars = 2
	}
	if cfg.OutputDir == "" {
		cfg.OutputDir = "."
	}
	if cfg.FileName == "" {
		cfg.FileName = "avatar"
	}
	return cfg
}

// Validate checks cfg for invalid values and returns a descriptive error
// listing all problems found. Call before New() (or pass raw cfg to
// generator.New, which validates first) to fail fast at startup.
//
// Zero values are allowed — they mean "use default" and are filled in
// by New(). Only explicit out-of-range values are rejected.
func Validate(cfg Config) error {
	var errs []string

	if cfg.Width < 0 {
		errs = append(errs, "Width must not be negative")
	}
	if cfg.Width > 10000 {
		errs = append(errs, "Width must not exceed 10000px")
	}
	if cfg.Height < 0 {
		errs = append(errs, "Height must not be negative")
	}
	if cfg.Height > 10000 {
		errs = append(errs, "Height must not exceed 10000px")
	}
	if cfg.FontSize < 0 {
		errs = append(errs, "FontSize must not be negative")
	}
	if cfg.FontSize > 1000 {
		errs = append(errs, "FontSize must not exceed 1000")
	}
	if cfg.MaxChars < 0 {
		errs = append(errs, "MaxChars must not be negative")
	}

	if len(errs) == 0 {
		return nil
	}

	msg := "config validation failed:"
	for _, e := range errs {
		msg += "\n  - " + e
	}
	return fmt.Errorf(msg)
}
