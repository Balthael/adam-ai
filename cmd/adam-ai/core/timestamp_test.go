package core

import (
	"testing"
	"time"
)

// S13: strict timestamp grammar shared by the form and persisted records.
func TestTimestampGrammar(t *testing.T) {
	reject := []string{
		"2030-01-01T09:00:00+00:60", "2030-01-01T09:00:00-00:60", "2030-01-01T09:00:00+23:60",
		"2030-01-01T09:00:00+24:00", "2030-01-01T09:00:00-24:00", "2030-01-01T09:00:00+99:99",
		"2030-01-01T09:00:00+0100", "2030-01-01T09:00:00+01", "2030-01-01T09:00:00 UTC",
		"2030-01-01T09:00:00z", "2030-01-01t09:00:00Z", "2030-01-01 09:00:00Z",
		"2030-01-01T09:00:00Z\n", " 2030-01-01T09:00:00Z", "2030-01-01T09:00:00Z ",
		"2030-1-01T09:00:00Z", "2030-00-10T09:00:00Z", "2030-13-10T09:00:00Z", "2030-01-00T09:00:00Z",
		"2031-02-29T09:00:00Z", "2100-02-29T09:00:00Z", "2030-06-31T09:00:00Z",
		"2030-01-01T24:00:00Z", "2030-01-01T23:60:00Z", "2030-01-01T23:59:60Z",
		"2030-01-01T09:00:00.Z", "2030-01-01T09:00:00,Z", "2030-01-01T09:00:00.1234567891Z",
		"2030-01-01T09:00:00..5Z", "2030-01-01T09:00:00.5.5Z", "2030-01-01T09:00:00.-5Z",
		"２０３０-01-01T09:00:00Z", "2030-01-01T0٩:00:00Z", "+2030-01-01T09:00:00Z", "10000-01-01T09:00:00Z",
		"0000-01-01T00:00:00+00:01", "9999-12-31T23:59:59-00:01", "", "Z",
	}
	for _, v := range reject {
		if got, err := ParseTimestamp(v); err == nil {
			t.Errorf("accepted %q as %s", v, got.Format(time.RFC3339Nano))
		}
	}
	base := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	accept := map[string]time.Time{
		"2030-01-01T09:00:00Z":               base,
		"2030-01-01T09:00:00,5Z":             base.Add(500 * time.Millisecond),
		"2030-01-01T09:00:00.5Z":             base.Add(500 * time.Millisecond),
		"2030-01-01T09:00:00.1234567890000Z": base.Add(123456789),
		"2030-01-01T09:00:00.999999999Z":     base.Add(999999999),
		"2030-01-01T09:00:00+23:59":          base.Add(-(23*time.Hour + 59*time.Minute)),
		"2030-01-01T09:00:00-23:59":          base.Add(23*time.Hour + 59*time.Minute),
		"2032-02-29T09:00:00Z":               time.Date(2032, 2, 29, 9, 0, 0, 0, time.UTC),
		"2000-02-29T09:00:00Z":               time.Date(2000, 2, 29, 9, 0, 0, 0, time.UTC),
		"9999-12-31T23:59:59.999999999Z":     time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC),
		"0000-01-01T00:00:00Z":               time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	for v, want := range accept {
		got, err := ParseTimestamp(v)
		if err != nil || !got.Equal(want) || got.Location() != time.UTC {
			t.Errorf("%q: got %v (%v), want %v UTC", v, got, err, want)
		}
	}
}
