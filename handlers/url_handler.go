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

func (h *URLHandler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req URLRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		http.Error(w, "URL must start with http:// or https://", http.StatusBadRequest)
		return
	}

	code := utils.GenerateShortCode()

	h.Store.Save(code, req.URL)

	response := map[string]string{
		"short_url": fmt.Sprintf("http://localhost:8080/r/%s", code),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[len("/r/"):]

	url, exists := h.Store.Get(code)

	if !exists {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}
