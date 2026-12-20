package source

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Fetcher retrieves raw ICS bytes from a source URL, with a short-lived
// in-memory cache so a burst of client requests for the same calendar
// doesn't hammer the upstream source.
type Fetcher struct {
	client *http.Client
	ttl    time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	body    []byte
	expires time.Time
}

func NewFetcher(ttl time.Duration) *Fetcher {
	return &Fetcher{
		client: &http.Client{Timeout: 15 * time.Second},
		ttl:    ttl,
		cache:  make(map[string]cacheEntry),
	}
}

func (f *Fetcher) Fetch(ctx context.Context, url string) ([]byte, error) {
	if body, ok := f.fromCache(url); ok {
		return body, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: unexpected status %s", url, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	f.toCache(url, body)
	return body, nil
}

func (f *Fetcher) fromCache(url string) ([]byte, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	entry, ok := f.cache[url]
	if !ok || time.Now().After(entry.expires) {
		return nil, false
	}
	return entry.body, true
}

func (f *Fetcher) toCache(url string, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.cache[url] = cacheEntry{
		body:    body,
		expires: time.Now().Add(f.ttl),
	}
}
