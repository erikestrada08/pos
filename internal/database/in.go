package database

import "strings"

const (
	placeholder          = "?"
	placeholderSeparator = ", "
)

const (
	valueGroupOpening = "("
	valueGroupClosing = ")"
)

func Placeholders(count int) string {
	return strings.TrimSuffix(strings.Repeat(placeholder+placeholderSeparator, count), placeholderSeparator)
}

func Arguments[Value any](values []Value) []any {
	arguments := make([]any, 0, len(values))
	for _, value := range values {
		arguments = append(arguments, value)
	}
	return arguments
}

func ValueGroups(rowCount int, columnCount int) string {
	valueGroup := valueGroupOpening + Placeholders(columnCount) + valueGroupClosing
	return strings.TrimSuffix(strings.Repeat(valueGroup+placeholderSeparator, rowCount), placeholderSeparator)
}
