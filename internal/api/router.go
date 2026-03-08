package api

import (
	"net/http"
	"strings"
)

// NewRouter builds the HTTP mux for all Phase 1 endpoints.
func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	RegisterRoutes(mux, h)
	return mux
}

// RegisterRoutes registers all Phase 1 API endpoints on an existing mux.
// Called by main.go so that Phase 2 Slack routes can be added to the same mux.
func RegisterRoutes(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/evaluate", h.Evaluate)
	mux.HandleFunc("/positions", h.ListPositions)
	mux.HandleFunc("/positions/", positionsSubrouter(h))
}

// positionsSubrouter handles /positions/{name} for PUT and DELETE.
func positionsSubrouter(h *Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Strip the leading "/positions/" prefix to get the position name.
		name := strings.TrimPrefix(r.URL.Path, "/positions/")
		name = strings.Trim(name, "/")
		if name == "" {
			// Redirect bare /positions/ to /positions handler.
			h.ListPositions(w, r)
			return
		}

		switch r.Method {
		case http.MethodPut:
			h.ModifyPosition(w, r, name)
		case http.MethodDelete:
			h.DeletePosition(w, r, name)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use PUT or DELETE")
		}
	}
}
