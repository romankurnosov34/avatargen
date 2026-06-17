// Package color provides color types and utilities for avatar generation.
package color

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
)

// Color represents a named color with its hex value.
type Color struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
	R    string `json:"r"`
	G    string `json:"g"`
	B    string `json:"b"`
}

// ToRGBA converts the Color's hex value to an image/color.RGBA.
func (c Color) ToRGBA() (color.RGBA, error) {
	return HexToRGBA(c.Hex)
}

// HexToRGBA parses a hex color string (e.g. "#E74C3C") into color.RGBA.
func HexToRGBA(hex string) (color.RGBA, error) {
	if len(hex) == 0 {
		return color.RGBA{}, fmt.Errorf("empty hex color")
	}
	if hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) != 6 {
		return color.RGBA{}, fmt.Errorf("invalid hex color length: %q", hex)
	}
	var r, g, b uint8
	_, err := fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("invalid hex color %q: %w", hex, err)
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}

// ContrastColor returns either white or black depending on which gives
// better contrast against the provided background color.
// Uses the WCAG relative luminance formula.
func ContrastColor(bg color.RGBA) color.RGBA {
	r := linearize(float64(bg.R) / 255.0)
	g := linearize(float64(bg.G) / 255.0)
	b := linearize(float64(bg.B) / 255.0)
	luminance := 0.2126*r + 0.7152*g + 0.0722*b

	// Threshold: if background is dark, use white; otherwise black.
	if luminance < 0.5 {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return color.RGBA{R: 0, G: 0, B: 0, A: 255}
}

func linearize(c float64) float64 {
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// LoadFromFile loads a color palette from a JSON file.
func LoadFromFile(path string) ([]Color, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading colors file %q: %w", path, err)
	}
	return ParseJSON(data)
}

// ParseJSON parses a JSON byte slice into a slice of Color.
func ParseJSON(data []byte) ([]Color, error) {
	var colors []Color
	if err := json.Unmarshal(data, &colors); err != nil {
		return nil, fmt.Errorf("parsing colors JSON: %w", err)
	}
	if len(colors) == 0 {
		return nil, fmt.Errorf("colors list is empty")
	}
	return colors, nil
}
