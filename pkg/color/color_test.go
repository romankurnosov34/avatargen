package color

import (
	"image/color"
	"testing"
)

func TestHexToRGBA(t *testing.T) {
	tests := []struct {
		name    string
		hex     string
		want    color.RGBA
		wantErr bool
	}{
		{
			name: "red with hash",
			hex:  "#E74C3C",
			want: color.RGBA{R: 231, G: 76, B: 60, A: 255},
		},
		{
			name: "blue without hash",
			hex:  "3498DB",
			want: color.RGBA{R: 52, G: 152, B: 219, A: 255},
		},
		{
			name: "black",
			hex:  "#000000",
			want: color.RGBA{R: 0, G: 0, B: 0, A: 255},
		},
		{
			name: "white",
			hex:  "#FFFFFF",
			want: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		},
		{
			name:    "empty",
			hex:     "",
			wantErr: true,
		},
		{
			name:    "too short",
			hex:     "#FFF",
			wantErr: true,
		},
		{
			name:    "invalid chars",
			hex:     "#GGGGGG",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := HexToRGBA(tt.hex)
			if (err != nil) != tt.wantErr {
				t.Fatalf("HexToRGBA(%q) error = %v, wantErr %v", tt.hex, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("HexToRGBA(%q) = %v, want %v", tt.hex, got, tt.want)
			}
		})
	}
}

func TestContrastColor(t *testing.T) {
	tests := []struct {
		name      string
		bg        color.RGBA
		wantWhite bool // true = expect white, false = expect black
	}{
		{
			name:      "dark background → white text",
			bg:        color.RGBA{R: 34, G: 73, B: 94, A: 255},
			wantWhite: true,
		},
		{
			name:      "red → white text",
			bg:        color.RGBA{R: 231, G: 76, B: 60, A: 255},
			wantWhite: true,
		},
		{
			name:      "light yellow → black text",
			bg:        color.RGBA{R: 255, G: 255, B: 200, A: 255},
			wantWhite: false,
		},
		{
			name:      "pure black → white text",
			bg:        color.RGBA{R: 0, G: 0, B: 0, A: 255},
			wantWhite: true,
		},
		{
			name:      "pure white → black text",
			bg:        color.RGBA{R: 255, G: 255, B: 255, A: 255},
			wantWhite: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ContrastColor(tt.bg)
			isWhite := got.R == 255 && got.G == 255 && got.B == 255
			if isWhite != tt.wantWhite {
				t.Errorf("ContrastColor(%v): got white=%v, want white=%v", tt.bg, isWhite, tt.wantWhite)
			}
		})
	}
}

func TestParseJSON(t *testing.T) {
	valid := []byte(`[{"name":"Red","hex":"#FF0000","r":"255","g":"0","b":"0"}]`)
	colors, err := ParseJSON(valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(colors) != 1 {
		t.Fatalf("expected 1 color, got %d", len(colors))
	}
	if colors[0].Hex != "#FF0000" {
		t.Errorf("expected hex #FF0000, got %q", colors[0].Hex)
	}

	// Empty array
	_, err = ParseJSON([]byte(`[]`))
	if err == nil {
		t.Error("expected error for empty array")
	}

	// Invalid JSON
	_, err = ParseJSON([]byte(`not json`))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestColorToRGBA(t *testing.T) {
	c := Color{Hex: "#2ECC71"}
	rgba, err := c.ToRGBA()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rgba.R != 46 || rgba.G != 204 || rgba.B != 113 {
		t.Errorf("unexpected rgba: %v", rgba)
	}
}
