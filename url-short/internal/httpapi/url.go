package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"url-shortener/internal/analytics"
	"url-shortener/internal/service"
	"url-shortener/internal/store"

	"github.com/go-chi/chi/v5"
)

type URLHandler struct {
	service         *service.URLService
	analyticsClient *analytics.Client
}

func NewURLHandler(
	service *service.URLService,
	analyticsClient *analytics.Client,
) *URLHandler {
	return &URLHandler{
		service:         service,
		analyticsClient: analyticsClient,
	}
}

type createURLRequest struct {
	OriginalURL string `json:"original_url"`
}

func (h *URLHandler) CreateURL(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	url, err := h.service.CreateURL(r.Context(), req.OriginalURL)
	if err != nil {
		if errors.Is(err, store.ErrCodeAlreadyExists) {
			http.Error(w, "Short code already exists", http.StatusConflict)
			return
		}
		if errors.Is(err, service.ErrInvalidURL) {
			http.Error(w, "Invalid URL", http.StatusBadRequest)
			return
		}

		http.Error(w, "Could not create URL", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(url)
}

func (h *URLHandler) GetURL(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	url, err := h.service.GetURL(r.Context(), code)
	if err != nil {
		if errors.Is(err, store.ErrURLNotFound) {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(url)
}

func (h *URLHandler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	url, err := h.service.GetURL(r.Context(), code)
	if err != nil {
		if errors.Is(err, store.ErrURLNotFound) {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()

	if err := h.analyticsClient.RecordClick(ctx, code); err != nil {
		log.Printf("Could not record click for %s: %v", code, err)
	}

	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func (h *URLHandler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	err := h.service.DeleteURL(r.Context(), code)
	if err != nil {
		if errors.Is(err, store.ErrURLNotFound) {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *URLHandler) GetURLStats(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()

	stats, err := h.analyticsClient.GetURLStats(ctx, code)
	if err != nil {
		http.Error(w, "Could not retrieve URL statistics",
			http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"code":   stats.GetCode(),
		"clicks": stats.GetTotalClicks(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
