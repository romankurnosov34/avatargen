package generator

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/romankurnosov34/avatargen/pkg/config"
)

func loadAssets(t *testing.T) (fontBytes, colorBytes []byte) {
	t.Helper()
	root := filepath.Join("..", "..", "assets")

	fb, err := os.ReadFile(filepath.Join(root, "font.ttf"))
	if err != nil {
		t.Fatalf("load font: %v", err)
	}
	cb, err := os.ReadFile(filepath.Join(root, "colors.json"))
	if err != nil {
		t.Fatalf("load colors: %v", err)
	}
	return fb, cb
}

func TestNew_Success(t *testing.T) {
	fb, cb := loadAssets(t)
	g, err := New(config.Config{}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if g == nil {
		t.Fatal("expected non-nil generator")
	}
}

func TestNew_WithConfigRNG(t *testing.T) {
	// RNG can be set directly in Config — the recommended way per the review.
	fb, cb := loadAssets(t)
	rng := rand.New(rand.NewSource(42))
	g, err := New(config.Config{RNG: rng}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if g.rng != rng {
		t.Error("Generator should use the RNG provided in Config")
	}
}

func TestNew_NoFont(t *testing.T) {
	_, cb := loadAssets(t)
	_, err := New(config.Config{}, nil, cb)
	if err == nil {
		t.Fatal("expected error when no font provided")
	}
}

func TestNew_NoColors(t *testing.T) {
	fb, _ := loadAssets(t)
	_, err := New(config.Config{}, fb, nil)
	if err == nil {
		t.Fatal("expected error when no colors provided")
	}
}

func TestGenerate_CreatesFile(t *testing.T) {
	fb, cb := loadAssets(t)
	dir := t.TempDir()

	cfg := config.Config{
		OutputDir: dir,
		FileName:  "test_avatar",
		RNG:       rand.New(rand.NewSource(42)),
	}
	g, err := New(cfg, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	result, err := g.Generate("user@example.com")
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if !strings.HasSuffix(result.FilePath, ".png") {
		t.Errorf("FilePath %q should end with .png", result.FilePath)
	}
	if result.ColorHex == "" {
		t.Error("ColorHex should not be empty")
	}
	if result.ColorName == "" {
		t.Error("ColorName should not be empty")
	}
	if _, err := os.Stat(result.FilePath); os.IsNotExist(err) {
		t.Errorf("generated file not found at %q", result.FilePath)
	}
}

func TestGenerate_EmptyEmail(t *testing.T) {
	fb, cb := loadAssets(t)
	g, err := New(config.Config{}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	_, err = g.Generate("")
	if err == nil {
		t.Fatal("expected error for empty email")
	}
}

func TestGenerate_DeterministicColor(t *testing.T) {
	// Same seed → same color, regardless of email.
	fb, cb := loadAssets(t)
	dir := t.TempDir()

	r1, err := New(config.Config{OutputDir: dir, RNG: rand.New(rand.NewSource(99))}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	res1, err := r1.Generate("a@b.com")
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	r2, err := New(config.Config{OutputDir: dir, RNG: rand.New(rand.NewSource(99))}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	res2, err := r2.Generate("x@y.com")
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if res1.ColorHex != res2.ColorHex {
		t.Errorf("same seed should pick same color: %q vs %q", res1.ColorHex, res2.ColorHex)
	}
}

func TestGenerateForUser_FileNaming(t *testing.T) {
	fb, cb := loadAssets(t)
	dir := t.TempDir()

	g, err := New(config.Config{OutputDir: dir}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	result, err := g.GenerateForUser(42, "roman@example.com")
	if err != nil {
		t.Fatalf("GenerateForUser() error: %v", err)
	}

	expected := filepath.Join(dir, "user_42.png")
	if result.FilePath != expected {
		t.Errorf("FilePath = %q, want %q", result.FilePath, expected)
	}
	if _, err := os.Stat(expected); os.IsNotExist(err) {
		t.Errorf("file not found: %q", expected)
	}
}

func TestGenerateForUser_DoesNotMutateConfig(t *testing.T) {
	fb, cb := loadAssets(t)
	dir := t.TempDir()

	g, err := New(config.Config{OutputDir: dir, FileName: "default"}, fb, cb)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	_, err = g.GenerateForUser(1, "user@x.com")
	if err != nil {
		t.Fatalf("GenerateForUser() error: %v", err)
	}

	// Normal Generate must still use "default" filename — config was not mutated.
	result, err := g.Generate("other@x.com")
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if !strings.HasSuffix(result.FilePath, "default.png") {
		t.Errorf("FileName was mutated; FilePath = %q", result.FilePath)
	}
}

// TestNewWithRNG verifies the convenience constructor still works.
func TestNewWithRNG(t *testing.T) {
	fb, cb := loadAssets(t)
	rng := rand.New(rand.NewSource(7))
	g, err := NewWithRNG(config.Config{}, fb, cb, rng)
	if err != nil {
		t.Fatalf("NewWithRNG() error: %v", err)
	}
	if g.rng != rng {
		t.Error("NewWithRNG should set the provided rng")
	}
}

func TestNew_InvalidConfig(t *testing.T) {
	fb, cb := loadAssets(t)
	_, err := New(config.Config{Width: -10}, fb, cb)
	if err == nil {
		t.Fatal("expected validation error for negative Width")
	}
}
