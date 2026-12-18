package calendar

import (
	"regexp"
	"strings"
)

var emailPattern = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

// NormalizeGuestName обрезает пробелы по краям имени гостя.
func NormalizeGuestName(value string) string {
	return strings.TrimSpace(value)
}

// NormalizeEmail обрезает пробелы и приводит email к нижнему регистру.
func NormalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// IsValidEmail проверяет нормализованный email: формат и длину до 254 символов.
func IsValidEmail(email string) bool {
	return len(email) <= 254 && emailPattern.MatchString(email)
}

// NormalizeGuestComment обрезает пробелы по краям комментария гостя.
func NormalizeGuestComment(value string) string {
	return strings.TrimSpace(value)
}
