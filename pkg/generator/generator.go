// Package generator creates avatar PNG images.
package generator

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	appcolor "github.com/romankurnosov34/avatargen/pkg/color"
	"github.com/romankurnosov34/avatargen/pkg/config"
	"github.com/romankurnosov34/avatargen/pkg/label"
)

// Result is returned after a successful avatar generation.
type Result struct {
	FilePath  string
	ColorHex  string
	ColorName string
}

// Generator creates avatar images.
// Not safe for concurrent use — create one Generator per goroutine.
type Generator struct {
	cfg    config.Config
	colors []appcolor.Color
	font   *opentype.Font
	rng    *rand.Rand
}

// New creates a Generator from cfg, applying defaults and validation.
// Embedded font/colors are used when ColorsPath/FontPath are empty.
func New(cfg config.Config, embeddedFont []byte, embeddedColors []byte) (*Generator, error) {
	if err := config.Validate(cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	cfg = config.New(cfg)

	colorBytes := embeddedColors
	if cfg.ColorsPath != "" {
		data, err := os.ReadFile(cfg.ColorsPath)
		if err != nil {
			return nil, fmt.Errorf("reading colors file: %w", err)
		}
		colorBytes = data
	}
	if len(colorBytes) == 0 {
		return nil, fmt.Errorf("no colors available: ColorsPath is empty and no embedded colors provided")
	}

	colors, err := appcolor.ParseJSON(colorBytes)
	if err != nil {
		return nil, fmt.Errorf("parsing colors: %w", err)
	}

	fontBytes := embeddedFont
	if cfg.FontPath != "" {
		data, err := os.ReadFile(cfg.FontPath)
		if err != nil {
			return nil, fmt.Errorf("reading font file: %w", err)
		}
		fontBytes = data
	}
	if len(fontBytes) == 0 {
		return nil, fmt.Errorf("no font available: FontPath is empty and no embedded font provided")
	}

	f, err := opentype.Parse(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("parsing font: %w", err)
	}

	rng := cfg.RNG
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	return &Generator{cfg: cfg, colors: colors, font: f, rng: rng}, nil
}

// NewWithRNG is a convenience constructor; equivalent to setting cfg.RNG.
func NewWithRNG(cfg config.Config, embeddedFont []byte, embeddedColors []byte, rng *rand.Rand) (*Generator, error) {
	cfg.RNG = rng
	return New(cfg, embeddedFont, embeddedColors)
}

// Generate creates an avatar PNG for email and saves it using cfg.FileName.
func (g *Generator) Generate(email string) (*Result, error) {
	return g.generate(email, g.cfg.FileName)
}

// GenerateForUser creates an avatar named "user_<id>". Does not mutate cfg.
func (g *Generator) GenerateForUser(userID int, email string) (*Result, error) {
	return g.generate(email, fmt.Sprintf("user_%d", userID))
}

func (g *Generator) generate(email, fileName string) (*Result, error) {
	if email == "" {
		return nil, fmt.Errorf("email must not be empty")
	}

	chosen := g.colors[g.rng.Intn(len(g.colors))]
	bgRGBA, err := chosen.ToRGBA()
	if err != nil {
		return nil, fmt.Errorf("invalid background color %q: %w", chosen.Hex, err)
	}
	textColor := appcolor.ContrastColor(bgRGBA)

	img := image.NewRGBA(image.Rect(0, 0, g.cfg.Width, g.cfg.Height))
	draw.Draw(img, img.Bounds(), &image.Uniform{bgRGBA}, image.Point{}, draw.Src)

	letter := label.FirstLetter(email)
	if err := g.drawText(img, letter, textColor); err != nil {
		return nil, fmt.Errorf("drawing text: %w", err)
	}

	if err := os.MkdirAll(g.cfg.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("creating output dir %q: %w", g.cfg.OutputDir, err)
	}

	outPath := filepath.Join(g.cfg.OutputDir, fileName+".png")
	f, err := os.Create(outPath)
	if err != nil {
		return nil, fmt.Errorf("creating file %q: %w", outPath, err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return nil, fmt.Errorf("encoding PNG: %w", err)
	}

	return &Result{FilePath: outPath, ColorHex: chosen.Hex, ColorName: chosen.Name}, nil
}

// drawText centres text on img using a font.Drawer (opentype face).
func (g *Generator) drawText(img *image.RGBA, text string, textColor color.RGBA) error {
	face, err := opentype.NewFace(g.font, &opentype.FaceOptions{
		Size:    g.cfg.FontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return fmt.Errorf("creating font face: %w", err)
	}
	defer face.Close()

	r := []rune(text)[0]
	advance, _ := face.GlyphAdvance(r)
	glyphWidth := advance.Ceil()

	metrics := face.Metrics()
	ascent := metrics.Ascent.Ceil()
	descent := metrics.Descent.Ceil()
	glyphHeight := ascent + descent

	x := (g.cfg.Width - glyphWidth) / 2
	y := (g.cfg.Height-glyphHeight)/2 + ascent

	d := &font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{textColor},
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
	return nil
}
