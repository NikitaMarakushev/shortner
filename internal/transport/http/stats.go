package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"time"

	"shortener/internal/analytics"
	"shortener/internal/link"
)

type Analytics struct {
	Tracker interface{ Track(analytics.Click) }
	Stats   interface {
		Stats(ctx context.Context, code string) (*analytics.Stats, error)
	}
	Owner interface {
		Owns(ctx context.Context, userID int64, code string) (bool, error)
		ListByUser(ctx context.Context, userID, before int64, limit int) ([]link.ListItem, error)
	}
	IPSalt []byte
}

func (h *handler) track(r *http.Request, code string) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	mac := hmac.New(sha256.New, h.analytics.IPSalt)
	mac.Write([]byte(ip))

	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return
	}
	h.analytics.Tracker.Track(analytics.Click{
		EventID:   hex.EncodeToString(id),
		Code:      code,
		TS:        time.Now().Unix(),
		Referrer:  r.Referer(),
		UserAgent: r.UserAgent(),
		IPHash:    hex.EncodeToString(mac.Sum(nil)),
	})
}

func (h *handler) stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	userID := r.Context().Value(ctxKey{}).(int64)
	owns, err := h.analytics.Owner.Owns(r.Context(), userID, code)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !owns {
		writeError(w, r, link.ErrNotFound)
		return
	}
	s, err := h.analytics.Stats.Stats(r.Context(), code)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}
