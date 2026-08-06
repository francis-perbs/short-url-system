package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/francis-perbs/auth-system-go/services"
	"github.com/gorilla/mux"
)

type ShortenHandler struct {
	shortenerService *services.Shortener
}

func NewShortenHandler(shortenerService *services.Shortener) *ShortenHandler {
	return &ShortenHandler{
		shortenerService: shortenerService,
	}
}

// ShortenRequest represents the URL to shorten and TTL payload
type ShortenRequest struct {
	URL string `json:"url"`
	TTL int    `json:"ttl_hours,omitempty"` // Optional expiration in hours
}

// ShortenResponse contains the shor URL
type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

// handleShorten creates a new short URL
func (s *ShortenHandler) HandleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	// Get redis key ttl from env variable
	redisTTLStr := os.Getenv("REDIS_KEY_TTL")
	if redisTTLStr == "" {
		redisTTLStr = "30" // default fallback (i.e. 30days)
	}

	// Parse string to time.Duration
	redisTTL, err := strconv.Atoi(redisTTLStr)
	if err != nil {
		log.Fatalf("Invalid redis ttl format: %v", err)
	}

	shortURL, err := s.shortenerService.Shorten(r.Context(), req.URL, time.Duration(redisTTL)*time.Hour)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := ShortenResponse{
		ShortURL: shortURL,
	}

	w.Header().Set("Context-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleRedirect resolves and redirect to the original URL
func (s *ShortenHandler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	// Extract code from path: /abc123 -> abc123
	//code := strings.TrimPrefix(r.URL.Path, "/")
	vars := mux.Vars(r)
	code := vars["code"]
	if code == "" {
		http.Error(w, "Missing code", http.StatusBadRequest)
		return
	}

	longURL, err := s.shortenerService.ResolveAndTrack(r.Context(), code)
	if err != nil {
		http.NotFound(w, r)
		//http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 302 keeps the redirect temporary so clicks and expiration remain observable
	http.Redirect(w, r, longURL, http.StatusTemporaryRedirect)
}
