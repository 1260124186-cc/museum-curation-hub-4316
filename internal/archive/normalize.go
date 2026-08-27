package archive

import (
	"strings"
	"unicode"
)

func Compact(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func CanonicalAccession(value string) string {
	return strings.ToUpper(Compact(value))
}

func CleanNarrative(value string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, value))
}

func KeyForTitle(value string) string { return strings.ToLower(Compact(value)) }

func ShortText(value string, limit int) string {
	value = Compact(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit-1] + "…"
}
