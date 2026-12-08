package database

import "testing"

func TestPlaceholdersSeparatesWithCommas(t *testing.T) {
	if placeholders := Placeholders(3); placeholders != "?, ?, ?" {
		t.Fatalf("got %q", placeholders)
	}
	if placeholders := Placeholders(0); placeholders != "" {
		t.Fatalf("got %q for zero values", placeholders)
	}
}

func TestValueGroupsRepeatsOneGroupPerRow(t *testing.T) {
	if valueGroups := ValueGroups(2, 3); valueGroups != "(?, ?, ?), (?, ?, ?)" {
		t.Fatalf("got %q", valueGroups)
	}
}
