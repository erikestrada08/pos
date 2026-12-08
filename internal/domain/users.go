package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const initialsWordCount = 2

type UserID int64

func InitialsOf(fullName string) string {
	words := strings.Fields(fullName)
	initials := strings.Builder{}
	for _, word := range words[:min(len(words), initialsWordCount)] {
		firstLetter, _ := utf8.DecodeRuneInString(word)
		initials.WriteRune(unicode.ToUpper(firstLetter))
	}
	return initials.String()
}
