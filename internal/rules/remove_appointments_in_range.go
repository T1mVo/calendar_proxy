package rules

import (
	"fmt"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// RemoveAppointmentsInRange removes every appointment whose date falls
// within [Start, End] (inclusive, compared by calendar date only — time
// of day is ignored). For a weekly-recurring event, matching occurrences
// are excluded via EXDATE while the rest of the series is kept; for a
// non-recurring event (an exam or other one-off appointment), the whole
// VEVENT is dropped if its date is in range.
//
// Series bounded by RRULE COUNT (rather than UNTIL) aren't tracked
// precisely here — occurrences are projected forward from DTSTART up to
// End regardless of COUNT. No calendar in this project currently uses
// COUNT, so this doesn't matter in practice; an EXDATE added past a
// series' real last occurrence is simply ignored by calendar clients.
type RemoveAppointmentsInRange struct {
	Start time.Time
	End   time.Time
}

func (r RemoveAppointmentsInRange) Apply(cal *ics.Calendar) error {
	var toRemove []string

	for _, event := range cal.Events() {
		weekly, err := isWeeklyRecurring(event)
		if err != nil {
			return fmt.Errorf("event %s: %w", event.Id(), err)
		}

		if weekly {
			if err := r.excludeOccurrences(event); err != nil {
				return fmt.Errorf("event %s: %w", event.Id(), err)
			}
			continue
		}

		startProp := event.GetProperty(ics.ComponentPropertyDtStart)
		if startProp == nil {
			continue
		}
		start, _, err := parseTimestamp(startProp.Value)
		if err != nil {
			return fmt.Errorf("event %s: DTSTART: %w", event.Id(), err)
		}
		if r.inRange(start) {
			toRemove = append(toRemove, event.Id())
		}
	}

	for _, id := range toRemove {
		cal.RemoveEvent(id)
	}
	return nil
}

func (r RemoveAppointmentsInRange) inRange(d time.Time) bool {
	day := dateOnly(d)
	return !day.Before(dateOnly(r.Start)) && !day.After(dateOnly(r.End))
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (r RemoveAppointmentsInRange) excludeOccurrences(event *ics.VEvent) error {
	startProp := event.GetProperty(ics.ComponentPropertyDtStart)
	if startProp == nil {
		return fmt.Errorf("missing DTSTART")
	}
	start, isUTC, err := parseTimestamp(startProp.Value)
	if err != nil {
		return fmt.Errorf("DTSTART: %w", err)
	}

	rrules, err := event.GetRRules()
	if err != nil {
		return fmt.Errorf("reading RRULE: %w", err)
	}

	existing, err := existingExdates(event)
	if err != nil {
		return fmt.Errorf("reading EXDATE: %w", err)
	}

	var tzidParams []ics.PropertyParameter
	if tzid := startProp.ICalParameters["TZID"]; len(tzid) == 1 {
		tzidParams = append(tzidParams, ics.WithTZID(tzid[0]))
	}

	for _, rr := range rrules {
		if rr.Freq != ics.FrequencyWeekly {
			continue
		}
		interval := rr.Interval
		if interval <= 0 {
			interval = 1
		}
		step := 7 * 24 * time.Hour * time.Duration(interval)

		for occurrence := start; !occurrence.After(r.End); occurrence = occurrence.Add(step) {
			if !rr.Until.IsZero() && occurrence.After(rr.Until) {
				break
			}
			if r.inRange(occurrence) && !existing[occurrence] {
				event.AddExdate(formatTimestamp(occurrence, isUTC), tzidParams...)
				existing[occurrence] = true
			}
		}
	}

	return nil
}

func existingExdates(event *ics.VEvent) (map[time.Time]bool, error) {
	set := map[time.Time]bool{}
	for _, exdate := range event.GetProperties(ics.ComponentPropertyExdate) {
		for part := range strings.SplitSeq(exdate.Value, ",") {
			t, _, err := parseTimestamp(part)
			if err != nil {
				return nil, fmt.Errorf("parsing EXDATE %q: %w", exdate.Value, err)
			}
			set[t] = true
		}
	}
	return set, nil
}
