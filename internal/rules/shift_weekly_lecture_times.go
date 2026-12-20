package rules

import (
	"fmt"
	"time"

	ics "github.com/arran4/golang-ical"
)

// ShiftWeeklyLectureTimes moves every weekly-recurring event (lectures and
// exercises alike) from its on-the-hour, 2h slot to the "academic quarter"
// convention: starting 15 minutes past the hour and lasting 1:30h instead
// of 2h. Events without a WEEKLY RRULE — exams and other one-off
// appointments — are left untouched.
type ShiftWeeklyLectureTimes struct{}

func (ShiftWeeklyLectureTimes) Apply(cal *ics.Calendar) error {
	for _, event := range cal.Events() {
		weekly, err := isWeeklyRecurring(event)
		if err != nil {
			return fmt.Errorf("event %s: %w", event.Id(), err)
		}
		if !weekly {
			continue
		}
		if err := shiftEventTimes(event); err != nil {
			return fmt.Errorf("event %s: %w", event.Id(), err)
		}
	}
	return nil
}

func isWeeklyRecurring(event *ics.VEvent) (bool, error) {
	rrules, err := event.GetRRules()
	if err != nil {
		return false, fmt.Errorf("reading RRULE: %w", err)
	}
	for _, r := range rrules {
		if r.Freq == ics.FrequencyWeekly {
			return true, nil
		}
	}
	return false, nil
}

func shiftEventTimes(event *ics.VEvent) error {
	startProp := event.GetProperty(ics.ComponentPropertyDtStart)
	if startProp == nil {
		return fmt.Errorf("missing DTSTART")
	}
	newStart, err := shiftTimestamp(startProp.Value, 15*time.Minute)
	if err != nil {
		return fmt.Errorf("DTSTART %q: %w", startProp.Value, err)
	}
	startProp.Value = newStart

	endProp := event.GetProperty(ics.ComponentPropertyDtEnd)
	if endProp == nil {
		return fmt.Errorf("missing DTEND")
	}
	newEnd, err := shiftTimestamp(newStart, 90*time.Minute)
	if err != nil {
		return fmt.Errorf("DTEND %q: %w", newStart, err)
	}
	endProp.Value = newEnd

	for _, exdate := range event.GetProperties(ics.ComponentPropertyExdate) {
		shifted, err := shiftTimestampList(exdate.Value, 15*time.Minute)
		if err != nil {
			return fmt.Errorf("EXDATE %q: %w", exdate.Value, err)
		}
		exdate.Value = shifted
	}

	return nil
}
