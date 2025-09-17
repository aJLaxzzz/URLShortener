package app

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/aJLaxzzz/URLShortener/internal/service"
	"github.com/aJLaxzzz/URLShortener/internal/utils"
	"github.com/gorilla/mux"
)

type Handler struct {
	service *service.URLService
}

func NewHandler(s *service.URLService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OriginalURL string `json:"original_url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	req.OriginalURL = strings.TrimSpace(req.OriginalURL)
	if req.OriginalURL == "" {
		http.Error(w, "Original URL cannot be empty", http.StatusBadRequest)
		return
	}

	if !utils.IsValidURL(req.OriginalURL) {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	shortened, err := h.service.SaveShortURL(req.OriginalURL)
	if err != nil {
		http.Error(w, "Failed to save URL: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"shortened_url": shortened}); err != nil {
		http.Error(w, "Failed to encode response: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	shortened := strings.TrimSpace(mux.Vars(r)["shortened"])
	if shortened == "" {
		http.Error(w, "Shortened URL cannot be empty", http.StatusBadRequest)
		return
	}

	original := h.service.GetOriginalURL(shortened)
	if original == "" {
		http.Error(w, "Shortened URL not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"original_url": original}); err != nil {
		http.Error(w, "Failed to encode response: "+err.Error(), http.StatusInternalServerError)
	}
}
