package httpapi

import "net/http"

func (h *handler) deactivate(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(ctxKey{}).(int64)
	if err := h.links.Deactivate(r.Context(), userID, r.PathValue("code")); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
