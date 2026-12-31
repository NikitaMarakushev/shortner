package httpapi

import (
	"math"
	"net/http"
	"strconv"
)

const pageSize = 20

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	before := int64(math.MaxInt64)
	if s := r.URL.Query().Get("cursor"); s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil || v <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cursor"})
			return
		}
		before = v
	}
	userID := r.Context().Value(ctxKey{}).(int64)

	items, err := h.analytics.Owner.ListByUser(r.Context(), userID, before, pageSize+1)
	if err != nil {
		writeError(w, r, err)
		return
	}
	next := ""
	if len(items) > pageSize {
		items = items[:pageSize]
		next = strconv.FormatInt(items[pageSize-1].ID, 10)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}
