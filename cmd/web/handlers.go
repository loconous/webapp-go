package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Event represents an event with an expiration date
type Event struct {
	ID         int
	Title      string
	Content    string
	Created    time.Time
	Expiration time.Time
	Audited    bool
}

// Static event data - 35 events for pagination testing
var events = []Event{
	{ID: 1, Title: "Tech Conference 2026", Content: "Annual technology conference featuring the latest innovations", Created: time.Now().AddDate(0, -1, 0), Expiration: time.Now().AddDate(1, -1, 0), Audited: true},
	{ID: 2, Title: "Summer Music Festival", Content: "Three-day outdoor music festival with top artists", Created: time.Now().AddDate(0, -2, 0), Expiration: time.Now().AddDate(1, -2, 0), Audited: false},
	{ID: 3, Title: "Art Exhibition Opening", Content: "Contemporary art exhibition featuring local artists", Created: time.Now().AddDate(0, -3, 0), Expiration: time.Now().AddDate(1, -3, 0), Audited: true},
	{ID: 4, Title: "Startup Pitch Night", Content: "Emerging startups present their ideas to investors", Created: time.Now().AddDate(0, -4, 0), Expiration: time.Now().AddDate(1, -4, 0), Audited: true},
	{ID: 5, Title: "Marathon Weekend", Content: "City-wide marathon event with multiple race categories", Created: time.Now().AddDate(0, -5, 0), Expiration: time.Now().AddDate(1, -5, 0), Audited: false},
	{ID: 6, Title: "Food & Wine Fair", Content: "Culinary showcase featuring regional cuisine and wines", Created: time.Now().AddDate(0, -6, 0), Expiration: time.Now().AddDate(1, -6, 0), Audited: true},
	{ID: 7, Title: "Book Fair 2026", Content: "Annual book fair with author signings and readings", Created: time.Now().AddDate(0, -7, 0), Expiration: time.Now().AddDate(1, -7, 0), Audited: false},
	{ID: 8, Title: "Blockchain Summit", Content: "Industry leaders discuss blockchain and cryptocurrency", Created: time.Now().AddDate(0, -8, 0), Expiration: time.Now().AddDate(1, -8, 0), Audited: true},
	{ID: 9, Title: "Fashion Week", Content: "International designers showcase their latest collections", Created: time.Now().AddDate(0, -9, 0), Expiration: time.Now().AddDate(1, -9, 0), Audited: true},
	{ID: 10, Title: "Gaming Convention", Content: "Video game expo with demos and tournaments", Created: time.Now().AddDate(0, -10, 0), Expiration: time.Now().AddDate(1, -10, 0), Audited: false},
	{ID: 11, Title: "Science Fair", Content: "Student science projects and demonstrations", Created: time.Now().AddDate(0, -11, 0), Expiration: time.Now().AddDate(1, -11, 0), Audited: true},
	{ID: 12, Title: "Jazz Night", Content: "Evening of smooth jazz with renowned musicians", Created: time.Now().AddDate(0, -12, 0), Expiration: time.Now().AddDate(1, -12, 0), Audited: false},
	{ID: 13, Title: "Yoga Retreat", Content: "Weekend wellness retreat in the mountains", Created: time.Now().AddDate(0, -13, 0), Expiration: time.Now().AddDate(1, -13, 0), Audited: true},
	{ID: 14, Title: "Film Festival", Content: "Independent film screenings and Q&A sessions", Created: time.Now().AddDate(0, -14, 0), Expiration: time.Now().AddDate(1, -14, 0), Audited: false},
	{ID: 15, Title: "Charity Gala", Content: "Fundraising gala for local community programs", Created: time.Now().AddDate(0, -15, 0), Expiration: time.Now().AddDate(1, -15, 0), Audited: true},
	{ID: 16, Title: "Photography Workshop", Content: "Hands-on workshop covering portrait and landscape techniques", Created: time.Now().AddDate(0, -16, 0), Expiration: time.Now().AddDate(1, -16, 0), Audited: true},
	{ID: 17, Title: "Robotics Competition", Content: "High school robotics teams compete in design challenges", Created: time.Now().AddDate(0, -17, 0), Expiration: time.Now().AddDate(1, -17, 0), Audited: false},
	{ID: 18, Title: "Comedy Open Mic", Content: "Amateur and professional comedians perform stand-up", Created: time.Now().AddDate(0, -18, 0), Expiration: time.Now().AddDate(1, -18, 0), Audited: true},
	{ID: 19, Title: "Farmers Market", Content: "Local vendors selling fresh produce and artisan goods", Created: time.Now().AddDate(0, -19, 0), Expiration: time.Now().AddDate(1, -19, 0), Audited: false},
	{ID: 20, Title: "AI Ethics Symposium", Content: "Discussion on artificial intelligence and ethical considerations", Created: time.Now().AddDate(0, -20, 0), Expiration: time.Now().AddDate(1, -20, 0), Audited: true},
	{ID: 21, Title: "Rock Climbing Meetup", Content: "Group climbing session for all skill levels", Created: time.Now().AddDate(0, -21, 0), Expiration: time.Now().AddDate(1, -21, 0), Audited: true},
	{ID: 22, Title: "Poetry Slam", Content: "Competitive spoken word poetry performances", Created: time.Now().AddDate(0, -22, 0), Expiration: time.Now().AddDate(1, -22, 0), Audited: false},
	{ID: 23, Title: "Craft Beer Festival", Content: "Local breweries showcase their signature beers", Created: time.Now().AddDate(0, -23, 0), Expiration: time.Now().AddDate(1, -23, 0), Audited: true},
	{ID: 24, Title: "Vintage Car Show", Content: "Classic automobiles from different eras on display", Created: time.Now().AddDate(0, -24, 0), Expiration: time.Now().AddDate(1, -24, 0), Audited: false},
	{ID: 25, Title: "Meditation Workshop", Content: "Learn mindfulness and meditation techniques", Created: time.Now().AddDate(0, -25, 0), Expiration: time.Now().AddDate(1, -25, 0), Audited: true},
	{ID: 26, Title: "Coding Bootcamp", Content: "Intensive week-long programming course for beginners", Created: time.Now().AddDate(0, -26, 0), Expiration: time.Now().AddDate(1, -26, 0), Audited: true},
	{ID: 27, Title: "Dance Competition", Content: "Professional and amateur dancers compete in various styles", Created: time.Now().AddDate(0, -27, 0), Expiration: time.Now().AddDate(1, -27, 0), Audited: false},
	{ID: 28, Title: "Astronomy Night", Content: "Stargazing event with telescopes and expert guides", Created: time.Now().AddDate(0, -28, 0), Expiration: time.Now().AddDate(1, -28, 0), Audited: true},
	{ID: 29, Title: "Networking Mixer", Content: "Professional networking event for local entrepreneurs", Created: time.Now().AddDate(0, -29, 0), Expiration: time.Now().AddDate(1, -29, 0), Audited: false},
	{ID: 30, Title: "Pottery Class", Content: "Introduction to ceramics and pottery wheel techniques", Created: time.Now().AddDate(0, -30, 0), Expiration: time.Now().AddDate(1, -30, 0), Audited: true},
	{ID: 31, Title: "Trivia Night", Content: "Team-based trivia competition with prizes", Created: time.Now().AddDate(0, -31, 0), Expiration: time.Now().AddDate(1, -31, 0), Audited: true},
	{ID: 32, Title: "Green Energy Expo", Content: "Renewable energy solutions and sustainable technologies", Created: time.Now().AddDate(0, -32, 0), Expiration: time.Now().AddDate(1, -32, 0), Audited: false},
	{ID: 33, Title: "Street Art Festival", Content: "Live mural painting and urban art installations", Created: time.Now().AddDate(0, -33, 0), Expiration: time.Now().AddDate(1, -33, 0), Audited: true},
	{ID: 34, Title: "Cooking Masterclass", Content: "Professional chef teaches advanced culinary techniques", Created: time.Now().AddDate(0, -34, 0), Expiration: time.Now().AddDate(1, -34, 0), Audited: false},
	{ID: 35, Title: "Virtual Reality Showcase", Content: "Experience the latest in VR gaming and applications", Created: time.Now().AddDate(0, -35, 0), Expiration: time.Now().AddDate(1, -35, 0), Audited: true},
}

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Get filter parameter
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "all"
	}

	// Get page number from query params, default to 1
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	// Filter events based on audit status
	var filteredEvents []Event
	for _, event := range events {
		if filter == "all" ||
			(filter == "audited" && event.Audited) ||
			(filter == "unaudited" && !event.Audited) {
			filteredEvents = append(filteredEvents, event)
		}
	}

	// Pagination settings
	perPage := 10
	start := (page - 1) * perPage
	end := start + perPage

	// Get paginated events
	var pageEvents []Event
	if start < len(filteredEvents) {
		if end > len(filteredEvents) {
			end = len(filteredEvents)
		}
		pageEvents = filteredEvents[start:end]
	}

	// Check if this is an HTMX request
	isHTMX := r.Header.Get("HX-Request") == "true"

	// Prepare template data
	data := struct {
		Events      []Event
		CurrentPage int
		HasMore     bool
		Filter      string
	}{
		Events:      pageEvents,
		CurrentPage: page,
		HasMore:     end < len(filteredEvents),
		Filter:      filter,
	}

	// If HTMX request, return only tbody content
	if isHTMX {
		w.Header().Set("Content-Type", "text/html")
		ts, err := template.New("").Funcs(template.FuncMap{
			"add": func(a, b int) int { return a + b },
		}).ParseFiles("./ui/html/event-rows.partial.html")
		if err != nil {
			log.Println(err.Error())
			http.Error(w, "Internal Server Error", 500)
			return
		}
		err = ts.ExecuteTemplate(w, "event-rows", data)
		if err != nil {
			log.Println(err.Error())
			http.Error(w, "Internal Server Error", 500)
		}
		return
	}

	// Regular full page render
	files := []string{
		"./ui/html/home.page.html",
		"./ui/html/base.layout.html",
		"./ui/html/footer.partial.html",
	}

	ts, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"eq":  func(a, b string) bool { return a == b },
	}).ParseFiles(files...)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Internal Server Error", 500)
		return
	}

	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		log.Println(err.Error())
		log.Printf("Error write home: %v", err)
		return
	}
}

