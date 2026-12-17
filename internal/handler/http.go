package handler

import (
	"awesomeProject/internal/service"
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	svc *service.Shortener
}

func New(svc *service.Shortener) *Handler {
	return &Handler{svc: svc}
}

type ShortenRequest struct {
	URL string `json:"url"`
}
type ShortenResponse struct {
	URL  string `json:"url"`
	Code string `json:"code"`
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	code, err := h.svc.Shorten(req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ShortenResponse{Code: code, URL: req.URL})
}
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/redirect/")
	url, err := h.svc.Resolve(code)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, strings.Join(url, ""), http.StatusTemporaryRedirect)
}
