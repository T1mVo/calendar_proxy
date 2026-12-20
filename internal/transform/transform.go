// Package transform defines the rule pipeline that mutates a parsed ICS
// calendar before it's returned to the client. Concrete rules implement
// Rule and are wired into a calendar's Pipeline directly in code (see
// internal/calendars).
package transform

import (
	ics "github.com/arran4/golang-ical"
)

// Rule mutates a parsed calendar in place.
type Rule interface {
	Apply(cal *ics.Calendar) error
}

// Pipeline applies a sequence of rules in order.
type Pipeline []Rule

func (p Pipeline) Apply(cal *ics.Calendar) error {
	for _, r := range p {
		if err := r.Apply(cal); err != nil {
			return err
		}
	}
	return nil
}
