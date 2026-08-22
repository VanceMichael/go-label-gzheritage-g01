package validate

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

func Required(v string) bool { return strings.TrimSpace(v) != "" }
func Email(v string) bool    { _, err := mail.ParseAddress(strings.TrimSpace(v)); return err == nil }
func Text(v string, max int) bool {
	return utf8.ValidString(v) && len([]rune(strings.TrimSpace(v))) > 0 && len([]rune(v)) <= max
}
func DateRange(start, end time.Time) bool { return !start.IsZero() && !end.After(start) }
func OneOf(v string, values ...string) bool {
	for _, x := range values {
		if v == x {
			return true
		}
	}
	return false
}
