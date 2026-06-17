// Package label handles the text label derived from a user's email.
package label

import "strings"

// Build derives the display label from an email.
// If the email is longer than maxChars, it's truncated with "...".
// Example: Build("user@example.com", 2) → "US..."
func Build(email string, maxChars int) string {
	runes := []rune(email)
	if maxChars > 0 && len(runes) > maxChars {
		return strings.ToUpper(string(runes[:maxChars])) + "..."
	}
	return strings.ToUpper(email)
}

// FirstLetter returns the first character of email, uppercased.
// This is what's drawn on the avatar image.
func FirstLetter(email string) string {
	runes := []rune(email)
	if len(runes) == 0 {
		return "?"
	}
	return strings.ToUpper(string(runes[0]))
}