func showEvents(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	_, err = fmt.Fprintf(w, "Display a specific event with ID %d", id)
	if err != nil {
		log.Printf("Error write showEvents: %v", err)
		return
	}
}

func createEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Write([]byte("Create a new event..."))
}

// loadMoreEvents handles HTMX infinite scroll requests
func loadMoreEvents(w http.ResponseWriter, r *http.Request) {
	// Get filter parameter
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "all"
	}

	// Get page number from query params
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	// Filter events based on audit status
	var filteredEvents []Event
	for _, event := range events {
		if filter == "all" ||
			(filter == "audited" && event.Audited) ||
			(filter == "unaudited" && !event.Audited) {
			filteredEvents = append(filteredEvents, event)
		}
	}

	// Pagination settings
	perPage := 10
	start := (page - 1) * perPage
	end := start + perPage

	// Get paginated events
	var pageEvents []Event
	if start < len(filteredEvents) {
		if end > len(filteredEvents) {
			end = len(filteredEvents)
		}
		pageEvents = filteredEvents[start:end]
	}

	// Prepare template data
	data := struct {
		Events      []Event
		CurrentPage int
		HasMore     bool
		Filter      string
	}{
		Events:      pageEvents,
		CurrentPage: page,
		HasMore:     end < len(filteredEvents),
		Filter:      filter,
	}

	// Return HTML fragment for HTMX
	w.Header().Set("Content-Type", "text/html")
	ts, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseFiles("./ui/html/event-rows.partial.html")
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Internal Server Error", 500)
		return
	}
	err = ts.ExecuteTemplate(w, "event-rows", data)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Internal Server Error", 500)
	}
}

