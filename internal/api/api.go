// Package api exposes a frequency table over HTTP so the counts can be
// queried without re-reading the source file.
package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/onyburrous/wcgo/internal/count"
)

// Handler answers GET /words with the stored frequencies.
type Handler struct {
	Counts map[string]int
}

// New builds a handler for the supplied frequencies.
func New(counts map[string]int) *Handler {
	return &Handler{Counts: counts}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/words" {
		http.NotFound(w, r)
		return
	}
	limit := 10
	if raw := r.URL.Query().Get("top"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			http.Error(w, "top must be a positive integer", http.StatusBadRequest)
			return
		}
		limit = parsed
	}
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(count.Top(h.Counts, limit)); err != nil {
		return
	}
}
