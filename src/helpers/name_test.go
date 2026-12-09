// Package helpers provides utility functions for string manipulation.
package helpers

import "testing"

// TestIsValidName tests the public function IsValidName
func TestIsValidName(t *testing.T) {
	tests := []struct {
		want  bool
		name  string
		input string
	}{
		{true, "Name in English", "John Smith"},
		{true, "Name in German", "Jürgen Müller"},
		{true, "Name in Spanish", "Muñoz"},
		{true, "Name in Chinese", "王伟"},
		{true, "Name in Japanese", "山田太郎"},
		{true, "Name in Japanese Hiragana", "さくら"},
		{true, "Name in Japanese Katakana", "サクラ"},
		{true, "Name in Irish", "O'Connor"},
		{true, "Name in Curly apostrophe", "O’Connor"},
		{false, "Name in Leading apostrophe", "'Connor"},
		{false, "Name in Trailing apostrophe", "Connor' Dot"},
		{false, "Name in Double apostrophe", "O''Connor"},
		{false, "Empty name", "  "},
		{false, "Name in Numbers", "John123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidName(tt.input)

			if got == tt.want {
				return
			}

			t.Errorf(
				"IsValidName(%q) = %v; want %v",
				tt.input, got, tt.want,
			)
		})
	}
}

// TestSanitizeName tests the public function SanitizeName
func TestSanitizeName(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"Remove spaces in the beginin", "  John Smith"},
		{"Remove spaces in the end", "John Smith  "},
		{"Remove spaces in the middle", "John   Smith"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if SanitizeName(tt.input) == "John Smith" {
				return
			}

			t.Errorf(
				"SanitizeName(%q) want [John Smith]",
				tt.input,
			)
		})
	}
}