// eventActions handles both audit modal and event details modal
func eventActions(w http.ResponseWriter, r *http.Request) {
	// Extract event ID and action from URL path
	var eventID int
	var action string

	path := r.URL.Path
	log.Printf("Received request for path: %s", path)

	// Check suffix first to determine action
	if strings.HasSuffix(path, "/audit") {
		n, _ := fmt.Sscanf(path, "/events/%d/audit", &eventID)
		if n == 1 {
			action = "audit"
			log.Printf("Matched audit action for event ID: %d", eventID)
		}
	} else if strings.HasSuffix(path, "/details") {
		n, _ := fmt.Sscanf(path, "/events/%d/details", &eventID)
		if n == 1 {
			action = "details"
			log.Printf("Matched details action for event ID: %d", eventID)
		}
	}

	if action == "" {
		log.Printf("No action matched for path: %s", path)
		http.NotFound(w, r)
		return
	}

	// Find the event
	var event *Event
	for i := range events {
		if events[i].ID == eventID {
			event = &events[i]
			break
		}
	}

	if event == nil {
		log.Printf("Event not found with ID: %d", eventID)
		http.NotFound(w, r)
		return
	}

	// Prepare template data
	data := struct {
		Event *Event
	}{
		Event: event,
	}

	w.Header().Set("Content-Type", "text/html")

	// Render appropriate template based on action
	var templateFile, templateName string
	if action == "audit" {
		templateFile = "./ui/html/audit-modal.partial.html"
		templateName = "audit-modal"
		log.Printf("Rendering audit modal for event %d", eventID)
	} else {
		templateFile = "./ui/html/event-details.partial.html"
		templateName = "event-details"
		log.Printf("Rendering details modal for event %d", eventID)
	}

	ts, err := template.ParseFiles(templateFile)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Internal Server Error", 500)
		return
	}

	err = ts.ExecuteTemplate(w, templateName, data)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Internal Server Error", 500)
	}
}
