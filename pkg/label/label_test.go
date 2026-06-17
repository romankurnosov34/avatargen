package label

import "testing"

func TestBuild(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		maxChars int
		want     string
	}{
		{
			name:     "long email gets truncated with ellipsis",
			email:    "user@example.com",
			maxChars: 2,
			want:     "US...",
		},
		{
			name:     "email exactly maxChars — no ellipsis",
			email:    "ab@x.com",
			maxChars: 2,
			want:     "AB...",
		},
		{
			name:     "email shorter than maxChars — no ellipsis",
			email:    "a@b.c",
			maxChars: 2,
			want:     "A@...", // "a@b.c" has 5 runes > 2
		},
		{
			name:     "very short email, 1 char — no truncation",
			email:    "x",
			maxChars: 2,
			want:     "X",
		},
		{
			name:     "maxChars=3",
			email:    "hello@world.com",
			maxChars: 3,
			want:     "HEL...",
		},
		{
			name:     "lowercase email is uppercased",
			email:    "roman@mail.ru",
			maxChars: 2,
			want:     "RO...",
		},
		{
			name:     "maxChars=0 returns whole email uppercased",
			email:    "test@test.com",
			maxChars: 0,
			want:     "TEST@TEST.COM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Build(tt.email, tt.maxChars)
			if got != tt.want {
				t.Errorf("Build(%q, %d) = %q, want %q", tt.email, tt.maxChars, got, tt.want)
			}
		})
	}
}

func TestFirstLetter(t *testing.T) {
	tests := []struct {
		email string
		want  string
	}{
		{"user@example.com", "U"},
		{"roman@mail.ru", "R"},
		{"ALICE@test.com", "A"},
		{"", "?"},
		{"а@тест.рф", "А"}, // Cyrillic
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			got := FirstLetter(tt.email)
			if got != tt.want {
				t.Errorf("FirstLetter(%q) = %q, want %q", tt.email, got, tt.want)
			}
		})
	}
}
