package domain

import "testing"

func TestInitialsOfUsesTheFirstTwoWords(t *testing.T) {
	expectedInitialsByFullName := map[string]string{
		"Juan Pérez Gómez": "JP",
		"  ana   maría ":   "AM",
		"Óscar":            "Ó",
		"":                 "",
	}
	for fullName, expectedInitials := range expectedInitialsByFullName {
		if initials := InitialsOf(fullName); initials != expectedInitials {
			t.Errorf("InitialsOf(%q) = %q, want %q", fullName, initials, expectedInitials)
		}
	}
}
