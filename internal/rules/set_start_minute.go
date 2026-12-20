package rules

import (
	"fmt"
	"time"

	ics "github.com/arran4/golang-ical"
)

// SetStartMinute overrides the start-of-hour minute for every event whose
// SUMMARY exactly matches Summary, keeping the event's existing hour and
// setting DTEND to the new start plus Duration. Used for lectures that
// don't follow the shared academic-quarter convention applied elsewhere.
type SetStartMinute struct {
	Summary  string
	Minute   int
	Duration time.Duration
}

func (r SetStartMinute) Apply(cal *ics.Calendar) error {
	for _, event := range cal.Events() {
		summary := event.GetProperty(ics.ComponentPropertySummary)
		if summary == nil || summary.Value != r.Summary {
			continue
		}
		if err := r.applyToEvent(event); err != nil {
			return fmt.Errorf("event %s: %w", event.Id(), err)
		}
	}
	return nil
}

func (r SetStartMinute) applyToEvent(event *ics.VEvent) error {
	startProp := event.GetProperty(ics.ComponentPropertyDtStart)
	if startProp == nil {
		return fmt.Errorf("missing DTSTART")
	}

	oldStart, isUTC, err := parseTimestamp(startProp.Value)
	if err != nil {
		return fmt.Errorf("DTSTART: %w", err)
	}
	newStart := time.Date(oldStart.Year(), oldStart.Month(), oldStart.Day(), oldStart.Hour(), r.Minute, oldStart.Second(), 0, oldStart.Location())
	delta := newStart.Sub(oldStart)
	startProp.Value = formatTimestamp(newStart, isUTC)

	endProp := event.GetProperty(ics.ComponentPropertyDtEnd)
	if endProp == nil {
		return fmt.Errorf("missing DTEND")
	}
	endProp.Value = formatTimestamp(newStart.Add(r.Duration), isUTC)

	for _, exdate := range event.GetProperties(ics.ComponentPropertyExdate) {
		shifted, err := shiftTimestampList(exdate.Value, delta)
		if err != nil {
			return fmt.Errorf("EXDATE %q: %w", exdate.Value, err)
		}
		exdate.Value = shifted
	}

	return nil
}
