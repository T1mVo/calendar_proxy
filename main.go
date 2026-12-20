package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"calendar_proxy/internal/calendars"
	"calendar_proxy/internal/httpapi"
	"calendar_proxy/internal/source"
)

func main() {
	listenAddr := flag.String("listen", ":8080", "address to listen on")
	cacheTTL := flag.Duration("cache-ttl", 5*time.Minute, "how long to cache fetched source calendars")
	flag.Parse()

	fetcher := source.NewFetcher(*cacheTTL)
	handler := httpapi.NewHandler(calendars.ByName(), fetcher)

	log.Printf("calendar proxy listening on %s", *listenAddr)
	if err := http.ListenAndServe(*listenAddr, handler); err != nil {
		log.Fatal(err)
	}
}
