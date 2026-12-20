package httpapi

import (
	"bytes"
	"log"
	"net/http"
	"strings"

	ics "github.com/arran4/golang-ical"

	"calendar_proxy/internal/calendars"
	"calendar_proxy/internal/source"
)

// NewHandler builds the proxy's HTTP handler. Requests are routed purely
// by their first path segment (e.g. GET /uni?token=... -> the "uni"
// calendar entry in the registry), independent of everything after the
// first segment. The source access token travels with the client's
// request as a "token" query parameter and is forwarded to the upstream
// source — it is never stored in code.
func NewHandler(registry map[string]calendars.Calendar, fetcher *source.Fetcher) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serveCalendar(w, r, registry, fetcher)
	})
	return mux
}

func serveCalendar(w http.ResponseWriter, r *http.Request, registry map[string]calendars.Calendar, fetcher *source.Fetcher) {
	name := firstPathSegment(r.URL.Path)
	if name == "" {
		http.NotFound(w, r)
		return
	}

	cal, ok := registry[name]
	if !ok {
		http.Error(w, "unknown calendar: "+name, http.StatusNotFound)
		return
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "missing token query parameter", http.StatusBadRequest)
		return
	}

	raw, err := fetcher.Fetch(r.Context(), cal.BuildSourceURL(token))
	if err != nil {
		log.Printf("fetching source for %q: %v", name, err)
		http.Error(w, "failed to fetch source calendar", http.StatusBadGateway)
		return
	}

	parsed, err := ics.ParseCalendar(bytes.NewReader(raw))
	if err != nil {
		log.Printf("parsing source for %q: %v", name, err)
		http.Error(w, "failed to parse source calendar", http.StatusBadGateway)
		return
	}

	if err := cal.Rules.Apply(parsed); err != nil {
		log.Printf("applying transforms for %q: %v", name, err)
		http.Error(w, "failed to transform calendar", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := parsed.SerializeTo(w); err != nil {
		log.Printf("writing response for %q: %v", name, err)
	}
}

// firstPathSegment returns the first non-empty path segment, with any
// trailing ".ics" stripped (so both /name and /name.ics work).
func firstPathSegment(p string) string {
	p = strings.Trim(p, "/")
	if p == "" {
		return ""
	}
	seg := strings.SplitN(p, "/", 2)[0]
	return strings.TrimSuffix(seg, ".ics")
}
