package httpapi

import (
	"log/slog"
	"net"
	"net/http"
)

func (h *handler) limitByIP(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		allowed, err := h.limiter.Allow(r.Context(), "auth:"+ip)
		if err != nil {
			slog.WarnContext(r.Context(), "rate limiter", "err", err)
		} else if !allowed {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
			return
		}
		next(w, r)
	}
}
