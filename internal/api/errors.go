package api

import (
	"encoding/json"
	"net/http"
)

// errorResponse is the standard JSON error body.
type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, code int, errCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: errCode, Message: message})
}

func writeBadRequest(w http.ResponseWriter, errCode, msg string) {
	writeError(w, http.StatusBadRequest, errCode, msg)
}

func writeNotFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, "not_found", msg)
}

func writeInternalError(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusInternalServerError, "internal_error", msg)
}

func writeTimeout(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusGatewayTimeout, "timeout", msg)
}
