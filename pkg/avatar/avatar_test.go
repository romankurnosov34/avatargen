package avatar_test

import (
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/romankurnosov34/avatargen/pkg/avatar"
	"github.com/romankurnosov34/avatargen/pkg/config"
)

func TestNewDefault_Success(t *testing.T) {
	gen, err := avatar.NewDefault()
	if err != nil {
		t.Fatalf("NewDefault() error: %v", err)
	}
	if gen == nil {
		t.Fatal("expected non-nil generator")
	}
}

func TestNew_WithConfig(t *testing.T) {
	dir := t.TempDir()
	gen, err := avatar.New(config.Config{
		OutputDir: dir,
		FileName:  "test",
		RNG:       rand.New(rand.NewSource(1)),
	})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	result, err := gen.Generate("hello@example.com")
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if result.FilePath == "" {
		t.Error("FilePath should not be empty")
	}
	if !strings.HasSuffix(result.FilePath, ".png") {
		t.Errorf("FilePath %q should end with .png", result.FilePath)
	}
	if result.ColorHex == "" {
		t.Error("ColorHex should not be empty")
	}
	if _, err := os.Stat(result.FilePath); os.IsNotExist(err) {
		t.Errorf("file not found: %q", result.FilePath)
	}
}

func TestNewDefault_GenerateMultiple(t *testing.T) {
	dir := t.TempDir()
	gen, err := avatar.New(config.Config{OutputDir: dir})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	emails := []string{"user1@test.com", "user2@test.com", "user3@test.com"}
	for i, email := range emails {
		gen2, err := avatar.New(config.Config{
			OutputDir: dir,
			FileName:  strings.Split(email, "@")[0],
		})
		if err != nil {
			t.Fatalf("New() error on email %d: %v", i, err)
		}
		result, err := gen2.Generate(email)
		if err != nil {
			t.Fatalf("Generate(%q) error: %v", email, err)
		}
		if result.ColorHex == "" {
			t.Errorf("Generate(%q): empty ColorHex", email)
		}
	}
	_ = gen
}

func TestNew_InvalidColorsPath(t *testing.T) {
	_, err := avatar.New(config.Config{
		ColorsPath: "/nonexistent/colors.json",
	})
	if err == nil {
		t.Fatal("expected error for invalid ColorsPath")
	}
}

func TestNew_InvalidFontPath(t *testing.T) {
	_, err := avatar.New(config.Config{
		FontPath: "/nonexistent/font.ttf",
	})
	if err == nil {
		t.Fatal("expected error for invalid FontPath")
	}
}
