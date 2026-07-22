package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"linkstorage/internal/service"
)

type LinkHandler struct {
	service *service.LinkService
}

type CreateLinkRequest struct {
	URL string `json:"url"`
}

type CreateLinkResponse struct {
	ShortCode string `json:"short_code"`
}

type GetLinkResponse struct {
	URL    string `json:"url"`
	Visits int64  `json:"visits"`
}

type StatsResponse struct {
	ShortCode string `json:"short_code"`
	URL       string `json:"url"`
	Visits    int64  `json:"visits"`
	CreatedAt string `json:"created_at"`
}

func NewLinkHandler(service *service.LinkService) *LinkHandler {
	return &LinkHandler{service: service}
}

func (h *LinkHandler) CreateLink(w http.ResponseWriter, r *http.Request) {
	var req CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// validate url
	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	if _, err := url.ParseRequestURI(req.URL); err != nil {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	shortCode, err := h.service.CreateShortLink(req.URL)
	if err != nil {
		http.Error(w, "Failed to create link: "+err.Error(), http.StatusInternalServerError)
		return
	}

	addContentType(w)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(CreateLinkResponse{ShortCode: shortCode})
}

func (h *LinkHandler) GetLink(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	link, err := h.service.GetLinkAndIncrementVisits(shortCode)
	if err != nil {
		http.Error(w, "Failed to get link: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if link == nil {
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	addContentType(w)
	json.NewEncoder(w).Encode(GetLinkResponse{
		URL:    link.OriginalURL,
		Visits: link.Visits,
	})
}

func (h *LinkHandler) GetLinks(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	// по умолчанию 20
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	links, total, err := h.service.GetLinks(limit, offset)
	if err != nil {
		http.Error(w, "Failed to get links: "+err.Error(), http.StatusInternalServerError)
		return
	}

	addContentType(w)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":   links,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *LinkHandler) DeleteLink(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteLink(shortCode); err != nil {
		http.Error(w, "Failed to delete link: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *LinkHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	link, err := h.service.GetLink(shortCode)
	if err != nil {
		http.Error(w, "Failed to get stats: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if link == nil {
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	addContentType(w)
	json.NewEncoder(w).Encode(StatsResponse{
		ShortCode: link.ShortCode,
		URL:       link.OriginalURL,
		Visits:    link.Visits,
		CreatedAt: link.CreatedAt.Format(time.RFC3339),
	})
}

func addContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}
