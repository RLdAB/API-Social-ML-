package auth

import (
	"encoding/json"
	"net/http"

	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
)

type AuthHandlers struct {
	authService interface {
		Authenticate(name, password string) (*userDomain.User, error)
	}
}

func NewAuthHandlers(authService interface {
	Authenticate(name, password string) (*userDomain.User, error)
}) *AuthHandlers {
	return &AuthHandlers{authService: authService}
}

// Login godoc
// @Summary Login
// @Description Autentica usuário por name + password
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body auth.LoginRequest true "Credenciais"
// @Success 200 {object} auth.LoginResponse
// @Failure 400 {object} auth.ErrorResponse
// @Failure 401 {object} auth.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	u, err := h.authService.Authenticate(req.Name, req.Password)
	if err != nil {
		if err == userDomain.ErrInvalidCredentials {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		handleServiceError(w, err)
		return
	}

	resp := LoginResponse{
		Message: "authenticated",
		User:    toUserResponse(*u),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
