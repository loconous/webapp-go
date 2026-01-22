package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/events", showEvents)
	mux.HandleFunc("/events/create", createEvent)
	mux.HandleFunc("/api/events", loadMoreEvents) // HTMX infinite scroll endpoint
	mux.HandleFunc("/events/", eventActions)       // Audit modal and details endpoint

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	log.Printf("Starting server on: 8989")
	if err := http.ListenAndServe(":8989", mux); err != nil {
		log.Fatalf("Server error: %v\n", err)
	}
}
