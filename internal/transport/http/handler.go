package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"shortener/internal/auth"
	"shortener/internal/link"
)

type handler struct {
	links     *link.Service
	auth      *auth.Service
	limiter   Limiter
	analytics Analytics
}

func NewRouter(links *link.Service, authSvc *auth.Service, limiter Limiter, a Analytics) http.Handler {
	h := &handler{links: links, auth: authSvc, limiter: limiter, analytics: a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /api/register", h.limitByIP(h.register))
	mux.HandleFunc("POST /api/login", h.limitByIP(h.login))
	mux.HandleFunc("POST /api/links", h.protected(h.limitUser(h.create)))
	mux.HandleFunc("GET /api/links", h.protected(h.list))
	mux.HandleFunc("GET /api/links/{code}/stats", h.protected(h.stats))
	mux.HandleFunc("DELETE /api/links/{code}", h.protected(h.deactivate))
	mux.HandleFunc("GET /{code}", h.redirect)
	return withMetrics(mux)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL       string     `json:"url"`
		Alias     string     `json:"alias"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	userID := r.Context().Value(ctxKey{}).(int64)
	l, err := h.links.Create(r.Context(), userID, req.URL, req.Alias, req.ExpiresAt)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, l)
}

func (h *handler) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	l, err := h.links.Resolve(r.Context(), code)
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.track(r, code)
	http.Redirect(w, r, l.OriginalURL, http.StatusFound)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, msg := http.StatusInternalServerError, "internal error"
	switch {
	case errors.Is(err, link.ErrInvalidURL), errors.Is(err, link.ErrInvalidAlias),
		errors.Is(err, link.ErrInvalidTTL), errors.Is(err, auth.ErrInvalidInput):
		status, msg = http.StatusBadRequest, err.Error()
	case errors.Is(err, auth.ErrBadCredentials):
		status, msg = http.StatusUnauthorized, err.Error()
	case errors.Is(err, link.ErrNotFound):
		status, msg = http.StatusNotFound, err.Error()
	case errors.Is(err, link.ErrExpired):
		status, msg = http.StatusGone, err.Error()
	case errors.Is(err, link.ErrCodeTaken), errors.Is(err, auth.ErrEmailTaken):
		status, msg = http.StatusConflict, err.Error()
	default:
		slog.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "err", err)
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}
