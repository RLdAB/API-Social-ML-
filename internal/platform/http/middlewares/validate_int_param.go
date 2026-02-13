package middlewares

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type errResponse struct {
	Error string `json:"error"`
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errResponse{Error: msg})
}

// ValidateIntURLParam valida se um param do path (ex: {userId}) é inteiro > 0.
// Se for inválido, interrompe a cadeira e retorna 400.

func ValidateIntURLParam(param string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := chi.URLParam(r, param)
			if raw == "" {
				// param nāo existe nessa rota, segue normal
				next.ServeHTTP(w, r)
				return
			}

			n, err := strconv.Atoi(raw)
			if err != nil || n <= 0 {
				writeJSONError(w, http.StatusBadRequest, param+" inválido")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
