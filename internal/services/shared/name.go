package shared

import (
	"strings"
	"unicode/utf8"
)

func ValidName(value string) bool {
	n := utf8.RuneCountInString(value)
	return n > 0 && n <= 80 && !strings.ContainsRune(value, 0)
}
