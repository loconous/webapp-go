package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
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

	// Get page number from query params, default to 1
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	// Pagination settings
	perPage := 10
	start := (page - 1) * perPage
	end := start + perPage

	// Get paginated events
	var pageEvents []Event
	if start < len(events) {
		if end > len(events) {
			end = len(events)
		}
		pageEvents = events[start:end]
	}

	// Prepare template data
	data := struct {
		Events      []Event
		CurrentPage int
		HasMore     bool
	}{
		Events:      pageEvents,
		CurrentPage: page,
		HasMore:     end < len(events),
	}

	files := []string{
		"./ui/html/home.page.html",
		"./ui/html/base.layout.html",
		"./ui/html/footer.partial.html",
	}

	ts, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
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
	// Get page number from query params
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	// Pagination settings
	perPage := 10
	start := (page - 1) * perPage
	end := start + perPage

	// Get paginated events
	var pageEvents []Event
	if start < len(events) {
		if end > len(events) {
			end = len(events)
		}
		pageEvents = events[start:end]
	}

	// Return HTML fragment for HTMX
	w.Header().Set("Content-Type", "text/html")

	for _, event := range pageEvents {
		auditBadge := `<span style="display: inline-block; width: 12px; height: 12px; background: #ef4444; border-radius: 50%;" title="Not Audited"></span>`
		if event.Audited {
			auditBadge = `<span style="display: inline-block; width: 12px; height: 12px; background: #10b981; border-radius: 50%;" title="Audited"></span>`
		}
		fmt.Fprintf(w, `<tr>
			<td style="text-align: center;">%s</td>
			<td>%d</td>
			<td>%s</td>
			<td>%s</td>
			<td>%s</td>
			<td>%s</td>
		</tr>`, auditBadge, event.ID, event.Title, event.Content,
			event.Created.Format("2006-01-02"),
			event.Expiration.Format("2006-01-02"))
	}

	// Add the next page trigger if there are more events
	if end < len(events) {
		fmt.Fprintf(w, `<tr hx-get="/api/events?page=%d" hx-trigger="revealed" hx-swap="outerHTML">
			<td colspan="6" style="text-align: center;">Loading more...</td>
		</tr>`, page+1)
	}
}
