// Package calendars is the registry of exposed endpoints. Each entry maps
// a name (the first path segment clients request) to a source ICS URL and
// the transform pipeline to apply to it. This is the place to add new
// calendars and wire up their rules — all in code, no config file.
package calendars

import (
	"net/url"
	"time"

	"calendar_proxy/internal/rules"
	"calendar_proxy/internal/transform"
)

type Calendar struct {
	Name string
	// BuildSourceURL returns the upstream ICS URL to fetch, given the
	// access token the client supplied on the incoming proxy request
	// (the "token" query parameter). The token is never stored in code.
	BuildSourceURL func(token string) string
	Rules          transform.Pipeline
}

func ekvvSourceURL(token string) string {
	v := url.Values{"token": {token}}
	return "https://ekvv.uni-bielefeld.de/ws/calendar?" + v.Encode()
}

// ekvvRules is the transform pipeline shared by the eKVV-backed
// calendars. Returns a fresh Pipeline each call so each calendar below
// can extend its own copy independently.
func ekvvRules() transform.Pipeline {
	return transform.Pipeline{
		rules.ShiftWeeklyLectureTimes{},
		rules.SetStartMinute{
			Summary:  "SIMD High Performance Computing C (V)",
			Minute:   30,
			Duration: 90 * time.Minute,
		},
		rules.RemoveAppointmentsInRange{
			Start: time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2027, time.January, 10, 0, 0, 0, 0, time.UTC),
		},
	}
}

var All = []Calendar{
	{
		Name:           "uni",
		BuildSourceURL: ekvvSourceURL,
		Rules:          ekvvRules(),
	},
	{
		Name:           "uni-beckhoff",
		BuildSourceURL: ekvvSourceURL,
		// Same source and base rules as "uni", plus its own additional
		// transformations for showing up in the work calendar.
		Rules: append(ekvvRules(), rules.MarkPrivateOutOfOffice{}),
	},
}

// ByName returns a lookup map keyed by Calendar.Name.
func ByName() map[string]Calendar {
	m := make(map[string]Calendar, len(All))
	for _, c := range All {
		m[c.Name] = c
	}
	return m
}
