package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/nainghtetlinn/go-basic-server/store"
	"github.com/nainghtetlinn/go-basic-server/utils"
)

type URLHandler struct {
	Store *store.MemoryStore
}

type URLRequest struct {
	URL string `json:"url"`
}

func NewURLHandler(store *store.MemoryStore) *URLHandler {
	return &URLHandler{
		Store: store,
	}
}

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func getScheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func (h *URLHandler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req URLRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil {
		writeJSONError(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		writeJSONError(w, "URL must start with http:// or https://", http.StatusBadRequest)
		return
	}

	var code string
	// Loop to handle the extremely unlikely event of a short code collision
	for {
		code = utils.GenerateShortCode()
		if _, exists := h.Store.Get(code); !exists {
			h.Store.Save(code, req.URL)
			break
		}
	}

	shortURL := fmt.Sprintf("%s://%s/r/%s", getScheme(r), r.Host, code)

	response := map[string]string{
		"short_url": shortURL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, "Only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	code := r.URL.Path[len("/r/"):]
	if code == "" {
		writeJSONError(w, "Code is required", http.StatusBadRequest)
		return
	}

	url, exists := h.Store.Get(code)

	if !exists {
		writeJSONError(w, "Invalid code", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}
