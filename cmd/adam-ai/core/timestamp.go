package core

import (
	"errors"
	"regexp"
	"time"
)

const hour = `([01][0-9]|2[0-3])`
const minute = `[0-5][0-9]`

// Adam accepts a decimal comma as well as a point in a form. Beyond nine
// fractional digits only zero padding is representable without rounding.
var timestampSyntax = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T` + hour + `:` + minute + `:` + minute +
	`([.,][0-9]{1,9}0*)?(Z|[+-]` + hour + `:` + minute + `)$`)

// ParseTimestamp checks the complete spelling before interpreting calendar
// fields. Return only UTC, independently of the host's timezone.
func ParseTimestamp(value string) (time.Time, error) {
	if timestampSyntax.MatchString(value) {
		if t, err := time.ParseInLocation(time.RFC3339Nano, value, time.UTC); err == nil && t.UTC().Year() >= 0 && t.UTC().Year() <= 9999 {
			return t.UTC(), nil
		}
	}
	return time.Time{}, errors.New("expected a real date, time and explicit zone, such as 2030-01-01T09:00:00Z (nanosecond precision)")
}
