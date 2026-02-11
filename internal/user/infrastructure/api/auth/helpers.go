package auth

import (
	"encoding/json"
	"net/http"
)

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: msg})
}

func handleServiceError(w http.ResponseWriter, err error) {
	writeError(w, http.StatusInternalServerError, "internal server error")
}
