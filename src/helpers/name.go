// Package helpers provides utility functions for string manipulation.
package helpers

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// IsValidName validates a name.
func IsValidName(name string) bool {
	prevApostrophe := false
	prevSpace := true

	for _, r := range name {
		isApostrophe := r == '\'' || r == '’' || r == 'ʼ'

		if isApostrophe {
			if prevSpace || prevApostrophe {
				return false
			}

			prevApostrophe = true
			continue
		}

		if unicode.IsSpace(r) {
			if prevApostrophe {
				return false
			}

			prevSpace = true
			continue
		}

		prevApostrophe = false
		prevSpace = false

		if unicode.IsLetter(r) ||
			unicode.IsMark(r) ||
			unicode.Is(unicode.Pd, r) {
			continue
		}

		return false
	}

	return prevApostrophe == false && len(strings.TrimSpace(name)) != 0
}

// SanitizeName sanitizes a name,
// by normalizing the use of unicode, removing extra spaces and replacing tabs.
func SanitizeName(name string) string {
	name = norm.NFC.String(name)
	newName := make([]rune, 0, len(name))
	allowSpace := false
	for _, r := range name {
		if unicode.IsSpace(r) {
			if !allowSpace {
				continue
			}

			newName = append(newName, ' ')
			allowSpace = false
			continue
		}

		if unicode.IsLetter(r) ||
			unicode.IsMark(r) ||
			unicode.Is(unicode.Pd, r) ||
			r == '\'' ||
			r == '’' ||
			r == 'ʼ' {
			newName = append(newName, r)
			allowSpace = true
		}
	}

	length := len(newName)
	if length != 0 && newName[length-1] == ' ' {
		newName = newName[:length-1]
	}

	return string(newName)
}
