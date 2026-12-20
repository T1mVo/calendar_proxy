package rules

import (
	"fmt"
	"strings"
	"time"
)

// icalLocalTimestamp matches the DATE-TIME form used by the source
// calendar for local (TZID-qualified) values: "20060102T150405", with an
// optional trailing "Z" for UTC values handled below.
const icalLocalTimestamp = "20060102T150405"

// parseTimestamp parses a single DATE-TIME value, returning the parsed
// wall-clock time and whether it carried a trailing "Z" (UTC marker) so
// callers can preserve it when formatting the result.
func parseTimestamp(value string) (t time.Time, isUTC bool, err error) {
	raw := value
	if strings.HasSuffix(raw, "Z") {
		isUTC = true
		raw = strings.TrimSuffix(raw, "Z")
	}
	t, err = time.Parse(icalLocalTimestamp, raw)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("parsing timestamp %q: %w", value, err)
	}
	return t, isUTC, nil
}

func formatTimestamp(t time.Time, isUTC bool) string {
	s := t.Format(icalLocalTimestamp)
	if isUTC {
		s += "Z"
	}
	return s
}

// shiftTimestamp adds d to a single DATE-TIME value. It operates on the
// wall-clock value only — correct here since shifts are always small and
// independent of timezone/DST.
func shiftTimestamp(value string, d time.Duration) (string, error) {
	t, isUTC, err := parseTimestamp(value)
	if err != nil {
		return "", err
	}
	return formatTimestamp(t.Add(d), isUTC), nil
}

// shiftTimestampList shifts every comma-separated timestamp in an
// EXDATE/RDATE-style value by d.
func shiftTimestampList(value string, d time.Duration) (string, error) {
	parts := strings.Split(value, ",")
	for i, p := range parts {
		shifted, err := shiftTimestamp(p, d)
		if err != nil {
			return "", err
		}
		parts[i] = shifted
	}
	return strings.Join(parts, ","), nil
}
