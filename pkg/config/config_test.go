package config

import (
	"math/rand"
	"strings"
	"testing"
)

func TestNewDefaults(t *testing.T) {
	cfg := New(Config{})

	if cfg.Width != 300 {
		t.Errorf("default Width = %d, want 300", cfg.Width)
	}
	if cfg.Height != 300 {
		t.Errorf("default Height = %d, want 300", cfg.Height)
	}
	if cfg.FontSize != 45 {
		t.Errorf("default FontSize = %f, want 45", cfg.FontSize)
	}
	if cfg.MaxChars != 2 {
		t.Errorf("default MaxChars = %d, want 2", cfg.MaxChars)
	}
	if cfg.OutputDir != "." {
		t.Errorf("default OutputDir = %q, want \".\"", cfg.OutputDir)
	}
	if cfg.FileName != "avatar" {
		t.Errorf("default FileName = %q, want \"avatar\"", cfg.FileName)
	}
	if cfg.RNG != nil {
		t.Error("default RNG should be nil (generator creates its own)")
	}
}

func TestNewOverrides(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	cfg := New(Config{
		Width:     512,
		Height:    512,
		FontSize:  60,
		MaxChars:  3,
		OutputDir: "/tmp",
		FileName:  "myavatar",
		RNG:       rng,
	})

	if cfg.Width != 512 {
		t.Errorf("Width = %d, want 512", cfg.Width)
	}
	if cfg.Height != 512 {
		t.Errorf("Height = %d, want 512", cfg.Height)
	}
	if cfg.FontSize != 60 {
		t.Errorf("FontSize = %f, want 60", cfg.FontSize)
	}
	if cfg.MaxChars != 3 {
		t.Errorf("MaxChars = %d, want 3", cfg.MaxChars)
	}
	if cfg.OutputDir != "/tmp" {
		t.Errorf("OutputDir = %q, want \"/tmp\"", cfg.OutputDir)
	}
	if cfg.FileName != "myavatar" {
		t.Errorf("FileName = %q, want \"myavatar\"", cfg.FileName)
	}
	if cfg.RNG != rng {
		t.Error("RNG pointer should be preserved")
	}
}

func TestNewPartialOverride(t *testing.T) {
	cfg := New(Config{Width: 128})

	if cfg.Width != 128 {
		t.Errorf("Width = %d, want 128", cfg.Width)
	}
	if cfg.Height != 300 {
		t.Errorf("Height = %d, want 300 (default)", cfg.Height)
	}
}

func TestRNGPreservedThroughNew(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	cfg := New(Config{RNG: rng})
	if cfg.RNG != rng {
		t.Error("RNG must survive config.New()")
	}
}

// --- Validate ---
//
// Validate runs on the RAW config, before New() fills in defaults.
// Zero values mean "use default" and must pass; only explicit
// negative/out-of-range values are rejected.

func TestValidate_ZeroValuesAreValid(t *testing.T) {
	if err := Validate(Config{}); err != nil {
		t.Errorf("zero-value config should be valid (defaults apply): %v", err)
	}
}

func TestValidate_NegativeWidth(t *testing.T) {
	if err := Validate(Config{Width: -10}); err == nil {
		t.Error("expected error for negative Width")
	}
}

func TestValidate_WidthTooLarge(t *testing.T) {
	if err := Validate(Config{Width: 20000}); err == nil {
		t.Error("expected error for Width > 10000")
	}
}

func TestValidate_NegativeHeight(t *testing.T) {
	if err := Validate(Config{Height: -1}); err == nil {
		t.Error("expected error for negative Height")
	}
}

func TestValidate_NegativeFontSize(t *testing.T) {
	if err := Validate(Config{FontSize: -5}); err == nil {
		t.Error("expected error for negative FontSize")
	}
}

func TestValidate_FontSizeTooLarge(t *testing.T) {
	if err := Validate(Config{FontSize: 5000}); err == nil {
		t.Error("expected error for FontSize > 1000")
	}
}

func TestValidate_NegativeMaxChars(t *testing.T) {
	if err := Validate(Config{MaxChars: -1}); err == nil {
		t.Error("expected error for negative MaxChars")
	}
}

func TestValidate_ValidNonZeroConfig(t *testing.T) {
	cfg := New(Config{Width: 512, Height: 512, FontSize: 60, MaxChars: 3})
	if err := Validate(cfg); err != nil {
		t.Errorf("valid config should pass: %v", err)
	}
}

func TestValidate_MultipleErrors(t *testing.T) {
	cfg := Config{Width: -1, Height: -1, FontSize: -1, MaxChars: -1}
	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"Width", "Height", "FontSize", "MaxChars"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q, got: %v", want, err)
		}
	}
}
